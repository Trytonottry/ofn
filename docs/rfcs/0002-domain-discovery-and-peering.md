# RFC-0002: Domain Discovery and Peering

**Status:** Draft  
**Authors:** OFN contributors  
**Created:** 2026-12-18  
**Target:** Phase 1 — Requirements and protocol boundaries

## 1. Abstract

This document defines how independently operated OFN domains can learn about one another, exchange domain metadata, and establish an explicitly authorized peering relationship.

Discovery is an information-acquisition process. It is not authentication, trust establishment, peering approval, route authorization, or permission to carry traffic.

This RFC specifies protocol requirements and state transitions. It does not select a discovery backend, transport, wire format, or routing protocol.

## 2. Scope

This RFC covers:

- discovery sources and discovery records;
- retrieval and validation of remote domain metadata;
- separation of discovery, identity verification, and peering authorization;
- peering lifecycle and local policy;
- privacy, abuse resistance, and failure behavior;
- conformance and negative tests.

This RFC does not define:

- the cryptographic identity and signed-metadata format (RFC-0001);
- user, device, or service identity;
- route exchange, route selection, or transit policy;
- a mandatory global registry, directory, coordinator, or naming authority;
- a specific transport, resolver, discovery protocol, or serialization format.

## 3. Normative relationship with RFC-0001

RFC-0001 defines Domain IDs, trust anchors, signing authority, and signed metadata requirements.

An implementation of this RFC MUST:

1. use RFC-0001 validation rules for domain metadata;
2. treat all discovery results as untrusted input until independently validated;
3. never accept a signing key or trust anchor solely because it was supplied by discovery;
4. preserve local trust and authorization decisions;
5. reject metadata that fails signature, scope, freshness, or schema validation.

If this RFC conflicts with RFC-0001 on identity or metadata authentication, RFC-0001 takes precedence.

## 4. Terminology

- **Discovery source:** A configured or optional mechanism that provides candidate domain records or contact hints.
- **Discovery record:** Untrusted information claiming that a domain or one of its endpoints can be contacted.
- **Candidate domain:** A domain learned through discovery but not yet accepted as a peer.
- **Endpoint:** A network locator and protocol hint used to attempt contact.
- **Peering:** A locally authorized relationship with a remote domain.
- **Peering agreement:** The local policy record describing the permitted interaction with a peer.
- **Relying domain:** The local domain performing discovery, validation, or peering decisions.

MUST, MUST NOT, SHOULD, SHOULD NOT, and MAY are normative requirements.

## 5. Discovery model

### 5.1 No mandatory global discovery service

1. OFN MUST NOT require a globally operated directory or coordinator for basic domain discovery.
2. Implementations MUST support operator-configured bootstrap information sufficient to establish initial contacts.
3. Implementations MAY support additional discovery sources, including community-operated directories, peer referrals, local configuration, or other future mechanisms.
4. A domain MUST be able to disable any discovery source independently.
5. Loss or unavailability of a discovery source MUST NOT prevent already configured local services or existing local policy from operating.
6. No discovery source may acquire authority to approve peers or modify local policy merely by providing records.

A community directory may improve convenience and reachability, but it MUST remain optional and replaceable. Its availability or integrity MUST NOT be a prerequisite for validating a known peer.

### 5.2 Discovery records are hints

A discovery record MAY contain:

- a claimed Domain ID;
- one or more endpoint locators;
- supported protocol or transport hints;
- a reference to a metadata object or retrieval mechanism;
- record issuance and expiry information;
- provenance identifying the discovery source.

A discovery record MUST NOT be treated as proof of domain ownership, endpoint ownership, identity, trustworthiness, or authorization.

A receiver MUST validate retrieved domain metadata according to RFC-0001 and MUST compare the validated Domain ID with the claimed Domain ID in the discovery record. A mismatch MUST cause the candidate record to be rejected or quarantined.

### 5.3 Discovery source independence

