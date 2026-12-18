#!/usr/bin/env bash
set -Eeuo pipefail

# Disposable two-domain OFN data-plane lab.
# Requires root, iproute2, wireguard-tools, nftables, Python 3 and curl.
# Creates isolated namespaces only; it does not modify host routes/firewall.

NAMESPACES=(ofn-gw-a ofn-gw-b ofn-client-a ofn-service-b)
TMP_DIR=""
PIDS=()
cleanup() {
  set +e
  for pid in "${PIDS[@]}"; do kill "$pid" 2>/dev/null; done
  for pid in "${PIDS[@]}"; do wait "$pid" 2>/dev/null; done
  for ns in "${NAMESPACES[@]}"; do
    ip netns del "$ns" 2>/dev/null
  done
  [[ -z "$TMP_DIR" ]] || rm -rf "$TMP_DIR"
}
fail() {
  echo "ERROR: $*" >&2
  exit 1
}
trap cleanup EXIT

[[ $EUID -eq 0 ]] || fail "run as root"
for cmd in ip wg nft python3 curl ping; do
  command -v "$cmd" >/dev/null 2>&1 || fail "missing required command: $cmd"
done
for ns in "${NAMESPACES[@]}"; do
  if ip netns list | awk '{print $1}' | grep -Fxq "$ns"; then
    fail "namespace $ns already exists; refusing to modify it"
  fi
done

TMP_DIR="$(mktemp -d)"
chmod 0700 "$TMP_DIR"
umask 077
wg genkey > "$TMP_DIR/a.key"
wg genkey > "$TMP_DIR/b.key"
wg pubkey < "$TMP_DIR/a.key" > "$TMP_DIR/a.pub"
wg pubkey < "$TMP_DIR/b.key" > "$TMP_DIR/b.pub"

for ns in "${NAMESPACES[@]}"; do
  ip netns add "$ns"
  ip -n "$ns" link set lo up
done

# Domain A LAN: client A <-> gateway A.
ip link add a-lan type veth peer name a-client
ip link set a-lan netns ofn-gw-a
ip link set a-client netns ofn-client-a
ip -n ofn-gw-a addr add 10.240.1.1/24 dev a-lan
ip -n ofn-client-a addr add 10.240.1.10/24 dev a-client
ip -n ofn-gw-a link set a-lan up
ip -n ofn-client-a link set a-client up
ip -n ofn-client-a route add default via 10.240.1.1

# Domain B LAN: service B <-> gateway B.
ip link add b-lan type veth peer name b-service
ip link set b-lan netns ofn-gw-b
ip link set b-service netns ofn-service-b
ip -n ofn-gw-b addr add 10.240.2.1/24 dev b-lan
ip -n ofn-service-b addr add 10.240.2.20/24 dev b-service
ip -n ofn-gw-b link set b-lan up
ip -n ofn-service-b link set b-service up
ip -n ofn-service-b route add default via 10.240.2.1

# Direct IP underlay between gateways (represents any private IP-capable link).
ip link add underlay-a type veth peer name underlay-b
ip link set underlay-a netns ofn-gw-a
ip link set underlay-b netns ofn-gw-b
ip -n ofn-gw-a addr add 192.0.2.1/30 dev underlay-a
ip -n ofn-gw-b addr add 192.0.2.2/30 dev underlay-b
ip -n ofn-gw-a link set underlay-a up
ip -n ofn-gw-b link set underlay-b up

for ns in ofn-gw-a ofn-gw-b; do
  ip netns exec "$ns" sysctl -q -w net.ipv4.ip_forward=1
done

# WireGuard is the data plane. OFN control-plane credentials are deliberately
# not involved in this manual MVP profile.
ip -n ofn-gw-a link add wg0 type wireguard
ip -n ofn-gw-b link add wg0 type wireguard
ip netns exec ofn-gw-a wg set wg0 private-key "$TMP_DIR/a.key" listen-port 51820 \
  peer "$(cat "$TMP_DIR/b.pub")" endpoint 192.0.2.2:51820 \
  allowed-ips 10.255.0.2/32,10.240.2.0/24
ip netns exec ofn-gw-b wg set wg0 private-key "$TMP_DIR/b.key" listen-port 51820 \
  peer "$(cat "$TMP_DIR/a.pub")" endpoint 192.0.2.1:51820 \
  allowed-ips 10.255.0.1/32,10.240.1.0/24
