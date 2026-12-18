# Using `ofnctl`

`ofnctl` provisions the local identity and TLS material used by the initial `ofnd` prototype. It uses Go's standard cryptographic libraries and does not add runtime dependencies.

## Build

```sh
go build -trimpath -ldflags="-s -w" -o ofnctl ./cmd/ofnctl
```

## Generate a domain identity

```sh
sudo install -d -m 0700 /etc/ofn/identity
sudo ./ofnctl identity init -dir /etc/ofn/identity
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
sudo install -d -m 0700 /etc/ofn/tls
sudo ./ofnctl tls init -dir /etc/ofn/tls -common-name ofn-gateway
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

## Security and operational boundaries

- Run provisioning as the account that owns the OFN key material, or use a controlled privileged provisioning workflow.
- Transfer peer public keys, TLS certificates, and SPKI fingerprints over an authenticated channel and verify them independently.
- Never transfer `metadata-signing.key` or `tls.key` to a peer.
- Store private keys in protected backups; do not put them in Git, container images, or support bundles.
- `ofnctl` currently has no peer enrollment, key rotation, revocation, hardware-backed key storage, or recovery workflow.
- Generated self-signed TLS certificates are not automatically renewed.
- The prototype has not undergone an independent security review.
