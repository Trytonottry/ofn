# Open Federation Network (OFN)

**Open Federation Network** is a proposed open-source architecture for interconnecting independently operated networks through interoperable protocols.

OFN is intended to support a federation of autonomous network domains. Each domain controls its own infrastructure, identities, resources, admission policies, and operational decisions. Domains may establish selective connectivity without delegating administrative control to a global authority.

> **Project status:** Experimental two-domain prototype. The repository includes an initial `ofnd` runtime and signed metadata outbox publication; it is not production-ready and has not undergone an independent security review.

## Goals

- Enable independently operated network domains to discover and interconnect.
- Support hybrid transports, including privately operated links and existing IP networks.
- Use pseudonymous, cryptographically verifiable identities without requiring a global account provider.
- Keep trust, reachability, and authorization as separate decisions.
- Preserve useful local operation during loss of external connectivity.
- Develop specifications and implementations through open community processes.
- Permit independent implementations and gradual deployment.

## Non-goals

- Replacing the public Internet in one deployment or attempting a flag-day migration.
- Creating a new general-purpose IP stack or inventing cryptographic primitives.
- Guaranteeing anonymity, censorship resistance, or immunity from legal process.
- Requiring every participant to trust every other participant.
- Requiring a blockchain, token, global directory, or central control plane.
- Replicating all user data across all participating domains.

## Architectural model

OFN separates the system into:

1. **Transport:** physical and logical connectivity, using available technologies.
2. **Network:** addressing, reachability, and routing within and between domains.
3. **Identity and trust:** keys, pseudonyms, credentials, and scoped trust decisions.
4. **Federation:** domain discovery, peering agreements, route and service announcements.
5. **Resources:** publication and controlled access to services and content.
6. **Applications:** messaging, repositories, libraries, collaboration, and other services.

Governance, security, observability, and configuration are cross-cutting concerns.

## Design principles

- Autonomy by default.
- Explicit, scoped trust.
- No mandatory global coordinator.
- Local-first operation.
- Least privilege and data minimization.
- Open specifications and interoperability.
- Incremental deployment and operational simplicity.

## Documentation

- [Vision](docs/vision/VISION.md)
- [Principles](docs/vision/PRINCIPLES.md)
- [Architecture](docs/architecture/ARCHITECTURE.md)
- [Threat model](docs/security/THREAT-MODEL.md)
- [Governance](docs/governance/GOVERNANCE.md)
- [Roadmap](docs/roadmap/ROADMAP.md)
- [ofnd operations](docs/operations/OFND.md)
- [ofnctl provisioning CLI](docs/operations/OFNCTL.md)
- [two-domain deployment lab](docs/operations/TWO-DOMAIN-LAB.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)

## Development

The initial Go prototype is under active development. See [the implementation profile](docs/decisions/0001-initial-two-domain-prototype-profile.md), [the roadmap](docs/roadmap/ROADMAP.md), and the [two-domain deployment runbook](docs/operations/TWO-DOMAIN-LAB.md). Build the daemon and provisioning CLI with `go build ./cmd/ofnd` and `go build ./cmd/ofnctl`. See [the metadata publication guide](docs/operations/OFNCTL.md#sign-and-queue-metadata) for signing and publishing metadata between peers.

## License

OFN is licensed under the MIT License. See [LICENSE](LICENSE).
