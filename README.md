# Open Federation Network (OFN)

**Open Federation Network** is an open-source project for interconnecting independently operated local networks and sharing selected resources across them.

OFN is intended to support autonomous network domains. Each domain controls its own infrastructure, identities, resources, admission policies, and operational decisions. Domains can establish selective connectivity without delegating administrative control to a global authority.

> **Project status:** Experimental control-plane prototype. The next milestone is a working two-domain IPv4 intranet data plane. The current `ofnd` runtime exchanges authenticated control messages and signed metadata; it does not yet route user traffic or provide LAN-to-LAN connectivity. The project is not production-ready and has not undergone an independent security review.

## Goals

- Connect independently operated local networks over available IP-capable transports, including private links and existing networks.
- Allow users to access explicitly shared services across domains.
- Preserve local services and local operation during external connectivity loss.
- Keep network reachability, identity, trust, and service authorization as separate decisions.
- Use pseudonymous, cryptographically verifiable identities without requiring a global account provider.
- Keep each domain autonomous and locally administered.
- Develop open specifications that permit independent implementations.

## Non-goals

- Replacing the public Internet in one deployment or attempting a flag-day migration.
- Creating a new general-purpose IP stack or inventing cryptographic primitives.
- Treating peering or a network route as blanket authorization.
- Guaranteeing anonymity, censorship resistance, or immunity from legal process.
- Requiring a blockchain, token, global directory, or central control plane.
- Replicating all user data across all participating domains.

## Architectural model

1. **Physical transport:** Ethernet, fiber, Wi-Fi, radio, satellite, or existing IP networks.
2. **Data plane:** standard IP connectivity between explicitly connected domains. The first MVP uses WireGuard and operator-configured static routes.
3. **Control plane:** domain identity, authenticated peering, and signed metadata. The experimental `ofnd` runtime currently implements part of this layer.
4. **Policy and services:** local firewall policy plus service-level authentication and authorization.
5. **Applications:** messaging, repositories, libraries, collaboration, and other services selected by participating domains.

The control plane and data plane are separate. A successful `ofnd` session does not create a tunnel, install routes, or authorize service access.

## First working MVP

Two independently administered IPv4 LANs are connected through a WireGuard tunnel over an available IP-capable link. Static routes provide reachability. Firewall policy allows one explicitly selected TCP service and denies unrelated traffic. Each domain's local services continue to work if the inter-domain link fails.

See [the data-plane MVP profile](docs/roadmap/MVP-DATA-PLANE.md) and [the roadmap](docs/roadmap/ROADMAP.md).

## Documentation

- [Vision](docs/vision/VISION.md)
- [Principles](docs/vision/PRINCIPLES.md)
- [Architecture](docs/architecture/ARCHITECTURE.md)
- [Threat model](docs/security/THREAT-MODEL.md)
- [Governance](docs/governance/GOVERNANCE.md)
- [Roadmap](docs/roadmap/ROADMAP.md)
- [Data-plane MVP profile](docs/roadmap/MVP-DATA-PLANE.md)
- [Network-namespace lab runbook](docs/operations/NETWORK-NAMESPACE-LAB.md)
- [Physical infrastructure and equipment requirements](docs/operations/PHYSICAL-INFRASTRUCTURE.md)
- [ofnd operations](docs/operations/OFND.md)
- [ofnctl provisioning CLI](docs/operations/OFNCTL.md)
- [current control-plane lab](docs/operations/TWO-DOMAIN-LAB.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)

## Development

The initial Go control-plane prototype is under active development. Build it with:

```sh
go build ./cmd/ofnd
go build ./cmd/ofnctl
```

The current [two-domain lab](docs/operations/TWO-DOMAIN-LAB.md) validates control-channel establishment and metadata exchange only. It is not yet the working intranet data-plane deployment described by the MVP profile.

## License

OFN is licensed under the MIT License. See [LICENSE](LICENSE).
