# Using `ofnctl`

`ofnctl` provisions local identity and TLS material and creates signed metadata publication records for the initial `ofnd` prototype. It uses Go's standard cryptographic libraries and does not add runtime dependencies.

## Build

```sh
go build -trimpath -ldflags="-s -w" -o ofnctl ./cmd/ofnctl
```

## Generate a domain identity

```sh
sudo install -d -o ofn -g ofn -m 0700 /etc/ofn/identity
sudo -u ofn ./ofnctl identity init -dir /etc/ofn/identity
```

The command creates:

| File | Format | Permissions | Purpose |
|---|---|---:|---|
| `domain-id` | 64 lowercase hexadecimal characters + newline | 0600 | Stable 256-bit Domain ID |
| `metadata-signing.key` | Raw 64-byte Ed25519 private key | 0600 | Signs domain metadata |
| `metadata-signing.pub` | Raw 32-byte Ed25519 public key | 0644 | Shared with peers for metadata verification |

The private key is not printed. Keep it secret and include it in encrypted backups. The command refuses to overwrite existing files; it does not rotate or recover an identity.

## Generate the gateway TLS identity

```sh
sudo install -d -o ofn -g ofn -m 0700 /etc/ofn/tls
sudo -u ofn ./ofnctl tls init -dir /etc/ofn/tls -common-name ofn-gateway
```

The command creates a self-signed Ed25519 certificate and PKCS#8 PEM private key:

- `tls.crt`: certificate, mode 0644.
- `tls.key`: private key, mode 0600.

The certificate is valid for both TLS server and client authentication because the initial daemon uses one certificate for inbound and outbound connections. The default validity is 365 days; `-validity` accepts a Go duration up to five years. The certificate is authenticated by an out-of-band SPKI pin, not by its common name or a public CA.

The command refuses to overwrite existing output files. It does not renew or rotate a certificate.

## Calculate a peer pin

Obtain the peer's TLS certificate through an authenticated out-of-band channel, then calculate its SPKI fingerprint:

```sh
./ofnctl tls fingerprint -cert peer-tls.crt
```

Copy the resulting 64-character hexadecimal SHA-256 digest into your local `peer_tls_spki_sha256` configuration field. Exchange and verify the fingerprint out of band; do not trust a fingerprint delivered only over the connection it is meant to authenticate.

The fingerprint is SHA-256 over DER SubjectPublicKeyInfo, matching the pin format used by `ofnd`.

## Validate daemon configuration

After writing `/etc/ofn/ofnd.json` from the [configuration example](../examples/ofnd.json):

```sh
./ofnctl config check -config /etc/ofn/ofnd.json
```

This checks strict JSON parsing, Domain IDs, peer pin syntax, peer metadata public-key size, TLS key-pair loading, and the local metadata state file. It does not connect to the peer or prove that the configured pin belongs to the claimed peer.

## Sign and queue metadata

Create a payload file containing the opaque application metadata bytes, then queue a signed announcement:

```sh
./ofnctl metadata publish \\
  -object-id domain-info \\
  -type domain \\
  -revision 1 \\
  -payload ./domain-info.cbor \\
  -expires-in 24h \\
  -outbox /var/lib/ofn/outbox
```

Run the command as the `ofn` account that owns the identity and outbox. It reads the local `domain-id` and raw Ed25519 private key, checks that the key file is regular and mode `0600` or stricter, signs the metadata object, and writes an immutable CBOR record into the outbox. Increment the revision for every changed object. Reusing an existing object/revision/type record is rejected rather than overwritten.

Withdraw a previously published object at its current revision:

```sh
./ofnctl metadata withdraw \\
  -object-id domain-info \\
  -revision 1 \\
  -outbox /var/lib/ofn/outbox
```

Set `outbox_directory` in `ofnd.json` to the same directory. `ofnd` sends all validated `.cbor` records after each peer session is established and polls for new records every two seconds while the session is active. Announcement records sort before withdrawal records for the same object and revision. The receiver validates the authenticated peer Domain ID, pinned metadata signing key, signature, expiry, and revision before persisting the result.

Outbox records are intentionally retained and replayed after reconnect. This provides retry by replay and relies on receiver-side idempotency, but it is **not** a delivery acknowledgement protocol. There is currently no per-peer cursor, success receipt, or garbage collection. Keep the outbox bounded and back it up with the local domain's operational data.

The payload is opaque to OFN at this stage. OFN verifies its signed envelope but does not define or interpret domain/service payload schemas yet.

## Security and operational boundaries

- Run provisioning as the account that owns the OFN key material, or use a controlled privileged provisioning workflow.
- Transfer peer public keys, TLS certificates, and SPKI fingerprints over an authenticated channel and verify them independently.
- Never transfer `metadata-signing.key` or `tls.key` to a peer.
- Store private keys in protected backups; do not put them in Git, container images, or support bundles.
- `ofnctl` currently has no peer enrollment, key rotation, revocation, hardware-backed key storage, or recovery workflow.
- Generated self-signed TLS certificates are not automatically renewed.
- The prototype has not undergone an independent security review.
