# OFN Threat Model

**Status:** Initial qualitative model. This is not a formal security proof or a complete risk assessment.

## 1. Security objectives

OFN should provide mechanisms to support:

- integrity and origin authentication of domain and service announcements;
- explicit authorization for routes, services, and administrative actions;
- confidentiality in transit where supported by the selected transport and application protocols;
- key rotation, revocation, and recovery procedures;
- isolation between independently administered domains;
- availability through local operation and optional path diversity;
- minimization of unnecessary identity and operational data.

OFN does not promise anonymity, immunity from traffic analysis, or protection against every state or infrastructure-level adversary.

## 2. Assets

- Private identity and device keys.
- Domain signing keys and configuration.
- Route and service policy.
- User content and service data.
- Service credentials and access-control state.
- Software artifacts, build pipelines, and update metadata.
- Operational metadata and logs.
- Community governance processes and specification integrity.

## 3. Adversaries and failure sources

- External passive observers of network traffic.
- Active attackers controlling or operating a peer domain.
- Compromised end-user devices or service nodes.
- Malicious insiders and administrators.
- Attackers attempting denial of service or resource exhaustion.
- Attackers attempting identity impersonation or Sybil behavior.
- Compromised software dependencies, build systems, or update channels.
- Accidental misconfiguration, hardware failure, and provider outage.
- Legal or organizational demands affecting an operator or infrastructure provider.

## 4. Threats and mitigations

### Identity spoofing and key compromise

**Threat:** An attacker impersonates a user, device, service, or domain after stealing a key or exploiting weak enrollment.

**Mitigations to specify:** secure key storage where available, short-lived delegated credentials where appropriate, rotation, revocation distribution, device removal, recovery procedures, and clear key ownership.

### Forged or malicious announcements

**Threat:** A peer publishes false routes, service endpoints, or domain metadata.

**Mitigations to specify:** signatures, freshness and expiry, schema validation, origin authorization, import policies, route filtering, withdrawal handling, and independent reachability checks.

A valid signature proves control of a signing key, not the truth or safety of the signed content.

### Unauthorized access and transit

**Threat:** A reachable service or route is used outside the operator's intended policy.

**Mitigations to specify:** separate routing from authorization, default-deny service access, explicit transit agreements, least privilege, rate limits, and auditable policy changes.

### Metadata correlation

**Threat:** Observers correlate pseudonyms, addresses, timing, traffic volume, and federation relationships to infer activity or identity.

**Mitigations to consider:** minimize retained metadata, avoid global user directories, use scoped identifiers where practical, document traffic-analysis limits, and make telemetry opt-in or locally governed.

Encryption does not hide all traffic metadata and does not guarantee anonymity.

### Denial of service and resource exhaustion

**Threat:** A peer or external attacker exhausts bandwidth, CPU, memory, connection tables, storage, or application capacity.

**Mitigations to specify:** quotas, admission controls, bounded parsing, rate limits, backpressure, isolation, and operator-controlled peering limits.

### Sybil and reputation manipulation

**Threat:** An actor creates many pseudonymous identities to manipulate community decisions or trust signals.

**Mitigations to evaluate:** rate-limited participation, scoped membership credentials, transparent governance eligibility rules, and abuse review. Avoid treating a global reputation score as a security primitive.

### Supply-chain compromise

**Threat:** A malicious dependency, maintainer account, build runner, or release artifact compromises nodes.

**Mitigations to specify:** reproducible or verifiable builds where practical, protected release processes, dependency review, signed artifacts, least-privilege CI, and documented update rollback.

### Governance capture

**Threat:** A small group, compromised account, or coordinated majority changes shared specifications or project infrastructure for improper purposes.

**Mitigations to specify:** transparent proposals, documented decision rules, conflict-of-interest disclosure, versioned decisions, independent review, and the ability for communities to decline upgrades or fork specifications.

## 5. Trust assumptions

- Operators protect their own administrative credentials and infrastructure.
- Cryptographic implementations and selected primitives are not broken.
- Peering participants may be malicious or mistaken.
- Local policy is authoritative only within the domain that publishes it.
- No global authority is assumed to be universally trusted.
- Physical transport providers may observe metadata and control availability.

## 6. Residual risks

- Endpoint compromise can expose plaintext and keys.
- Traffic analysis may correlate pseudonymous activity.
- Physical infrastructure can be disconnected, seized, damaged, or regulated.
- Independent domains may collude or misrepresent their operations.
- Distributed governance can be slow, contentious, or captured.
- Redundancy does not protect against shared upstream dependencies.

## 7. Required work before production

A production claim requires a reviewed threat model, security architecture, key lifecycle specification, protocol fuzzing and interoperability tests, secure update design, incident response process, and independent security assessment.