ip -n ofn-gw-a addr add 10.255.0.1/30 dev wg0
ip -n ofn-gw-b addr add 10.255.0.2/30 dev wg0
ip -n ofn-gw-a link set wg0 up
ip -n ofn-gw-b link set wg0 up
ip -n ofn-gw-a route add 10.240.2.0/24 dev wg0
ip -n ofn-gw-b route add 10.240.1.0/24 dev wg0

# Forwarding policy is default-deny. Only A -> B service TCP/8443 is allowed.
ip netns exec ofn-gw-a nft -f - <<'NFT'
table inet ofn_filter {
  chain forward {
    type filter hook forward priority filter; policy drop;
    ct state established,related accept
    iifname "a-lan" oifname "wg0" ip saddr 10.240.1.0/24 ip daddr 10.240.2.20 tcp dport 8443 ct state new accept
  }
}
NFT

ip netns exec ofn-gw-b nft -f - <<'NFT'
table inet ofn_filter {
  chain forward {
    type filter hook forward priority filter; policy drop;
    ct state established,related accept
    iifname "wg0" oifname "b-lan" ip saddr 10.240.1.0/24 ip daddr 10.240.2.20 tcp dport 8443 ct state new accept
  }
}
NFT

# One local HTTP service on each gateway and one remote service. The second
# remote port is a negative-test target and must remain unreachable from A.
ip netns exec ofn-gw-a python3 -m http.server 8081 --bind 10.240.1.1 >"$TMP_DIR/local-a.log" 2>&1 & PIDS+=("$!")
ip netns exec ofn-gw-b python3 -m http.server 8081 --bind 10.240.2.1 >"$TMP_DIR/local-b.log" 2>&1 & PIDS+=("$!")
ip netns exec ofn-service-b python3 -m http.server 8443 --bind 0.0.0.0 >"$TMP_DIR/service-b-8443.log" 2>&1 & PIDS+=("$!")
ip netns exec ofn-service-b python3 -m http.server 8444 --bind 0.0.0.0 >"$TMP_DIR/service-b-8444.log" 2>&1 & PIDS+=("$!")
sleep 1

check_http() {
  local ns="$1" url="$2"
  ip netns exec "$ns" curl --fail --silent --show-error --connect-timeout 2 "$url" >/dev/null
}
expect_blocked() {
  local ns="$1" url="$2"
  if ip netns exec "$ns" curl --fail --silent --connect-timeout 2 "$url" >/dev/null 2>&1; then
    fail "unexpectedly reachable: $url from $ns"
  fi
}

echo "[1/6] local LAN services are reachable"
check_http ofn-client-a http://10.240.1.1:8081/
check_http ofn-service-b http://10.240.2.1:8081/
check_http ofn-service-b http://127.0.0.1:8443/

echo "[2/6] wait for WireGuard handshake"
ip netns exec ofn-gw-a ping -c 1 -W 1 10.255.0.2 >/dev/null 2>&1 || true
handshake=""
for _ in $(seq 1 20); do
  handshake="$(ip netns exec ofn-gw-a wg show wg0 latest-handshakes | awk '{print $2}')"
  [[ -n "$handshake" && "$handshake" != "0" ]] && break
  sleep 1
done
[[ -n "$handshake" && "$handshake" != "0" ]] || fail "WireGuard handshake did not complete"

echo "[3/6] allowed TCP service succeeds; unapproved port is blocked"
check_http ofn-client-a http://10.240.2.20:8443/
expect_blocked ofn-client-a http://10.240.2.20:8444/

echo "[4/6] unsolicited reverse-initiated connection is blocked"
expect_blocked ofn-service-b http://10.240.1.10:8080/

echo "[5/6] local services survive inter-domain tunnel failure"
ip -n ofn-gw-a link set wg0 down
check_http ofn-client-a http://10.240.1.1:8081/
check_http ofn-service-b http://10.240.2.1:8081/
check_http ofn-service-b http://127.0.0.1:8443/
expect_blocked ofn-client-a http://10.240.2.20:8443/

echo "[6/6] restoring the tunnel restores only the approved service"
ip -n ofn-gw-a link set wg0 up
sleep 2
check_http ofn-client-a http://10.240.2.20:8443/
expect_blocked ofn-client-a http://10.240.2.20:8444/

echo "PASS: two-domain WireGuard data-plane lab"
echo "The lab used isolated namespaces and removed them on exit."
