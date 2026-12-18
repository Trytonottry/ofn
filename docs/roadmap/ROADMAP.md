# OFN Roadmap

**Status:** Reoriented toward a working community intranet. Milestones are acceptance-based, not calendar commitments.

## Product objective

OFN is intended to let independently operated local networks exchange access to explicitly shared resources over available transports, while retaining local autonomy and continuing local operation during external connectivity loss.

The first useful result is not a complete federation protocol. It is a reproducible two-domain deployment in which a user in one local network can reach an explicitly authorized service in another.

## Phase 0 — Architecture baseline

**Goal:** define purpose, constraints, threat assumptions, and project process.

Deliverables:
- vision and design principles;
- conceptual architecture and trust boundaries;
- initial threat model;
- governance proposal;
- explicit non-goals and open decisions.

Status: drafted. Continue revising when implementation exposes a real gap.

## Phase 1 — Control-plane foundation

**Goal:** establish authenticated communication and exchange domain-controlled metadata between independent gateways.

Implemented and covered by CI:
- Domain ID generation and parsing, Ed25519 metadata signing primitives.
- Bounded length-prefixed framing and strict deterministic-CBOR encoding.
- Typed control-plane envelopes and session sequence enforcement.
- TLS 1.3 mutual authentication with operator-provisioned SPKI pins bound to Domain IDs.
- Session greeting, protocol-version and capability negotiation.
- Framed control channels with heartbeat and orderly close.
- Signed metadata object encoding and verification, including domain/key binding, signature integrity, expiry, and configurable clock-skew checks.
- Persistent metadata revision state with atomic file replacement, idempotent announcements, rollback rejection, and durable withdrawal tombstones.
- Initial `ofnd` runtime with strict JSON configuration parsing, inbound listener, outbound peer reconnect, heartbeat, graceful shutdown, and bounded connection handling.
- Runtime processing of authenticated metadata announcements and withdrawals.
- `ofnctl` identity/TLS provisioning and metadata publish/withdraw commands.
- Immutable local outbox, replay after session establishment, and polling for new records during active sessions.
- Two-domain integration tests for channel establishment, metadata exchange, withdrawal, reconnect, and local-service continuity.
- Initial deployment and two-domain lab documentation.

Not implemented:
- Delivery acknowledgements and outbox garbage collection.
- Peer configuration management, status, key rotation, revocation, and recovery workflows.
- Multiple peers per daemon.
- Production packaging and independent security review.

**Scope freeze:** do not add more control-plane features until the data-plane MVP is demonstrated. In particular, delivery ACKs, multi-peer support, dynamic discovery, and automatic peer management are deferred.

## Phase 2 — Two-domain data-plane MVP

**Goal:** connect two independently administered IPv4 networks and provide real, policy-controlled access to one remote service.

Initial implementation profile:
- WireGuard provides the L3 encrypted tunnel; OFN does not implement a tunnel or IP stack.
- Static routes provide reachability between the two site prefixes.
- Routes and WireGuard peers are configured explicitly by operators. The current `ofnd` must not modify interfaces, routes, firewall rules, or forwarding.
- The underlying transport may be an existing IP network or a private IP-capable link, including a radio backhaul.
- Each domain keeps its own LAN, gateway, addressing, firewall, services, and operational control.
- Firewall policy is default-deny between domains and permits only the explicitly selected test service.
- Service authentication remains enforced by the service itself; network reachability is not authorization.
- The first acceptance profile is IPv4 and one active path. IPv6, multi-path failover, dynamic routing, and automatic configuration are deferred.
- WireGuard keys are separate from OFN Domain IDs and metadata-signing keys. Their binding to federation identity remains an explicit operator-managed configuration until a reviewed design exists.

Exit criteria:
1. Two separate LAN prefixes communicate through a WireGuard tunnel and explicit static routes.
2. A client on Domain A successfully reaches one allowed TCP service on Domain B.
3. Unapproved ports and reverse-initiated access are denied by firewall policy.
4. A local service in each domain remains available when the inter-domain tunnel or remote gateway is stopped.
5. The same test succeeds over the selected private IP-capable transport without requiring public Internet connectivity.
6. Restart and recovery procedures are repeatable and do not silently broaden routes or firewall policy.
7. Operators can observe tunnel state, route state, packet loss, and service reachability.
8. The deployment is reproducible from the runbook on ordinary Linux hosts.

The first data-plane milestone is a working manually configured network, not automatic network orchestration by OFN.

## Phase 3 — Controlled service federation

**Goal:** make shared resources discoverable and usable without treating network peering as blanket access.

Deliverables:
- a minimal, versioned service announcement schema;
- explicit service ownership and endpoint information;
- service-level authentication and authorization requirements;
- policy mapping from a peering agreement to individual resources;
- withdrawal and expiry behavior for service records.

Exit criteria:
- users can identify a published service through documented local discovery;
- service access is independently authenticated and authorized;
- withdrawing an announcement removes it from discovery without silently changing unrelated network policy.

## Phase 4 — Resilient transport and routing

**Goal:** improve connectivity across heterogeneous and unreliable links after the single-path data-plane MVP works.

Deliverables:
- evaluation of static routing versus Babel or another established routing protocol;
- multiple transport paths and failover;
- IPv6 support;
- bounded route import/export policy;
- MTU and path-MTU behavior;
- operational telemetry and diagnostics.

Exit criteria:
- path failure and recovery are tested;
- route changes are bounded, authorized, and observable;
- invalid or unauthorized routes are rejected;
- transport loss does not silently bypass policy.

## Phase 5 — Local autonomy and store-and-forward

**Goal:** preserve useful communication and information availability during prolonged partitions.

Potential deliverables, prioritized by demonstrated use cases:
- local DNS and service catalogs;
- selected resource replication and caching;
- asynchronous store-and-forward messaging;
- gateway redundancy;
- delayed synchronization after reconnection.

Do not build a universal distributed storage system or message broker without a concrete workload.

## Phase 6 — Interoperability and operational maturity

**Goal:** make deployments maintainable by independent communities and implementations.

Deliverables:
- protocol conformance tests and test vectors;
- independent implementation or external interoperability exercise;
- upgrade, rollback, backup, and recovery procedures;
- monitoring and incident response;
- independent security review before production claims;
- governance charter and compatibility policy.

## Explicitly deferred

- Delivery ACK protocol and automatic outbox cleanup.
- Multiple peers per daemon and global peer discovery.
- Automatic WireGuard, route, or firewall configuration by `ofnd`.
- BGP or another dynamic routing protocol before static-route MVP evidence.
- Global public routing, a new IP stack, or custom cryptography.
- Blockchain, tokens, mandatory global identity, or universal distributed storage.
- Large-scale anonymity or censorship-immunity claims.

## Current status

Phase 0 is drafted. Phase 1 control-plane implementation is functional in CI but remains experimental. Phase 2 data-plane MVP is the next development target and is **not implemented yet**.

No phase is complete until all of its exit criteria are demonstrated. Passing unit tests for the control plane does not count as a working intranet.
