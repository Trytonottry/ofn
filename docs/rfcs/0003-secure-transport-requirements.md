# RFC-0003: Secure Transport Requirements

**Status:** Draft  
**Authors:** OFN contributors  
**Created:** 2026-12-18  
**Target:** Phase 1 — Requirements and protocol boundaries

## 1. Abstract

This document defines the security, operational, and interoperability requirements for communication between OFN domains and nodes.

It separates the underlying network path from the authenticated OFN communication channel. A reachable IP endpoint is not an authenticated peer; an authenticated peer is not automatically an authorized peer; and an authorized peer is not automatically permitted to exchange routes or carry transit traffic.

This RFC defines requirements and transport-selection criteria. It does not mandate a VPN, overlay, tunnel, transport protocol, or cryptographic implementation.

## 2. Scope

This RFC covers:

- the relationship between network reachability and secure OFN channels;
- peer authentication and binding to RFC-0001 domain identity;
- confidentiality, integrity, replay protection, and session lifecycle;
- transport independence and deployment profiles;
- connection limits, failure behavior, and observability;
- conformance and negative tests.

This RFC does not define:

- Domain IDs, key delegation, or signed metadata (RFC-0001);
- discovery sources and peering lifecycle (RFC-0002);
- route exchange, forwarding, or transit authorization;
- application-level user or service authorization;
- a specific cryptographic suite, transport, tunnel, or wire encoding.

## 3. Normative relationships

An implementation of this RFC MUST preserve the security boundaries in RFC-0001 and RFC-0002.

In particular:

1. Peer identity MUST be validated using an explicitly trusted identity binding under RFC-0001.
2. Discovery data MUST NOT be treated as proof of endpoint or peer identity.
3. A secure channel MUST NOT create or expand a peering agreement.
4. A peering agreement MUST NOT implicitly authorize route exchange, forwarding, or access to every service.
5. Transport establishment MUST NOT modify host firewall, routing, or forwarding policy unless a separate, explicit local configuration requests that behavior.

## 4. Terminology

- **Network path:** The underlying IP, private, overlay, or other connectivity used to reach an endpoint.
- **Secure channel:** A communication session providing authenticated peer identity and cryptographic protection.
- **Transport profile:** A documented combination of channel protocol, authentication binding, configuration, and operational requirements.
- **Initiator:** The endpoint initiating a connection.
- **Responder:** The endpoint accepting a connection.
- **Channel identity:** The verified cryptographic identity associated with a secure channel.
- **Session:** A bounded instance of an established secure channel.

MUST, MUST NOT, SHOULD, SHOULD NOT, and MAY are normative requirements.

## 5. Separation of layers

1. OFN MUST distinguish network reachability, channel authentication, peering authorization, and application authorization.
2. A successful TCP, UDP, QUIC, tunnel, or other transport connection MUST NOT be considered proof of OFN peer identity.
3. A successful secure-channel handshake MUST NOT be considered approval to peer.
4. A secure channel to a peered domain MUST NOT automatically authorize every node, service, route, or user associated with that domain.
5. Implementations MUST expose the authenticated channel identity and the applicable local authorization decision as separate state.
6. Loss of an underlying path MUST NOT silently alter peer identity or authorization state.

OFN MUST be deployable over existing IP connectivity and private or community-operated networks. A deployment MAY use a tunnel or overlay to provide reachability, but the tunnel itself MUST NOT replace OFN identity and authorization checks.

## 6. Secure-channel properties

Every transport profile used for inter-domain control-plane communication MUST provide:

- peer authentication bound to an identity accepted under RFC-0001;
- confidentiality against passive observation on the network path;
- integrity and authenticity of channel records;
- replay protection within the channel;
- cryptographically secure session-key establishment;
- forward secrecy where supported by the selected standardized protocol;
- explicit negotiation of supported protocol versions and cryptographic parameters;
- protection against downgrade to an unauthenticated or weaker profile;
- bounded handshake and session resource consumption.

Implementations MUST use established, reviewed cryptographic protocols and libraries. OFN MUST NOT define a custom cipher, key exchange, signature scheme, or cryptographic handshake.

A profile MUST document its security properties, limitations, supported versions, algorithm policy, and interoperability requirements.

## 7. Peer authentication and identity binding

1. The channel identity MUST be bound to the Domain ID and authorized key relationship validated under RFC-0001.
2. Implementations MUST verify that the authenticated identity matches the expected peer identity from the locally accepted peering record.
3. A valid certificate or transport-layer public key MUST NOT be accepted as an OFN identity unless an explicit, verifiable binding to the trusted Domain ID exists.
4. Endpoint address, DNS name, IP prefix, ASN, or discovery-source provenance MUST NOT independently establish domain identity.
5. Mutual authentication SHOULD be used for inter-domain control-plane sessions.
6. Anonymous or unauthenticated sessions MUST NOT be used for privileged inter-domain control-plane operations.
7. Implementations MUST define how key rotation and revocation affect new and existing sessions.
8. Implementations MUST NOT continue to treat a revoked or no-longer-authorized key as valid merely because an existing connection remains open.

The precise certificate or public-key binding mechanism is deferred to a transport profile.

## 8. Transport independence and profiles

1. The OFN control-plane protocol SHOULD be independent of any single underlying transport.
2. Implementations MAY support multiple transport profiles where this improves reachability or deployment compatibility.
3. Each profile MUST define endpoint configuration, authentication binding, version negotiation, resource limits, failure behavior, and security considerations.
4. A profile MUST NOT weaken RFC-0001 identity validation or RFC-0002 peering authorization.
5. Implementations MUST make the selected profile and its security state observable to the operator.
6. Implementations SHOULD permit an operator to disable individual profiles.
7. Automatic fallback MUST NOT downgrade to a profile that lacks the required authentication or confidentiality properties.

