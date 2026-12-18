# Two-domain deployment lab

This runbook deploys the current experimental OFN prototype as two independently configured gateways:

- **Domain A** listens for an inbound connection on TCP port 9443.
- **Domain B** initiates the connection to Domain A.
- Both gateways authenticate the other side with TLS 1.3 mutual authentication and an out-of-band SPKI pin bound to the expected Domain ID.

This validates the control channel, heartbeat, signed metadata publication, and withdrawal. Metadata payloads are opaque bytes at this stage; the prototype does not provide service discovery, service access, routing, or traffic forwarding. Do not treat metadata acceptance or a successful connection as authorization to access remote services.

## 1. Build the binaries

On both hosts, use the Go version declared in `go.mod` and build from the same repository revision:

```sh
git clone https://github.com/Trytonottry/ofn.git
cd ofn
git checkout main
go build -trimpath -ldflags="-s -w" -o ofnd ./cmd/ofnd
go build -trimpath -ldflags="-s -w" -o ofnctl ./cmd/ofnctl
```

For a controlled test, record the exact commit on both hosts:

```sh
git rev-parse HEAD
```

Do not use a moving `main` revision on one side and a different revision on the other.

## 2. Provision each domain independently

Run these commands on **both** hosts, as the dedicated account that will run `ofnd`. The example assumes that account already exists as `ofn`:

```sh
sudo install -d -o ofn -g ofn -m 0700 /etc/ofn/identity /etc/ofn/tls /var/lib/ofn
sudo -u ofn ./ofnctl identity init -dir /etc/ofn/identity
sudo -u ofn ./ofnctl tls init -dir /etc/ofn/tls -common-name ofn-gateway
```

Each domain now has its own independent material:

- `/etc/ofn/identity/domain-id`
- `/etc/ofn/identity/metadata-signing.key` — private; never share
- `/etc/ofn/identity/metadata-signing.pub` — public
- `/etc/ofn/tls/tls.crt` — public certificate
- `/etc/ofn/tls/tls.key` — private; never share

Keep private keys on their originating host. Back them up only through an encrypted, access-controlled process.

## 3. Exchange public identity material out of band

Use an authenticated channel independent of the OFN connection. For each host, collect the following values and send them to the operator of the other domain:

```sh
cat /etc/ofn/identity/domain-id
base64 -w0 /etc/ofn/identity/metadata-signing.pub; echo
./ofnctl tls fingerprint -cert /etc/ofn/tls/tls.crt
```

Exchange only:

1. Domain ID.
2. Raw 32-byte `metadata-signing.pub` file, transferred as base64 text and decoded back to exactly 32 bytes.
3. TLS SPKI SHA-256 fingerprint (64 hexadecimal characters).

The TLS certificate itself is not required in the daemon configuration; the fingerprint is. Independently verify the received values with the other operator. Never exchange `metadata-signing.key` or `tls.key`.

Install the remote metadata public key on each host. For example, on Domain A, install Domain B's public key:

```sh
sudo install -o ofn -g ofn -m 0644 domain-b-metadata-signing.pub /etc/ofn/peer-metadata.pub
```

On Domain B, install Domain A's public key using the same ownership and mode. Decode the exchanged base64 value into the target file, for example:

```sh
printf '%s' 'BASE64_DOMAIN_B_PUBLIC_KEY' | base64 -d | sudo tee /etc/ofn/peer-metadata.pub >/dev/null
sudo chown ofn:ofn /etc/ofn/peer-metadata.pub
sudo chmod 0644 /etc/ofn/peer-metadata.pub
 test "$(wc -c </etc/ofn/peer-metadata.pub)" -eq 32
```

## 4. Configure Domain A (listener)

Create `/etc/ofn/ofnd.json` on Domain A. Replace the peer values with the verified values received from Domain B:

```json
{
  "domain_id": "DOMAIN_A_ID",
  "listen_address": "0.0.0.0:9443",
  "connect_address": "",
  "tls_certificate_file": "/etc/ofn/tls/tls.crt",
  "tls_private_key_file": "/etc/ofn/tls/tls.key",
  "peer_domain_id": "DOMAIN_B_ID",
  "peer_tls_spki_sha256": "DOMAIN_B_TLS_SPKI_SHA256",
  "peer_metadata_public_key_file": "/etc/ofn/peer-metadata.pub",
  "state_file": "/var/lib/ofn/metadata.cbor",
  "outbox_directory": "/var/lib/ofn/outbox",
  "implementation": "ofnd-lab"
}
```

Protect the configuration and assign it to the daemon account:

```sh
sudo chown ofn:ofn /etc/ofn/ofnd.json
sudo chmod 0600 /etc/ofn/ofnd.json
sudo -u ofn ./ofnctl config check -config /etc/ofn/ofnd.json
```

