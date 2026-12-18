# OFN Architecture

**Status:** Conceptual baseline; not a protocol specification.

## 1. System model

OFN consists of independently administered network domains connected through explicitly configured or discovered federation relationships.

A domain may contain one or more routers, service nodes, user devices, and local infrastructure services. A domain can operate without participating in any federation.

A federation relationship is a policy-controlled agreement to exchange selected information or provide selected services. It does not imply common ownership or unrestricted transit.

## 2. Logical layers

### 2.1 Transport

Provides packet or stream connectivity using available media: Ethernet, fiber, Wi-Fi, point-to-point radio, satellite, or existing IP networks.

Transport-specific mechanisms are outside the core federation protocol unless an explicit adapter is required.

### 2.2 Network and routing

Provides addressing and reachability within a domain and, where agreed, between domains.

Requirements:
- support IPv4 and IPv6 environments;
- distinguish local routes from inter-domain route announcements;
- authenticate the origin and integrity of control-plane announcements;
- apply import, export, and transit policies;
- define expiry, withdrawal, and stale-state behavior;
- prevent route acceptance from implicitly granting application access.

Candidate technologies such as static routing, Babel, and BGP require evaluation against deployment requirements. No routing protocol is selected by this document.

### 2.3 Identity and trust

Identifies users, devices, services, and domains through cryptographic keys and signed statements.

Identity is pseudonymous by default. A key identifier is not a verified civil identity. Key lifecycle, rotation, revocation, delegation, recovery, and device enrollment require explicit specifications.

Trust is scoped and local to the relying domain. There is no mandatory global reputation score or universal trust authority.

### 2.4 Federation

Coordinates domain discovery, peering metadata, and exchange of selected route and service announcements.

A domain description should be:
- authenticated by a domain-controlled key;
- versioned and schema-validated;
- time-bounded;
- withdrawable or supersedable;
- evaluated against local policy before use.

Discovery is not authorization. A discovered domain or service remains untrusted until local verification and policy evaluation succeed.

No single discovery mechanism is mandated. Static configuration, exchanged signed documents, and replicated directories may be evaluated as alternatives.

### 2.5 Resource and service layer

Allows domains to publish services and resources with explicit access policies. Examples include software repositories, documentation libraries, file services, messaging, and collaboration tools.

Resource ownership and replication policy remain with the operator. Global replication is not assumed. Content addressing and integrity hashes may be used where useful, but they do not establish publisher authenticity by themselves.

### 2.6 Application layer

Applications use ordinary, documented interfaces and may federate independently of network routing. An application federation relationship must not be inferred solely from network-level peering.

## 3. Cross-cutting concerns

### Security

Encryption in transit, authentication, authorization, key lifecycle, secure updates, and abuse controls must be designed at each trust boundary. Reuse reviewed protocols and libraries.

### Observability

Operators need health, reachability, route-change, resource, and security-event telemetry. Telemetry should be configurable, minimized, and locally controlled. Logs must not become a default global tracking system.

### Configuration and operations

Each domain must be independently deployable, upgradeable, backed up, and recoverable. Configuration should be inspectable and exportable. Failure and recovery procedures must be documented.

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

## 6. Initial prototype boundary

The first prototype should demonstrate two independently administered domains, each with at least two nodes, using two available transport paths where practical.

It should demonstrate:
- domain identity and signed domain metadata;
- explicit peering configuration or verified discovery;
- policy-controlled exchange of a small set of routes or service endpoints;
- authenticated access to one test service;
- local service continuity during inter-domain disconnection;
- withdrawal and expiry of stale metadata.

The prototype should not attempt global routing, anonymous networking, distributed consensus, a new IP stack, or a universal resource marketplace.

## 7. Decisions still open

- Domain identifier format and key hierarchy.
- Identity recovery and revocation model.
- Discovery protocol and trust bootstrap.
- Route exchange protocol and address allocation model.
- Service announcement schema.
- Authorization and credential format.
- Metadata minimization requirements.
- Compatibility and protocol versioning.
- Governance decision and appeal procedures.

These decisions require separate design proposals and interoperability tests.