1. Implementations SHOULD permit multiple independent discovery sources.
2. Implementations SHOULD retain source provenance for diagnostic and policy purposes.
3. A relying domain SHOULD be able to compare conflicting records without automatically preferring the record with the greatest number of referrals.
4. Referral count, popularity, uptime claims, or directory ranking MUST NOT establish cryptographic trust.
5. Implementations MUST NOT assume that records from different sources are independent; sources may copy or relay the same untrusted data.

## 6. Metadata retrieval and endpoint handling

1. Metadata retrieval MUST use an authenticated integrity mechanism defined by RFC-0001 and the selected transport profile.
2. A receiver MUST impose limits on response size, parsing depth, processing time, redirects, and concurrent retrievals.
3. A receiver MUST NOT follow arbitrary redirects without reapplying endpoint and policy validation to the redirect target.
4. Implementations MUST defend metadata retrieval against server-side request forgery and unintended access to local control-plane, host, or management services.
5. Endpoint policy MUST be configurable for the deployment. Implementations MUST NOT globally prohibit private or link-local address ranges because valid OFN deployments may use private, community, or overlay networks.
6. An implementation MUST provide a way to restrict endpoint access to operator-approved networks, address ranges, ports, and transports.
7. DNS resolution results MUST be checked against endpoint policy at connection time; validation of a hostname string alone is insufficient.
8. A discovery record MUST NOT cause the implementation to install routes, alter firewall rules, enable forwarding, or expose a local service.
9. Implementations SHOULD avoid sending identifying local metadata during unauthenticated contact attempts.

Discovery and metadata retrieval MUST be rate-limited and bounded in resource consumption.

## 7. Peering lifecycle

Implementations MUST distinguish at least the following logical states. Internal state names MAY differ.

1. **Discovered:** A candidate record has been received from a discovery source.
2. **Identity-verified:** Metadata has passed RFC-0001 validation and the Domain ID matches the candidate.
3. **Pending-approval:** The candidate is awaiting an explicit local policy decision or required remote agreement.
4. **Peered:** The local domain has approved a defined peering agreement.
5. **Suspended:** The local domain has temporarily disabled interaction while retaining the peer record.
6. **Rejected:** The local domain has explicitly declined the candidate or peering request.
7. **Expired:** Required metadata or agreement validity has elapsed and has not been renewed.

State transitions MUST be explicit and auditable. Implementations MUST NOT transition from Discovered or Identity-verified directly to Peered solely because a remote party requested peering.

Identity verification and peering approval are separate decisions. A verified domain may remain unpeered indefinitely.

A local operator MUST be able to suspend, reject, or terminate a peering relationship without cooperation from a global service or the remote domain.

## 8. Peering agreement and authorization

A peering agreement MUST define the permitted scope of interaction. At minimum, the local policy model MUST be able to distinguish:

- metadata exchange;
- control-plane communication;
- service discovery;
- access to explicitly published services;
- route exchange;
- transit or forwarding.

These permissions MUST be independently controllable. Implementations MUST default to no route exchange and no transit unless explicitly enabled by local policy and the relevant protocol specification.

A remote domain's requested permissions MUST NOT override local policy. A peering agreement MUST be directional: accepting a peer does not imply that the peer has accepted the local domain or granted reciprocal permissions.

Implementations SHOULD record the policy version, approval time, approving authority, granted scopes, and agreement expiry. Logs MUST avoid collecting unnecessary user activity or sensitive metadata.

## 9. Freshness, conflict, and withdrawal

1. Discovery records MUST have bounded validity or be subject to a locally configured maximum age.
2. Expired discovery records MUST NOT be treated as current endpoint information.
3. A refreshed discovery record MUST NOT silently expand an existing peering agreement.
4. A changed endpoint MUST be revalidated against local endpoint policy.
5. A changed Domain ID MUST be treated as a different candidate, not an ordinary endpoint update.
6. Conflicting discovery records MUST NOT cause an implementation to replace an established trust anchor.
7. Withdrawal of a discovery record MUST NOT be interpreted as cryptographic revocation unless the withdrawal itself is authenticated and processed under RFC-0001 rules.
8. Loss of discovery connectivity MUST NOT silently renew expired metadata or peering agreements.