Candidate technologies such as TLS 1.3, QUIC, and WireGuard may be evaluated in later profile proposals. Their mention here is not a selection or endorsement. They solve different problems and MUST be compared against the same stated requirements rather than treated as interchangeable.

## 9. Session lifecycle and availability

1. Secure sessions MUST have defined establishment, authentication, rekeying, idle timeout, and termination behavior.
2. Implementations MUST bound concurrent handshakes, concurrent sessions, queued data, and per-peer resource consumption.
3. Implementations SHOULD support reconnection after transient path failure without changing the peer's identity or peering permissions.
4. Session resumption, if supported, MUST preserve peer authentication and MUST NOT bypass current revocation or authorization checks.
5. Implementations MUST define behavior when clock synchronization is unavailable or outside accepted bounds.
6. A network partition MUST NOT silently extend expired metadata, key authorization, or peering agreements.
7. Local services MUST remain operational according to local policy when remote secure channels are unavailable.
8. Implementations SHOULD use backoff and jitter for reconnect attempts to avoid synchronized retry storms.

A channel outage MUST be distinguishable from identity revocation, peering suspension, authorization denial, and remote application failure.

## 10. Endpoint and network security

1. Endpoint selection MUST be constrained by local policy as specified by RFC-0002.
2. Implementations MUST validate resolved addresses and redirect targets before connecting.
3. A peer MUST NOT be able to instruct an implementation to connect to arbitrary local management interfaces or protected networks.
4. Transport listeners MUST bind only to explicitly configured interfaces and addresses.
5. Implementations MUST NOT enable IP forwarding, NAT, route installation, or broad firewall openings as an implicit side effect of enabling a secure channel.
6. Operators MUST be able to restrict permitted source networks, destination networks, ports, and transport profiles.
7. Implementations SHOULD support safe operation behind NAT and on networks with changing endpoint addresses, without treating address changes as identity changes.

The transport layer provides connectivity and channel protection; it does not define which network prefixes may be advertised or forwarded.

## 11. Privacy and metadata

Secure-channel encryption does not conceal all communication metadata.

Implementations SHOULD minimize:

- unnecessary peer-identifying information in unauthenticated handshake messages;
- persistent logs of connection timing and endpoint changes;
- verbose diagnostic payloads containing domain or service metadata;
- cross-domain correlation identifiers not required for protocol operation.

Operators MUST be informed which connection metadata is logged and for how long. Implementations MUST NOT claim that encrypted channels provide traffic anonymity or conceal endpoints, timing, volume, or network relationships from all observers.

## 12. Observability and operations

Implementations SHOULD expose, without leaking secrets:

- transport profile and protocol version;
- authenticated peer Domain ID;
- session state and duration;
- handshake and authentication failure category;
- reconnect and timeout counters;
- negotiated security capabilities;
- policy-denial reason;
- resource-limit events.

Private keys, session keys, bearer secrets, and sensitive handshake material MUST NOT be written to ordinary logs. Diagnostic output MUST be designed to avoid exposing secret material even at debug verbosity.

## 13. Failure behavior

1. Authentication or integrity failure MUST terminate the affected session.
2. Failure to negotiate an approved secure profile MUST NOT trigger unauthenticated fallback.
3. A peer identity mismatch MUST be treated as an authentication failure, not a transient endpoint change.
4. A revoked key or suspended peering agreement MUST prevent new privileged sessions.
5. Transport failure MUST NOT grant broader permissions or alter local routing policy.
6. Implementations MUST report actionable failure categories while avoiding disclosure of secret material.
7. A failed remote connection MUST NOT prevent local administration or local services from operating.

## 14. Conformance and acceptance criteria

An implementation claiming conformance to this RFC MUST demonstrate:

- secure communication over at least one documented transport profile;
- successful authentication of a peer whose Domain ID is explicitly trusted;
- rejection of a peer with an unknown or mismatched identity;
- rejection of invalid signatures, modified channel records, and replay attempts;
- rejection of unsupported or downgraded protocol negotiation;
- termination or reauthentication behavior when a signing key is revoked;
- no automatic peering approval after a successful handshake;
- no automatic route installation, forwarding, or firewall modification;
- bounded handling of excessive handshakes, sessions, and payloads;
- continued local operation during remote path failure;
- observability of session state and failure categories without logging secrets.

Tests MUST include malformed handshakes, invalid identity bindings, expired authorization, resource exhaustion, path interruption, and attempted fallback to an insecure profile.

## 15. Open questions

The following decisions require separate profile proposals or bounded interoperability experiments:

- control-plane transport profile selection;
- exact binding of Domain ID and authorized signing keys to transport authentication;
- certificate versus raw-public-key profile, if applicable;
- session rekey and revocation propagation behavior;
- endpoint roaming and multi-path behavior;
- transport-specific MTU, fragmentation, and congestion considerations;
- recommended timeout, retry, and resource-limit defaults;
- whether data-plane traffic uses the same channel or a separately specified mechanism.

These questions MUST be resolved through explicit trade-off analysis and interoperability tests. No transport is selected by this requirements document.

## 16. Relationship to other specifications

- RFC-0001 defines domain identity, signing authority, and signed metadata.
- RFC-0002 defines discovery and peering authorization.
- Future control-plane message specifications will define message semantics carried over a secure channel.
- Future routing and data-plane specifications will define route exchange, forwarding, and traffic handling. They MUST NOT infer those permissions from channel establishment alone.
