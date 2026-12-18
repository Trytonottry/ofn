# Two-domain network-namespace lab

This disposable lab validates the first OFN data-plane profile without requiring two physical hosts. It creates four Linux network namespaces:

- `ofn-client-a`: a client in Domain A;
- `ofn-gw-a`: Domain A gateway;
- `ofn-gw-b`: Domain B gateway;
- `ofn-service-b`: a host in Domain B running test HTTP services.

The gateways are connected by a veth underlay to simulate an already available private IP-capable link. WireGuard provides the encrypted L3 tunnel. Static routes and nftables implement the explicit access policy.

This is a kernel/networking integration lab, not a deployment installer. It does not configure the host's network namespace, routes, firewall, or interfaces. All test interfaces and firewall rules live inside the disposable namespaces.

## Requirements

Run on a disposable Linux test host with:

- root privileges;
- Linux kernel WireGuard support;
- `iproute2` with network namespace support;
- `wireguard-tools`;
- `nftables`;
- Python 3;
- `curl` and `ping`.

The script uses the fixed namespace names `ofn-gw-a`, `ofn-gw-b`, `ofn-client-a`, and `ofn-service-b`. It refuses to run if any already exists. It generates temporary WireGuard keys under a mode-0700 directory and removes the namespaces and keys on exit.

## Run

From the repository root:

```sh
sudo bash scripts/lab/two-domain-netns.sh
```

The script exits non-zero on the first failed assertion and prints a final `PASS` only when all checks succeed. It removes the test namespaces on normal exit and on catchable signals.

## Address plan

| Segment | Domain A | Domain B |
|---|---|---|
| LAN | `10.240.1.0/24` | `10.240.2.0/24` |
| Gateway LAN address | `10.240.1.1` | `10.240.2.1` |
| Test host | `10.240.1.10` | `10.240.2.20` |
| WireGuard | `10.255.0.1/30` | `10.255.0.2/30` |
| Underlay | `192.0.2.1/30` | `192.0.2.2/30` |

These are documentation/test prefixes. Do not copy them into a real deployment without checking for overlap with LAN, VPN, and upstream routes.

## Firewall policy under test

Both gateways use a default-drop forwarding chain. The only new inter-domain flow allowed is:

- source: Domain A LAN `10.240.1.0/24`;
- destination: Domain B service `10.240.2.20`;
- protocol/port: TCP/8443.

Established return traffic is allowed. Other ports and new connections initiated from Domain B toward Domain A are denied. No NAT, transit, dynamic routing, or automatic policy management is used.

The Python HTTP servers are test fixtures only; they do not provide application authentication. The test demonstrates network reachability policy, not service-level authorization.

## Assertions

The script checks:

1. Both local test services respond locally.
2. The WireGuard handshake completes.
3. Domain A can reach Domain B's TCP/8443 service.
4. Domain A cannot reach the unapproved TCP/8444 service.
5. Domain B cannot initiate a new connection to Domain A's TCP/8080 service.
6. Both local services remain available while the WireGuard interface is down.
7. Restoring WireGuard restores the allowed TCP/8443 flow without opening TCP/8444.

A successful ping alone is not considered acceptance; the test uses real TCP/HTTP requests.

## Limitations

- The veth underlay is deterministic and does not model radio loss, bandwidth, jitter, MTU constraints, or physical link failure.
- The script does not test the `ofnd` control plane or bind WireGuard keys to OFN Domain IDs.
- The script does not prove production security, key rotation, persistence, or operational recovery.
- It does not test IPv6, overlapping prefixes, multiple paths, or dynamic routing.
- The script requires the host kernel to support WireGuard; it intentionally does not install packages or load arbitrary modules.

After this namespace test passes, repeat the same policy and traffic checks on two disposable Linux hosts connected through the intended private IP-capable transport.
