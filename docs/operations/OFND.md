# Running the initial `ofnd` prototype

`ofnd` is the first executable OFN gateway runtime. It is an experimental two-domain prototype, not a production-ready federation service.

The current runtime supports one explicitly configured peer per process. It accepts inbound TCP/TLS connections, optionally maintains one outbound connection, negotiates the OFN control session, exchanges heartbeats, and accepts correctly signed metadata announcements and withdrawals into the local persistent state store.

Local metadata publication is queued in a durable outbox directory. `ofnd` scans it when a peer control session is established and polls it every two seconds while the session is active. The receiver verifies the signed object or withdrawal and persists its revision state. Outbox records are retained and replayed on subsequent sessions; there is no delivery acknowledgement or automatic outbox garbage collection yet. The daemon still does **not** authorize access to services, exchange routes, forward traffic, modify firewall rules, or provide a multi-peer trust store.

## Build

Use the Go version declared in `go.mod`:

```sh
go build -trimpath -ldflags="-s -w" -o ofnd ./cmd/ofnd
```

## Provision identities and keys

Use [`ofnctl`](OFNCTL.md) to generate local identity and TLS material. This avoids manual key-format conversion and keeps private-key permissions consistent:

```sh
sudo install -d -o ofn -g ofn -m 0700 /etc/ofn/identity /etc/ofn/tls /var/lib/ofn
sudo -u ofn ./ofnctl identity init -dir /etc/ofn/identity
sudo -u ofn ./ofnctl tls init -dir /etc/ofn/tls -common-name ofn-gateway
```

The generated `domain-id` contains the local Domain ID. `metadata-signing.key` is the raw 64-byte Ed25519 private key; `metadata-signing.pub` is the raw 32-byte public key. Keep the private key protected and share only the public key.

The TLS certificate and private key are `tls.crt` and `tls.key`. The certificate supports both server and client authentication. The private key is written with mode `0600`.

Obtain the peer's TLS certificate and metadata public key through an authenticated out-of-band channel. Calculate the TLS SPKI pin with:

```sh
./ofnctl tls fingerprint -cert peer-tls.crt
```

The 64-character result is the SHA-256 digest of DER SubjectPublicKeyInfo, not the certificate fingerprint. Verify the value independently with the peer operator before configuring it. Never exchange private keys.

## Configure

Start from [the example configuration](../examples/ofnd.json). Configure each side with its own local identity and the other domain's verified peer identity. See the [two-domain deployment runbook](TWO-DOMAIN-LAB.md) for a complete listener/connector example. The local and peer values are reversed on the two gateways:

- `domain_id`: this gateway's Domain ID.
- `peer_domain_id`: the one explicitly trusted remote Domain ID.
- `peer_tls_spki_sha256`: the remote gateway's TLS SPKI fingerprint.
- `peer_metadata_public_key_file`: the remote domain's raw 32-byte Ed25519 metadata public key.
- `tls_certificate_file` / `tls_private_key_file`: this gateway's TLS certificate and private key.
- `state_file`: persistent accepted metadata revisions and withdrawal tombstones.
- `outbox_directory`: optional local directory containing signed announcements and withdrawals queued by `ofnctl`; all `.cbor` records are replayed in filename order after session establishment and new records are picked up by the two-second poll. The outbox reader is bounded to 4,096 records and 32 MiB total.
- `listen_address`: optional inbound listener address.
- `connect_address`: optional outbound peer address.

At least one of `listen_address` or `connect_address` is required. A typical lab setup has Domain A listening and Domain B connecting. Do not configure both sides to repeatedly connect to each other unless duplicate simultaneous sessions are intentional.

The TLS private key must be a regular file with permissions `0600` or stricter. The metadata public key file must contain exactly 32 raw bytes. The state directory is created with mode `0700`; the state file is written with mode `0600`.

## Validate and run

```sh
./ofnd -config ./ofnd.json -check
./ofnd -config ./ofnd.json
```

Run the daemon under a dedicated unprivileged service account. Do not expose the listener to untrusted networks: the TLS pin rejects unknown keys, but connection and handshake resource limits are not a substitute for network-level exposure controls.

On SIGINT or SIGTERM, the daemon attempts an orderly control-session close. Outbound connections retry every three seconds after a disconnect. The listener accepts at most eight concurrent connections, all authenticated against the one configured peer pin.

## Current limitations

- One peer identity and one metadata verification key per process.
- No delivery acknowledgements, outbox garbage collection, or per-peer delivery cursor; records are replayed on every established session.
- `ofnctl` can provision local identity and TLS material and validate local configuration; it does not yet manage peers.
- No systemd unit, packaging, automatic certificate rotation, peer enrollment, or key recovery.
- No cross-process locking for the metadata state file or outbox; run one daemon process per state/outbox pair.
- A privileged local actor or restoration of an old state backup can roll back local anti-replay state.
- A successful peering/control session does not authorize service access or routing.
- The prototype has not undergone an independent security review.

Do not describe this runtime as anonymous, censorship-proof, or production-hardened.
