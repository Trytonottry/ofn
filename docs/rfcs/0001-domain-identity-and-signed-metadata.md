# RFC-0001: Domain Identity and Signed Metadata

**Status:** Draft  
**Authors:** OFN contributors  
**Created:** 2026-12-18  
**Target:** Phase 1 — Requirements and protocol boundaries

## 1. Abstract

This document defines the requirements for identifying an independently operated OFN domain and authenticating metadata published on its behalf.

It deliberately specifies security properties and protocol behavior, not a wire format or a cryptographic suite. Those choices require separate evaluation and interoperability tests.

## 2. Scope

This RFC covers:

- the meaning and lifecycle of an OFN domain identifier;
- the relationship between a domain and its signing keys;
- authentication, freshness, expiry, replacement, and withdrawal of domain metadata;
- trust bootstrap and local acceptance policy;
- minimum negative tests for implementations.

This RFC does not define:

- user, device, or service identity;
- domain discovery or transport;
- route exchange or service authorization;
- a global naming service, reputation system, or certificate authority;
- a specific serialization format, signature algorithm, or key-storage implementation.

Discovery is expected to be specified separately. Discovery may transport metadata, but it MUST NOT establish trust by itself.

## 3. Terminology

- **Domain:** An independently administered OFN network and policy boundary.
- **Domain identifier (Domain ID):** A stable pseudonymous identifier for one domain.
- **Domain root key:** A domain-controlled key authorized to establish or change the domain's signing authority.
- **Operational signing key:** A key authorized to sign metadata within a defined scope and validity period.
- **Metadata object:** A versioned statement published by or for a domain.
- **Trust anchor:** Key material or an authenticated binding that a receiving operator has explicitly accepted as the starting point for verifying a domain.
- **Relying domain:** The domain evaluating a remote domain's identity or metadata.

The terms MUST, MUST NOT, SHOULD, SHOULD NOT, and MAY are to be interpreted as normative requirements.

## 4. Domain identity requirements

### 4.1 Domain ID

1. Every domain MUST have one stable Domain ID.
2. A Domain ID MUST NOT encode a civil identity, legal name, physical location, network address, or hosting provider.
3. A Domain ID MUST be globally collision-resistant within the OFN ecosystem.
4. A Domain ID MUST be independent of any single operational signing key so that routine key rotation does not change the domain's identity.
5. A Domain ID MUST be immutable once accepted by an implementation. Replacing a lost or compromised identity MUST be treated as an explicit recovery or migration event, not an ordinary key rotation.
6. Implementations MUST NOT assume that possession of a Domain ID proves control of the corresponding domain.

The concrete identifier representation and generation procedure remain open pending cryptographic and encoding review.

### 4.2 Key authority

1. A domain MUST control the authority that establishes its initial signing-key relationship.
2. A relying domain MUST be able to identify which key is authorized to sign a given metadata object and for what scope.
3. Operational signing keys SHOULD be separable from the highest-authority domain key.
4. Delegations MUST be explicit, scoped, and time-bounded where supported.
5. A key MUST NOT gain authority merely because it appears in a discovered metadata object.
6. Implementations MUST support planned key rotation without changing the Domain ID.
7. Revocation and compromise handling MUST be specified before production use. A relying domain MUST have a defined response when it cannot determine whether a key remains authorized.

The root-key custody model, delegation format, recovery procedure, and cryptographic algorithms are intentionally not selected by this RFC.

## 5. Trust bootstrap

1. A relying domain MUST obtain its initial trust anchor through an explicit authenticated process, such as operator configuration or an authenticated out-of-band exchange.
2. Unauthenticated discovery MUST NOT be sufficient to establish a new trust relationship.
3. A valid signature MUST be interpreted only as proof that the corresponding authorized key signed the object.
4. Signature validity MUST NOT imply that the metadata is truthful, safe, current, or authorized by local policy.
5. Trust decisions MUST remain local to the relying domain and MUST be scoped to the purpose for which the peer was accepted.
6. A domain MUST be able to reject, suspend, or terminate a peer relationship without depending on a global authority.

The exact operator workflow and machine-readable trust-store format are deferred.

## 6. Signed metadata requirements

A conforming metadata object MUST provide, either directly or through an authenticated envelope:

