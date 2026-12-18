# RFC-0004: Minimal Control Plane Protocol

**Status:** Draft  
**Authors:** OFN contributors  
**Created:** 2026-12-18  
**Target:** Phase 1 — Requirements and protocol boundaries

## 1. Abstract

This document defines the minimum control-plane behavior required for two independently operated OFN domains to establish and maintain an authenticated control session.

It specifies message semantics, session states, ordering, and failure behavior. It does not define a wire encoding, transport profile, cryptographic algorithm, routing protocol, or application data plane.

The purpose is to provide a bounded interoperability target for the first two-domain prototype—not a general-purpose distributed control system.

## 2. Scope

This RFC covers:

- control-session establishment over a secure channel conforming to RFC-0003;
- protocol-version and capability negotiation;
- liveness detection;
- exchange and withdrawal of signed domain metadata;
- structured protocol errors and orderly session closure;
- session state and conformance tests.

This RFC does not define:

- domain identity, key authority, or metadata signature rules (RFC-0001);
- discovery sources or peering approval (RFC-0002);
- secure-channel establishment (RFC-0003);
- user/device authentication or service authorization;
- route exchange, forwarding, transit, or application payload transport;
- a mandatory global coordinator, consensus protocol, or replicated database.

## 3. Normative relationships

An implementation MUST preserve the security boundaries in RFC-0001, RFC-0002, and RFC-0003.

In particular:

1. A control session MUST run only over an authenticated secure channel.
2. The authenticated channel identity MUST match the peer identity in the locally accepted peering record.
3. Establishing a control session MUST NOT create or expand a peering agreement.
4. Capability negotiation MUST NOT grant permissions.
5. Receiving metadata MUST NOT bypass signature, scope, freshness, anti-rollback, or local-policy validation.
6. Control-plane messages MUST NOT implicitly install routes, enable forwarding, alter firewall policy, or authorize application access.

If a control-plane message conflicts with local policy, local policy takes precedence.

## 4. Terminology

- **Control session:** A bounded protocol session between two authenticated OFN domain endpoints.
- **Session initiator:** The endpoint that starts the control session.
- **Session responder:** The endpoint that accepts it.
- **Capability:** A protocol feature or message type an implementation supports.
- **Announcement:** A reference or payload carrying a domain-signed metadata object.
- **Session epoch:** A locally unique identifier for one established session, used to scope sequence numbers and replay handling.

MUST, MUST NOT, SHOULD, SHOULD NOT, and MAY are normative requirements.

## 5. Session state machine

An implementation MUST expose the following logical states. Internal names MAY differ.

1. **Disconnected:** No control session exists.
2. **Connecting:** A secure channel is being established.
3. **Authenticating:** The channel is established and its identity and local peering authorization are being checked.
4. **Negotiating:** The peers are exchanging protocol versions and capabilities.
5. **Established:** The control session is active and only locally permitted control-plane operations may be processed.
6. **Closing:** The session is being shut down.
7. **Failed:** The session terminated because of a protocol, authentication, integrity, or resource error.

A successful transition to Established MUST require all of the following:

- RFC-0003 secure-channel authentication succeeded;
- the authenticated Domain ID matches the expected peer;
- the local peering record is active and permits control-plane communication;
- a mutually supported protocol version has been selected;
- required capability negotiation completed.

A remote request MUST NOT move a locally suspended, rejected, expired, or unpeered domain into Established.

A failed session MAY return to Connecting after bounded backoff. Failure MUST NOT alter the peer's identity, trust anchor, peering scopes, or local service availability.

## 6. Message classes and semantics

The initial control plane MUST support the following logical message classes. Their final names and encoding are implementation-profile decisions.

### 6.1 Session greeting

The greeting communicates:

- protocol family and supported version range;
- sender Domain ID;
- session epoch or equivalent session-scoped identifier;
- supported capability identifiers;
- bounded implementation information needed for interoperability.

The receiver MUST compare the sender Domain ID with the authenticated channel identity. A mismatch MUST terminate the session.

A greeting is not a trust bootstrap mechanism and MUST NOT introduce a new trust anchor.

### 6.2 Capability exchange

Each side advertises the capabilities it supports for the current session. The negotiated set is the intersection of both advertised sets, further restricted by local policy.

Unknown optional capabilities MUST be ignored safely. An unknown mandatory capability or incompatible protocol version MUST cause a clear negotiation failure.

Capability negotiation MUST NOT imply authorization to use a capability. A capability is usable only when the relevant peering scope and local policy permit it.

### 6.3 Metadata announcement

A peer MAY send a domain-signed metadata object or a bounded reference to one, provided the negotiated capability and peering policy allow metadata exchange.

The receiver MUST process the object under RFC-0001, including signature, signer scope, revision, freshness, expiry, and local-policy checks.

A metadata announcement MUST be idempotent. Repeated delivery of the same accepted revision MUST NOT cause repeated side effects.

An announcement MUST NOT modify routes, firewall rules, forwarding, service authorization, or peering scopes.

### 6.4 Metadata withdrawal

A peer MAY withdraw an object it previously published. A withdrawal MUST identify the object and revision being withdrawn and MUST be authenticated as required by RFC-0001.

A withdrawal MUST NOT be interpreted as revocation of the domain identity, signing key, or peering agreement unless a separately defined authenticated mechanism explicitly conveys that meaning.