Allow inbound TCP/9443 from Domain B at the host firewall and any upstream firewall. Do not expose the listener broadly unless the network policy explicitly requires it.

## 5. Configure Domain B (outbound connector)

Create `/etc/ofn/ofnd.json` on Domain B. Replace the peer values with the verified values received from Domain A. Set `connect_address` to Domain A's reachable address:

```json
{
  "domain_id": "DOMAIN_B_ID",
  "listen_address": "",
  "connect_address": "DOMAIN_A_REACHABLE_ADDRESS:9443",
  "tls_certificate_file": "/etc/ofn/tls/tls.crt",
  "tls_private_key_file": "/etc/ofn/tls/tls.key",
  "peer_domain_id": "DOMAIN_A_ID",
  "peer_tls_spki_sha256": "DOMAIN_A_TLS_SPKI_SHA256",
  "peer_metadata_public_key_file": "/etc/ofn/peer-metadata.pub",
  "state_file": "/var/lib/ofn/metadata.cbor",
  "outbox_directory": "/var/lib/ofn/outbox",
  "implementation": "ofnd-lab"
}
```

Then protect and validate it:

```sh
sudo chown ofn:ofn /etc/ofn/ofnd.json
sudo chmod 0600 /etc/ofn/ofnd.json
sudo -u ofn ./ofnctl config check -config /etc/ofn/ofnd.json
```

Domain B needs outbound TCP access to Domain A on port 9443. The current runtime retries outbound connections every three seconds after a disconnect.

## 6. Start and verify the gateways

Start Domain A first:

```sh
sudo -u ofn ./ofnd -config /etc/ofn/ofnd.json
```

Then start Domain B:

```sh
sudo -u ofn ./ofnd -config /etc/ofn/ofnd.json
```

Both sides should log `peer session established`. The session uses TLS 1.3 mutual authentication, validates the configured SPKI pin and expected Domain ID, negotiates the OFN control protocol, and exchanges heartbeats.

For a first lab run, keep both processes in the foreground so shutdown and errors are visible. Do not start multiple daemon processes against the same state file or outbox directory.

## 7. Publish and withdraw metadata

On Domain A, create an opaque payload file. This example uses JSON bytes, but OFN does not currently interpret the payload schema:

```sh
printf '%s\n' '{"name":"Domain A","description":"Experimental OFN domain"}' > /tmp/domain-a.json
sudo -u ofn ./ofnctl metadata publish \
  -object-id domain-info \
  -type domain \
  -revision 1 \
  -payload /tmp/domain-a.json \
  -expires-in 24h \
  -outbox /var/lib/ofn/outbox
```

While the control session is active, Domain A's daemon scans the outbox and sends the new record. Domain B should log `metadata control payload accepted`. Its persistent state file records the accepted signed object and revision.

Withdraw the same revision from Domain A:

```sh
sudo -u ofn ./ofnctl metadata withdraw \
  -object-id domain-info \
  -revision 1 \
  -outbox /var/lib/ofn/outbox
```

Domain B should log another accepted metadata control payload. The withdrawal creates a persistent tombstone. The outbox retains both records and replays them on reconnect; receiver-side idempotency makes this safe. There is no delivery ACK, per-peer delivery cursor, or outbox cleanup yet.

For a negative test, alter one byte in the signed metadata record in a disposable lab copy before publication. The receiver must reject it and log `metadata control payload rejected`; never corrupt the only copy of a real domain's outbox.

## 8. Failure and recovery checks

Perform these checks in order:

1. **Wrong pin:** change one side's `peer_tls_spki_sha256` to an incorrect value. The TLS handshake must fail. Restore the verified pin.
2. **Wrong Domain ID:** configure an incorrect `peer_domain_id`. The authenticated TLS connection must not establish an OFN session. Restore the correct ID.
3. **Gateway loss:** stop Domain A. Domain B should log a failed/disconnected peer session and retry. Any independently running local services on either host should remain available; OFN does not manage their listeners or local network policy.
4. **Recovery:** restart Domain A. Domain B should reconnect and log a new established session.
5. **Graceful shutdown:** stop Domain B with SIGINT and confirm Domain A logs the session closure.

Record logs and exact commit IDs with the test results. A successful heartbeat proves control-channel liveness, not metadata publication, service reachability, anonymity, or resilience against traffic analysis.

## Current prototype boundaries

- One explicitly configured peer per daemon process.
- Domain B initiates the connection; Domain A accepts it. Avoid configuring both sides to initiate simultaneous connections.
- Metadata publication uses an immutable local outbox and replay on each session. There are no delivery acknowledgements, per-peer cursors, or automatic outbox garbage collection.
- No service discovery, service authentication/authorization, route exchange, forwarding, or firewall changes.
- No automatic certificate renewal, key rotation, peer enrollment, or recovery workflow.
- No independent security review; this is a lab prototype, not a production-ready federation deployment.
