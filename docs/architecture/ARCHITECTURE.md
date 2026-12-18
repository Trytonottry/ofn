# OFN Architecture

**Status:** Conceptual baseline; not a protocol specification.

## 1. System model

OFN consists of independently administered network domains connected through explicitly configured or discovered federation relationships.

A domain may contain one or more routers, service nodes, user devices, and local infrastructure services. A domain can operate without participating in any federation.

A federation relationship is a policy-controlled agreement to exchange selected reachability information or provide selected services. It does not imply common ownership or unrestricted transit.

## 2. Logical layers

### 2.1 Physical and transport layer

Provides packet connectivity using available media: Ethernet, fiber, Wi-Fi, point-to-point radio, satellite, or existing IP networks.

OFN should use existing IP-capable transports wherever possible. A transport adapter is justified only when a deployment cannot expose ordinary IP connectivity. Transport-specific mechanisms remain separate from federation identity and policy.

### 2.2 Network and routing

Provides addressing and reachability within a domain and, where agreed, between domains.

Requirements:
- support IPv4 and IPv6 environments over time;
- distinguish local routes from inter-domain routes;
- authenticate the origin and integrity of control-plane announcements before they can influence routing;
- apply explicit import, export, and transit policies;
- define expiry, withdrawal, and stale-state behavior;
- prevent route acceptance from implicitly granting application access.

**Initial data-plane profile:** use WireGuard for an encrypted L3 tunnel and operator-configured static routes between two non-overlapping IPv4 site prefixes. This is a deployment profile for the first working intranet MVP, not a new OFN transport protocol. WireGuard peer keys are distinct from OFN domain and metadata-signing keys. Their relationship must be provisioned and verified explicitly.

The initial profile deliberately excludes dynamic route exchange, automatic interface/route/firewall changes, IPv6, and multi-path failover. Evaluate Babel or another established routing protocol only after static routing has been exercised in a real two-domain deployment.

### 2.3 Identity and trust

Identifies users, devices, services, and domains through cryptographic keys and signed statements.

Identity is pseudonymous by default. A key identifier is not a verified civil identity. Key lifecycle, rotation, revocation, delegation, recovery, and device enrollment require explicit specifications.

Trust is scoped and local to the relying domain. There is no mandatory global reputation score or universal trust authority.

### 2.4 Federation control plane

Coordinates domain discovery, peering metadata, and exchange of selected route and service announcements.

A domain description should be:
- authenticated by a domain-controlled key;
- versioned and schema-validated;
- time-bounded;
- withdrawable or supersedable;
- evaluated against local policy before use.

Discovery is not authorization. A discovered domain or service remains untrusted until local verification and policy evaluation succeed.

The existing `ofnd` TLS control channel is a control-plane connection. It is not the user data path and does not itself provide LAN-to-LAN connectivity. It must not be confused with a WireGuard tunnel or be allowed to modify network configuration implicitly.

### 2.5 Resource and service layer

Allows domains to publish services and resources with explicit access policies. Examples include software repositories, documentation libraries, file services, messaging, and collaboration tools.

Resource ownership and replication policy remain with the operator. Global replication is not assumed. Service authentication and authorization remain separate from network reachability.

### 2.6 Application layer

Applications use ordinary, documented interfaces and may federate independently of network routing. An application federation relationship must not be inferred solely from network-level peering.

## 3. Cross-cutting concerns

### Security

Encryption in transit, authentication, authorization, key lifecycle, secure updates, and abuse controls must be designed at each trust boundary. Reuse reviewed protocols and libraries. A tunnel encrypts traffic but does not make remote users or services trusted.

### Observability

Operators need health, tunnel state, reachability, route-change, resource, and security-event telemetry. Telemetry should be configurable, minimized, and locally controlled. Logs must not become a default global tracking system.

### Configuration and operations

Each domain must be independently deployable, upgradeable, backed up, and recoverable. Configuration should be inspectable and exportable. Failure and recovery procedures must be documented. The initial data-plane MVP uses explicit operator-managed network configuration; automation is a later capability, not a prerequisite.

### Governance

Common protocol specifications are developed through open processes. Local operators retain control over deployment policy.

## 4. Trust boundaries

At minimum, distinguish:
1. user device to local domain;
2. service to service within a domain;
3. domain to domain control plane;
4. domain to domain data plane;
5. operator to infrastructure management plane;
6. software supply chain to deployed node.

Each boundary requires explicit authentication, authorization, and failure handling.

## 5. Failure model

The architecture must tolerate, where practical:
- loss of an external transport;
- loss of a peer domain;
- failure of optional discovery infrastructure;
- stale or withdrawn announcements;
- a compromised service node;
- partial network partitions.

Local operation should not require continuous access to a global service. Recovery and consistency behavior during partitions must be specified per subsystem.

## 6. Initial working intranet MVP

The first user-visible prototype is two independently administered IPv4 domains, each with a local LAN, a gateway, and at least one local service.

It must demonstrate:
- a WireGuard L3 tunnel over an available IP-capable transport;
- non-overlapping site prefixes and explicit static routes;
- an authenticated user or client reaching one specifically allowed remote TCP service;
- firewall denial of unrelated inter-domain traffic;
- local service continuity when the inter-domain tunnel or remote gateway is unavailable;
- repeatable operator-driven setup and recovery.

This milestone is intentionally narrower than a complete federation. It does not require automatic route distribution, dynamic routing, service discovery, multi-path transport, or an OFN-managed tunnel. Its purpose is to prove that the architecture provides useful inter-domain connectivity without sacrificing local autonomy.

## 7. Decisions still open

- Domain identifier format and key hierarchy.
- Identity recovery and revocation model.
- Discovery protocol and trust bootstrap.
- Route exchange protocol and address allocation model beyond the initial static IPv4 profile.
- Service announcement schema.
- Authorization and credential format.
- Metadata minimization requirements.
- Compatibility and protocol versioning.
- Governance decision and appeal procedures.

These decisions require separate design proposals and interoperability tests.