- protocol or schema identifier and version;
- Domain ID of the publishing domain;
- identifier of the signing key;
- object type;
- monotonically ordered revision or an equivalent anti-rollback mechanism;
- issuance time;
- expiry time;
- the signed payload.

The final encoding and signature input MUST be unambiguous and deterministic. Implementations MUST NOT sign or verify an ad hoc serialization whose byte representation can vary between implementations.

A receiver MUST:

1. validate the schema and supported version before applying the object;
2. verify that the signing key is authorized for the object type;
3. verify the signature over the complete, unambiguous signed representation;
4. reject expired objects;
5. reject objects issued outside the receiver's configured clock-skew tolerance;
6. reject stale or superseded revisions according to the specified anti-rollback rules;
7. apply local policy before making the object active;
8. retain enough local state to prevent replay of previously accepted stale objects.

A valid object MUST NOT automatically modify routing, firewall, service-access, or transit policy.

## 7. Freshness, withdrawal, and failure behavior

1. Every published metadata object MUST have a bounded validity period.
2. A publisher MUST be able to supersede an object with a newer revision.
3. The protocol MUST define how a publisher withdraws an object and how receivers process that withdrawal.
4. A receiver MUST stop treating an object as current after its expiry, even if no replacement or withdrawal is received.
5. A receiver MUST fail closed when signature verification, authorization, schema validation, or freshness validation fails.
6. Loss of connectivity to a peer MUST NOT silently extend metadata validity.
7. Implementations SHOULD expose the reason an object was rejected or expired without unnecessarily logging sensitive peer or user activity.

The protocol must distinguish an unavailable peer from a revoked identity. They are different states and MUST NOT be conflated.

## 8. Privacy requirements

1. Domain identifiers SHOULD be opaque and contain no directly identifying information.
2. Implementations MUST NOT require public disclosure of an operator's civil identity.
3. Implementations SHOULD minimize metadata fields that enable unnecessary correlation.
4. The protocol MUST NOT claim that pseudonymous domain identifiers provide network anonymity.
5. Operators MUST be able to decide which metadata is published and to whom, subject to the requirements of any specific protocol extension.

## 9. Security considerations

This model does not prevent an authorized but malicious domain from publishing misleading metadata. It does not prevent traffic analysis, endpoint compromise, denial of service, coercion of infrastructure operators, or compromise of a domain's key custody.

Signatures provide integrity and key-origin authentication; they do not establish the correctness of claims. Receivers remain responsible for local policy, route filtering, service authorization, and operational risk.

A compromised root key may undermine the domain's identity continuity. A compromised operational key may permit forged objects within its delegated scope. Key hierarchy, revocation propagation, recovery, and rollback resistance therefore require implementation-level tests and independent review.

## 10. Conformance and acceptance criteria

An implementation claiming conformance to this RFC MUST demonstrate:

- two independently configured domains with distinct stable Domain IDs;
- successful verification of metadata signed by an explicitly trusted key;
- rejection of an unknown signing key;
- rejection of a modified payload or invalid signature;
- rejection of an expired object;
- rejection of a stale or replayed revision;
- rejection of an object signed by a key lacking the required scope;
- successful planned key rotation without changing the Domain ID;
- explicit handling of withdrawal and key revocation;
- continued local operation when the peer is unreachable;
- no automatic route or service authorization as a side effect of accepting domain metadata.

Tests MUST include malformed and oversized input. Parsers MUST enforce documented resource limits.

## 11. Open questions

The following decisions require a separate proposal or an implementation experiment:

- Domain ID representation and generation.
- Cryptographic algorithms and algorithm agility policy.
- Canonical serialization and signature envelope.
- Root-key custody, operational-key delegation, and recovery.
- Revocation distribution and behavior during partitions.
- Clock-skew tolerance and anti-rollback state.
- Trust-store configuration and operator UX.
- Whether metadata objects are signed individually or grouped in signed manifests.

These decisions MUST be resolved before the document can advance beyond Draft.

## 12. Relationship to other specifications

- The architecture baseline defines the overall domain and federation model.
- A future discovery RFC will define how peers locate and exchange metadata. It MUST preserve the trust-bootstrap requirements in this document.
- Future route and service announcement RFCs will define object-specific authorization scopes and policy behavior.
