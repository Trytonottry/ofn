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

Only Phase 0 documentation is being established. No implementation milestone should be marked complete until its acceptance criteria are demonstrated and recorded.
