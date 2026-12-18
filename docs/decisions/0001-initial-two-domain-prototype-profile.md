# ADR-0001: Initial Two-Domain Prototype Profile

**Status:** Proposed  
**Date:** 2026-12-18  
**Scope:** Phase 2 prototype only

## Context

RFC-0001 through RFC-0004 define the required trust and control-plane boundaries but intentionally leave implementation choices open. The first prototype needs one small, reproducible profile. It must demonstrate authenticated domain-to-domain control communication without introducing routing, transit, a global coordinator, or a new network layer.

This decision is deliberately limited to the first prototype. It is not a permanent protocol mandate and does not claim production readiness.

## Decisions

### 1. Implementation language and process model

- Implement the reference node in **Go**.
- Provide one long-running daemon, `ofnd`, per federation gateway.
- Provide a small CLI, `ofnctl`, for key generation, configuration validation, peer inspection, and local status.
- Use the Go standard library wherever it provides the required functionality.
- Keep the daemon stateless with respect to remote availability: local configuration and accepted metadata remain usable while a peer is offline.

No Kubernetes, service mesh, message broker, blockchain, or external database is required for this prototype.

### 2. Initial transport profile

Use **TCP with TLS 1.3 mutual authentication** for the control channel.

Reasons:
- TLS 1.3 is a standardized, widely reviewed secure-channel protocol.
- Go's standard library provides TLS 1.3 without an additional transport dependency.
- A stream transport is sufficient for the low-volume control plane.
- It does not require tunnel interfaces, route changes, IP forwarding, or firewall automation.
- It leaves the option to add QUIC or another profile after an actual reachability requirement is demonstrated.

The daemon MUST:
- require TLS 1.3; no plaintext or TLS downgrade fallback;
- authenticate both endpoints;
- validate the remote certificate public-key fingerprint against an operator-provisioned peer entry;
- bind that peer entry to the expected Domain ID;
- reject a valid certificate presented for an unexpected Domain ID;
- listen only on explicitly configured addresses;
- impose handshake, connection, read, and write deadlines.

The trust store is local configuration. No public CA, global certificate authority, or automatic trust-on-first-use is introduced.

### 3. Identity bootstrap for the prototype

Each domain receives:
- one opaque, randomly generated 256-bit Domain ID;
- one Ed25519 metadata-signing key pair;
- a separate TLS key pair for each federation gateway node.

The local peer configuration explicitly binds the expected Domain ID to:
- the metadata-signing public key;
- the allowed gateway TLS certificate public-key fingerprint;
- the endpoint and permitted control-plane scope.

This is an operator-provisioned trust anchor, consistent with RFC-0001 and RFC-0002. Discovery is not part of the first prototype.

Private keys MUST be stored separately from public configuration, with restrictive filesystem permissions. Secret material MUST NOT be logged or included in diagnostic bundles.

For this prototype, metadata is signed directly by the domain metadata-signing key. A delegated operational-key hierarchy, online/offline root separation, automated rotation, and recovery workflow are deferred. The prototype MUST document this limitation and MUST NOT be described as production key management.

### 4. Message encoding and framing

Use **deterministic CBOR** for control-plane messages and signed metadata.

Use a four-byte unsigned big-endian length prefix before each CBOR message. The receiver MUST reject:
- zero-length frames;
- frames larger than the configured maximum (initial default: 1 MiB);
- malformed CBOR;
- unsupported protocol versions;
- unknown mandatory message types.

Use a maintained Go CBOR implementation that supports deterministic encoding and strict decoding. The prototype selects `github.com/fxamacker/cbor/v2` v2.10.0 and RFC 8949 Core Deterministic Encoding. The exact version is pinned in `go.mod`.

The decoder MUST reject duplicate map keys, indefinite-length items, tags, unknown struct fields, excessive nesting or collection sizes, trailing data, and non-deterministic encodings. It MUST enforce the same 1 MiB maximum encoded size as the initial frame limit. Decoding MUST NOT partially modify the caller's destination when validation fails.

Fixed encoding vectors and negative tests MUST cover these rules before the first interoperability claim.

Signatures MUST cover the deterministic encoded metadata payload and an explicit domain-separation context identifying the OFN object type and protocol family. Implementations MUST NOT sign arbitrary map encodings or re-serialized untrusted input.

### 5. Initial message set and wire envelope

Implement only the RFC-0004 messages needed by the first test plan:
- greeting, including protocol version range and capability advertisement;
- metadata announcement;
- metadata withdrawal;
- heartbeat;
- structured error;
- orderly session close.

Capability negotiation is carried in the greeting for the initial profile; a separate capability-update message is not defined. Unknown optional capabilities are ignored by negotiation logic; unknown mandatory capabilities fail negotiation. Capability advertisement does not grant authorization.

Every control message uses a deterministic-CBOR envelope with:
- `version`: unsigned 16-bit envelope version, initially `1`;
- `type`: one of the defined message discriminators;
- `session_epoch`: 128-bit cryptographically random session identifier;
- `sequence`: positive unsigned 64-bit session-scoped sequence number;
- `payload`: a byte string containing the deterministic-CBOR encoding of the typed payload.

