# OFN Roadmap

**Status:** Proposed sequence. Milestones are acceptance-based, not calendar commitments.

## Phase 0 — Architecture baseline

**Goal:** agree on purpose, constraints, threat assumptions, and project process.

Deliverables:
- vision and design principles;
- conceptual architecture;
- initial threat model;
- governance proposal;
- explicit non-goals and open decisions.

Exit criteria:
- internal consistency review completed;
- unresolved decisions are tracked;
- no planned capability is represented as implemented.

## Phase 1 — Requirements and protocol boundaries

**Goal:** turn the conceptual model into testable requirements.

Deliverables:
- terminology and domain model;
- identity and key lifecycle requirements;
- discovery and peering requirements;
- route and service announcement requirements;
- trust and authorization model;
- failure and partition requirements;
- protocol versioning approach.

Exit criteria:
- requirements have identifiers and acceptance criteria;
- protocol boundaries and trust boundaries are explicit;
- candidate standards are evaluated rather than selected by habit.

## Phase 2 — Two-domain prototype

**Goal:** demonstrate a minimal federation between independently administered domains.

Proposed scope:
- two domains, each with multiple nodes;
- domain-controlled signing keys;
- signed, expiring domain and service metadata;
- explicit peering and local policy;
- one authenticated test service;
- local operation during inter-domain disconnection;
- documented setup and recovery.

Exit criteria:
- repeatable deployment from documentation;
- negative tests for invalid signatures and unauthorized announcements;
- stale announcement expiry and withdrawal verified;
- local services remain available during federation loss.

## Phase 3 — Routing and transport resilience

**Goal:** validate multi-path connectivity and controlled route exchange.

Deliverables:
- evaluated routing approach;
- route import/export policy;
- path failure and recovery tests;
- IPv4/IPv6 behavior documented;
- operational telemetry and diagnostics.

Exit criteria:
- route changes are bounded and observable;
- invalid or unauthorized routes are rejected;
- transport loss does not silently bypass policy.

## Phase 4 — Resource discovery and service federation

**Goal:** publish and access selected resources across domains.

Deliverables:
- versioned service metadata;
- service authentication and authorization;
- resource ownership and replication policy;
- cache and integrity behavior where required.

Exit criteria:
- service discovery does not grant access by itself;
- operators can withdraw resources;
- replication is explicit and policy-controlled.

## Phase 5 — Interoperability and independent implementations

**Goal:** demonstrate that specifications are not tied to one implementation.

Deliverables:
- protocol conformance tests;
- test vectors and reference fixtures;
- independent implementation or external interoperability exercise;
- compatibility and upgrade guidance.

Exit criteria:
- independent implementations pass the agreed conformance suite;
- version negotiation and failure behavior are documented.

## Phase 6 — Operational maturity

**Goal:** make deployments maintainable by communities.

Deliverables:
- upgrade and rollback procedures;
- backup and recovery guidance;
- monitoring and incident response;
- security review and disclosure process;
- performance and capacity guidance;
- governance charter.

Exit criteria:
- repeatable operations under documented failure scenarios;
- independent security review completed before production claims.

## Explicitly deferred

The following are out of scope until justified by demonstrated requirements:
- global public routing;
- a new IP stack;
- custom cryptographic primitives;
- blockchain or token-based governance;
- mandatory global identity or naming services;
- universal distributed storage;
- automatic trust or reputation scoring;
- large-scale anonymity claims.

## Current status

Phase 0 and the initial Phase 1 specification set have been drafted. Phase 2 implementation is in progress; it is not complete.

Implemented and covered by CI:
- Domain ID generation and parsing, Ed25519 metadata signing primitives.
- Bounded length-prefixed framing and strict deterministic-CBOR encoding.
- Typed control-plane envelopes and session sequence enforcement.
- TLS 1.3 mutual authentication with operator-provisioned SPKI pins bound to Domain IDs.
- Session greeting, protocol-version and capability negotiation.
- Framed control channels with heartbeat and orderly close.
- Two-domain integration test covering channel establishment, heartbeat exchange, reconnect, and availability of independently hosted local test services.
- Daemon-level gateway-loss test verifying that independently hosted local TCP services remain reachable after the remote gateway is stopped.
- Signed metadata object encoding and verification, including domain/key binding, signature integrity, expiry, and configurable clock-skew checks.
- Persistent metadata revision state with atomic file replacement, idempotent announcements, rollback rejection, and durable withdrawal tombstones.
- Domain-separated Ed25519 withdrawal signatures and control-plane payload processing for metadata announcements/withdrawals.

Implemented and covered by CI (continued):
- Initial `ofnd` runtime with strict JSON configuration parsing and local TLS private-key permission checks.
- Inbound listener and outbound peer dial/reconnect loop for one operator-configured peer.
- TLS 1.3 mutual authentication, pinned peer identity, session negotiation, heartbeat, graceful shutdown, and bounded connection handling.
- Runtime processing of authenticated metadata announcements and withdrawals into the persistent revision store.
- `ofnctl metadata publish` and `metadata withdraw` commands that create signed immutable outbox records.
- `ofnd` replays the configured outbox after session establishment and polls for new records during active sessions; receiver-side signature, expiry, revision, and withdrawal validation are exercised by a two-node integration test.
- Configuration validation tests, including rejection of permissive TLS private-key permissions.
- Two-node daemon-runtime integration test covering pinned TLS establishment, control-session negotiation, and orderly shutdown.
- Initial deployment and configuration documentation with a sample JSON configuration.
- Reproducible two-domain deployment runbook covering independent provisioning, authenticated out-of-band public-key/pin exchange, listener/connector configuration, startup, and failure/recovery checks.

Not yet implemented:
- Peer configuration management, local status, key rotation, revocation, and recovery workflows.
- Multiple peers per daemon.
- systemd packaging, upgrade/recovery procedures, and operational observability beyond structured logs.
- Delivery acknowledgements and outbox garbage collection.
- End-to-end service authentication/authorization and service discovery.

No phase is complete until all of its exit criteria are demonstrated.