Receivers MUST retain enough state to prevent a delayed older announcement from silently restoring a withdrawn object.

### 6.5 Heartbeat and liveness

Peers SHOULD exchange heartbeat messages or use an equivalent transport-level liveness mechanism.

Liveness MUST be scoped to the current session epoch. A heartbeat MUST NOT extend metadata expiry, key validity, peering-agreement expiry, or authorization validity.

A missed heartbeat MAY mark the session unavailable after a locally configured threshold. It MUST NOT by itself mark the peer malicious, revoke its identity, or delete its trust record.

### 6.6 Error

An error message communicates a bounded machine-readable category and, where safe, a diagnostic detail.

At minimum, implementations MUST distinguish:

- unsupported protocol version;
- required capability unavailable;
- identity mismatch;
- peering or scope denied;
- invalid or unauthorized metadata;
- stale, expired, or replayed message;
- malformed message;
- resource limit exceeded;
- internal processing failure.

Error details MUST NOT disclose private keys, session secrets, sensitive local topology, or unrelated peer data. Implementations MUST avoid reflecting arbitrary untrusted payloads into logs.

### 6.7 Session close

Either peer MAY initiate orderly session closure. A close message SHOULD include a bounded reason category.

After closure, messages from the prior session epoch MUST NOT be accepted as current-session messages. Closing a control session MUST NOT delete the peering record or alter unrelated local services.

## 7. Ordering, replay, and resource limits

1. Control messages MUST be integrity-protected by the secure channel.
2. Implementations MUST reject messages that are malformed, oversized, or outside documented resource limits.
3. Session-scoped sequence numbers or an equivalent mechanism MUST prevent duplicate or out-of-order processing from causing unsafe state changes.
4. A new session MUST use a new session epoch or equivalent replay boundary.
5. Receivers MUST NOT rely solely on transport ordering to prevent application-level replay across reconnects.
6. Metadata revision and freshness checks MUST remain governed by RFC-0001; session sequence numbers MUST NOT replace them.
7. Implementations MUST bound message size, queued messages, concurrent sessions, and per-peer processing work.
8. Unknown message types MUST be rejected or ignored according to whether the negotiated protocol marks them mandatory; they MUST NOT be interpreted speculatively.

## 8. Authorization boundaries

The initial control plane is limited to session management, capability negotiation, liveness, and permitted domain metadata exchange.

The following operations are explicitly out of scope and MUST remain disabled unless separately specified and locally authorized:

- route advertisement or route installation;
- packet forwarding or transit;
- arbitrary remote procedure execution;
- remote configuration changes;
- user or device provisioning;
- service access grants;
- filesystem or resource sharing.

A peer MUST NOT be able to request broader permissions through a control-plane message and have those permissions applied automatically.

## 9. Failure behavior and local autonomy

1. Loss of a control session MUST NOT disable local services.
2. A control-session failure MUST NOT silently extend expired metadata or authorization.
3. Reconnection SHOULD use bounded exponential backoff with jitter.
4. Authentication, authorization, protocol, resource, and transient network failures MUST remain distinguishable.
5. A peer MUST NOT be able to keep a session alive indefinitely by sending heartbeats while required identity or peering authorization has expired or been revoked.
6. Local operators MUST retain the ability to suspend or terminate a peer independently of remote availability.
7. Implementations MUST expose session state and failure category without logging secrets.

## 10. Minimal interoperability and MVP acceptance criteria

A two-domain prototype claiming conformance to this RFC MUST demonstrate:

- two independently configured domains establishing control sessions over an RFC-0003-compliant secure channel;
- rejection of a channel whose authenticated Domain ID does not match the expected peer;
- rejection of a domain that is not locally peered or lacks the control-plane scope;
- successful protocol-version and capability negotiation;
- safe handling of an unknown optional capability and rejection of an unsupported mandatory capability;
- exchange of valid signed metadata and rejection of invalid, expired, stale, or unauthorized metadata;
- idempotent handling of duplicate announcements;
- authenticated withdrawal and rejection of a delayed superseded announcement;
- liveness timeout and recovery after a temporary network interruption;
- rejection of replayed messages from a prior session epoch;
- bounded handling of malformed and oversized messages;
- continued local operation when the remote domain or control session is unavailable;
- proof that session establishment and capability negotiation do not install routes, enable forwarding, or grant service access.

The initial prototype SHOULD use only the message classes required by the above tests. Additional message types MUST be justified by a demonstrated interoperability need.

## 11. Open implementation decisions

The following are intentionally deferred to the prototype and its transport profile:

- concrete message names and wire encoding;
- protocol version negotiation representation;
- session-epoch and sequence-number representation;
- heartbeat interval and timeout defaults;
- maximum message sizes and per-peer resource defaults;
- whether metadata is sent inline or by authenticated reference;
- mapping of secure-channel identity to the control-session greeting.

These decisions MUST be documented with interoperability tests. They MUST NOT weaken the security boundaries in RFC-0001 through RFC-0003.

## 12. Relationship to other specifications

- RFC-0001 defines domain identity, key authority, and signed metadata validation.
- RFC-0002 defines discovery, peering lifecycle, and local peering scopes.
- RFC-0003 defines authenticated secure-channel requirements.
- This RFC defines the minimum control-plane behavior carried over that channel.
- Route exchange, data-plane forwarding, and application authorization remain outside the initial MVP.
