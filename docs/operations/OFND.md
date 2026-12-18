# Running the initial `ofnd` prototype

`ofnd` is the first executable OFN gateway runtime. It is an experimental two-domain prototype, not a production-ready federation service.

The current runtime supports one explicitly configured peer per process. It accepts inbound TCP/TLS connections, optionally maintains one outbound connection, negotiates the OFN control session, exchanges heartbeats, and accepts signed metadata announcements and withdrawals into the local persistent state store.

It does **not** publish local metadata, authorize access to services, exchange routes, forward traffic, modify firewall rules, or provide a multi-peer trust store.

## Build

Use the Go version declared in `go.mod`:

```sh
go build -trimpath -ldflags="-s -w" -o ofnd ./cmd/ofnd
```

## Provision identities and keys

Each domain needs a stable random Domain ID:

```sh
openssl rand -hex 32
```

Each gateway needs a TLS key pair. The initial runtime uses the same certificate for inbound and outbound TLS, so the leaf certificate must permit both server and client authentication:

```sh
umask 077
openssl req -x509 -newkey ed25519 -nodes -days 365 \
  -keyout tls.key -out tls.crt \
  -subj "/CN=ofn-gateway" \
  -addext "keyUsage=digitalSignature" \
  -addext "extendedKeyUsage=serverAuth,clientAuth"
chmod 0600 tls.key
```

Calculate the peer's TLS SPKI fingerprint from its certificate:

```sh
openssl x509 -in peer-tls.crt -pubkey -noout \
  | openssl pkey -pubin -outform DER \
  | sha256sum
```

Copy the 64-character hexadecimal digest into `peer_tls_spki_sha256`. This is the SHA-256 digest of DER SubjectPublicKeyInfo, not the certificate fingerprint.

Generate a domain metadata-signing key pair. The daemon currently needs only the **peer's raw 32-byte Ed25519 public key** to verify received metadata:

```sh
openssl genpkey -algorithm ED25519 -out metadata-signing.key
openssl pkey -in metadata-signing.key -pubout -outform DER \
  | tail -c 32 > metadata-signing.pub
chmod 0600 metadata-signing.key
chmod 0644 metadata-signing.pub
```

Keep the metadata private key outside the daemon's runtime configuration. The current `ofnd` process does not sign or publish metadata.

## Configure

Start from [the example configuration](../examples/ofnd.json). Configure the same peer identity on both sides, with the local and peer values reversed:

- `domain_id`: this gateway's Domain ID.
- `peer_domain_id`: the one explicitly trusted remote Domain ID.
- `peer_tls_spki_sha256`: the remote gateway's TLS SPKI fingerprint.
- `peer_metadata_public_key_file`: the remote domain's raw 32-byte Ed25519 metadata public key.
- `tls_certificate_file` / `tls_private_key_file`: this gateway's TLS certificate and private key.
- `state_file`: persistent accepted metadata revisions and withdrawal tombstones.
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
- No local metadata publication or signing API in the daemon.
- No CLI for key generation or peer management.
- No systemd unit, packaging, automatic certificate rotation, or key recovery.
- No cross-process locking for the metadata state file; run one daemon process per state file.
- A privileged local actor or restoration of an old state backup can roll back local anti-replay state.
- A successful peering/control session does not authorize service access or routing.
- The prototype has not undergone an independent security review.

Do not describe this runtime as anonymous, censorship-proof, or production-hardened.
