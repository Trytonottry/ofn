# Security Policy

## Project status

OFN is in the architecture-baseline phase. There is no production implementation and no security guarantee.

## Scope

Security review should consider, at minimum:

- Node compromise and malicious peers.
- Identity-key theft, revocation, and recovery.
- Forged, stale, or malicious route and service announcements.
- Unauthorized transit and resource access.
- Metadata exposure and traffic analysis.
- Denial of service and resource exhaustion.
- Sybil behavior and abuse of reputation systems.
- Supply-chain compromise of software, dependencies, and updates.
- Governance capture and malicious specification changes.

## Reporting

Do not publish details of an exploitable vulnerability in a public issue before maintainers have had a reasonable opportunity to assess it.

A dedicated security contact and coordinated disclosure procedure have not yet been established. These must be configured before OFN accepts production security reports.

## Security expectations

- Do not assume encryption provides anonymity.
- Do not treat a valid signature as proof that an announcement is truthful or safe.
- Do not treat network reachability as authorization.
- Minimize collection and retention of operational metadata.
- Prefer established cryptographic libraries and protocols.
- Require explicit review for changes to trust boundaries, key handling, routing, and update mechanisms.