Implementations MUST distinguish at least: source unavailable, endpoint unreachable, metadata invalid, identity revoked, agreement expired, and peer locally suspended.

## 10. Privacy and abuse considerations

Discovery can expose relationships between domains, endpoint addresses, network topology, and participation patterns.

Implementations SHOULD:

- minimize published endpoint and operator information;
- allow operators to choose which discovery sources receive or redistribute their records;
- avoid global publication of private peering relationships by default;
- avoid unnecessary retention of referral and lookup history;
- support rate limits, bounded caches, and abuse controls;
- avoid treating public reachability as a requirement for domain legitimacy.

Pseudonymous identifiers do not provide traffic anonymity. Discovery mechanisms may be observable by their operators, network providers, and other intermediaries.

A malicious discovery source may inject false records, suppress valid records, or attempt to steer clients toward hostile endpoints. Cryptographic validation, endpoint restrictions, local approval, and bounded retrieval are mandatory defenses; they do not eliminate denial of service or traffic analysis.

## 11. Failure behavior

1. Discovery failure MUST NOT disable local domain services.
2. Failure to contact a peer MUST NOT be interpreted as approval, revocation, or proof of malicious behavior.
3. Invalid or expired metadata MUST NOT be used to create or expand a peering agreement.
4. A receiver MUST fail closed for new peering authorization when required identity or metadata validation cannot complete.
5. Existing locally authorized services MAY continue during a partition according to their separately configured validity and availability policy; partition behavior MUST NOT silently expand permissions.
6. Implementations MUST expose operationally useful failure reasons without logging unnecessary sensitive information.

## 12. Conformance and acceptance criteria

An implementation claiming conformance to this RFC MUST demonstrate:

- discovery using operator-configured bootstrap information without a global directory;
- handling of records from at least two independently configured discovery sources, or explicit operation with one source when only one is configured;
- rejection of a discovery record whose claimed Domain ID does not match validated metadata;
- rejection of unknown or untrusted signing keys under RFC-0001;
- no automatic peer approval following discovery or successful identity verification;
- explicit local approval before a peering agreement becomes active;
- independent control of metadata exchange, service access, route exchange, and transit permissions;
- rejection of expired records and metadata;
- bounded handling of malformed, oversized, redirected, and high-volume discovery responses;
- endpoint-policy enforcement after DNS resolution and redirect processing;
- continued local operation when all discovery sources or remote peers are unavailable;
- no route, firewall, forwarding, or service exposure changes as a side effect of discovery.

Tests MUST include malicious referrals, conflicting records, replayed records, endpoint changes, and attempted permission escalation.

## 13. Open questions

The following decisions require separate evaluation before this RFC advances beyond Draft:

- discovery record wire format and canonical encoding;
- metadata retrieval protocol and transport binding;
- endpoint authentication and proof-of-possession details;
- optional community directory API and anti-abuse model;
- peer referral format and cache semantics;
- peering request/acceptance exchange, if any;
- agreement persistence and expiry semantics;
- behavior for roaming or multi-homed domains;
- operational limits and recommended defaults.

These questions MUST be resolved through interoperability requirements and a bounded prototype, not by assuming a single global discovery architecture.

## 14. Relationship to other specifications

- RFC-0001 defines domain identity, trust anchors, and signed metadata validation.
- Future transport specifications will define secure endpoint communication.
- Future route-exchange specifications will define route authorization and filtering. They MUST NOT infer route permission from peering alone.
- Future service-publication specifications will define service-specific authorization. They MUST NOT infer service access from discovery alone.