The nested payload encoding keeps message-specific schemas strict: unknown fields are rejected by the common codec. The initial message discriminators are `greeting`, `metadata_announcement`, `metadata_withdrawal`, `heartbeat`, `error`, and `close`. Unknown message types are rejected; no remote operation is inferred from an unknown type.

The greeting carries the protocol family identifier, supported minimum/maximum protocol versions, sender Domain ID, bounded capability identifiers with mandatory/optional flags, and an optional bounded implementation identifier. The receiver MUST compare the sender Domain ID with the authenticated TLS channel identity before accepting the greeting.

Metadata announcements carry an opaque RFC-0001 signed metadata object; metadata withdrawal carries an object identifier, non-zero revision, and Ed25519 signature. The withdrawal signature covers the deterministic-CBOR encoding of `{domain_id, object_id, revision}`, prefixed by the domain-separation context `OFN-METADATA-WITHDRAWAL\\x00v1\\x00`. The Domain ID is the authenticated remote domain and the verification key is the metadata-signing key pinned in local peer configuration. Cryptographic verification, signer scope, revision/freshness checks, and local authorization remain the responsibility of the metadata-processing layer and MUST occur before state changes.

The common envelope requires a non-zero session epoch and positive sequence number. Session sequence/replay enforcement is performed by the session state machine, not by the serialization codec. The initial schema limits capability count to 64, capability identifiers to 128 ASCII characters, implementation identifiers to 128 bytes, error details to 512 bytes, and signed metadata payloads to 768 KiB. The outer encoded message remains subject to the 1 MiB codec/frame limit.

Do not implement arbitrary RPC, route announcements, route installation, forwarding, remote configuration, user provisioning, or service authorization in this milestone.

### 6. Persistence

Use local files for initial configuration and key material. Persist accepted metadata revision/withdrawal state in a small local SQLite database only if the implementation demonstrates that atomic file-backed state is insufficient; the first implementation should prefer a single-writer, atomic state file to minimize dependencies.

Any persisted anti-replay state MUST survive daemon restart. A restart MUST NOT make a previously rejected stale revision acceptable. The first implementation uses one deterministic-CBOR state file, one writer per daemon process, a temporary file in the same directory, file `fsync`, atomic rename, and directory `fsync`. Newly written state files use mode `0600`; no cross-process writer coordination is provided. Revision tombstones are retained after withdrawal and expiry so an older announcement cannot become acceptable after restart.

### 7. Deployment topology

The first integration test uses two independently administered domains. Each domain has:
- one federation gateway running `ofnd`;
- one separate local test-service node.

The gateway-to-gateway control channel is the only inter-domain control connection in this milestone. The local service node verifies that local services remain available when the remote gateway is stopped.

A second gateway per domain and multi-path transport are follow-on tests after the single-gateway exchange is repeatable. This keeps the first test small while preserving a two-node-per-domain lab topology.

No route exchange or transit is enabled. Any test-service access is configured explicitly and is not inferred from peering or control-channel establishment.

## Consequences and limitations

Positive:
- Small implementation surface and few runtime dependencies.
- No kernel modules, tunnel interfaces, route changes, or privileged networking operations are required.
- Transport identity, domain identity, and metadata authorization remain distinct.
- The prototype can be exercised on ordinary Linux hosts and existing IP connectivity.

Negative / deferred:
- TCP/TLS does not provide path diversity or seamless roaming.
- Static fingerprint pinning makes key rotation an explicit operator action.
- A single domain metadata-signing key is not a complete production key hierarchy.
- The prototype does not provide anonymity or conceal endpoint/timing metadata.
- Service authorization and route exchange remain unimplemented.

These limitations are acceptable for a controlled prototype and MUST be revisited before production deployment.

## Acceptance criteria for this profile

The first implementation milestone is complete only when automated tests demonstrate:

1. Two domains with distinct Domain IDs establish mutually authenticated TLS 1.3 control sessions.
2. An unknown certificate fingerprint is rejected.
3. A certificate pinned to a different Domain ID is rejected.
4. A valid TLS session does not create peering without an explicit local peer entry.
5. Valid deterministic-CBOR metadata signatures are accepted.
6. Modified, malformed, expired, stale, and replayed metadata are rejected.
7. Duplicate announcements are idempotent.
8. An authenticated withdrawal prevents an older announcement from restoring the withdrawn revision.
9. Unsupported mandatory protocol versions/capabilities are rejected.
10. Oversized frames are rejected before unbounded allocation.
11. Daemon restart preserves anti-replay state.
12. Remote disconnection does not disable local test services.
13. No route, forwarding, firewall, or service-access policy is changed implicitly.

## Revisit triggers

Revisit this ADR only when:
- TCP reachability is insufficient in a demonstrated deployment;
- multiple gateways or path failover are required;
- certificate pinning creates an operationally unacceptable rotation burden;
- measured state volume makes atomic local files inadequate;
- an independent implementation needs a more precise interoperable profile.

Do not add infrastructure or dependencies solely in anticipation of these cases.
