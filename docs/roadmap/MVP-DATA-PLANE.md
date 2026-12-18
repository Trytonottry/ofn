# OFN Data-Plane MVP: Two-Domain IPv4 Intranet

**Status:** Proposed implementation profile  
**Purpose:** Define the next user-visible milestone. This document does not claim the data plane is implemented.

## 1. Outcome

A client on one independently administered local network can reach one explicitly authorized TCP service on another domain through an encrypted L3 connection. Both domains retain control of their own LANs, gateways, services, and firewall policies. Local services remain available when the inter-domain connection fails.

The acceptance target is a working intranet, not a complete routing or service-federation system.

## 2. Initial topology

```text
Domain A                                                Domain B

Client A                                                 Service B
10.240.1.10                                              10.240.2.20:8443
    |                                                        |
LAN A: 10.240.1.0/24                                  LAN B: 10.240.2.0/24
    |                                                        |
Gateway A ===== WireGuard L3 tunnel over IP ======== Gateway B
    |                  10.255.0.0/30                         |
    +---------------- static route to LAN B ----------------+
                         static route to LAN A
```

The prefixes above are documentation examples only. Operators must select prefixes that do not overlap with their actual LANs, VPNs, or upstream routes.

## 3. Technology decisions

### Data plane

- Use WireGuard on Linux gateways.
- Use one tunnel and one active path for the first milestone.
- Use operator-configured static routes to the remote site prefix.
- Use ordinary Linux routing and firewall facilities.
- The underlay must provide IP reachability between WireGuard endpoints. It may be a private radio backhaul, a private WAN, or another IP network; public Internet access is not a requirement if a private path exists.

Do not implement a custom tunnel, IP stack, NAT traversal protocol, or dynamic routing protocol for this milestone.

### Control plane

The existing `ofnd` TLS control channel remains separate from the WireGuard data plane. It does not create or configure the tunnel, install routes, or change firewall rules.

The current OFN Domain ID, metadata-signing key, TLS certificate, and WireGuard key are distinct credentials. The first MVP uses explicit operator-managed configuration for each. Do not assume that a TLS SPKI pin authenticates a WireGuard public key unless a future protocol design defines and verifies that binding.

### Addressing

- IPv4 only for the first acceptance profile.
- Each domain must have a unique, non-overlapping site prefix.
- Use a dedicated tunnel prefix.
- Do not NAT inter-domain traffic in the initial profile.
- IPv6, overlapping-prefix translation, and dynamic address allocation are deferred.

### Access control

- Default-deny forwarding between domains.
- Permit only the selected destination host and TCP port for the first test.
- Deny unrelated ports and unsolicited reverse-initiated connections unless separately allowed.
- Keep service-level authentication enabled. A permitted route or firewall rule does not replace application authentication.
- Do not enable transit from one federated domain to a third domain.

## 4. Control-plane and data-plane separation

The current prototype proves authenticated gateway-to-gateway control communication and signed metadata exchange. The MVP adds a separate user traffic path:

- Control plane: `ofnd` over TLS 1.3.
- Data plane: WireGuard interface and kernel IP routing.
- Policy plane: local firewall rules and service-level authorization.

Initially, operators configure the three planes independently. Integration and automation are explicitly out of scope until the manual topology works and its security boundaries are tested.

## 5. Failure behavior

- If the WireGuard tunnel fails, inter-domain traffic stops; local LAN traffic and local services continue.
- If the remote gateway is stopped, the local domain must not lose local DNS, authentication material, or access to local services.
- When the tunnel returns, static routes and firewall policy remain as configured; no broad fallback route is installed.
- A failure of the `ofnd` control session must not silently disable or broaden an already configured data-plane policy.
- A failure of the data plane must not be interpreted as revocation of domain identity or trust.

## 6. Acceptance tests

1. Two Linux gateways establish WireGuard connectivity over the selected IP underlay.
2. Each gateway can reach the remote tunnel address.
3. A client in Domain A can establish a TCP connection to the selected service in Domain B through the site routes.
4. The service can authenticate the client independently of WireGuard.
5. A non-approved TCP port is unreachable across the federation.
6. Unsolicited reverse-initiated access is denied.
7. A local service in Domain A remains reachable when Gateway B or the tunnel is stopped.
8. A local service in Domain B remains reachable when Gateway A or the tunnel is stopped.
9. Restoring the tunnel restores only the explicitly configured inter-domain reachability.
10. The test is repeatable from a documented configuration on ordinary Linux hosts.
11. Operators can inspect WireGuard peer state, route table, firewall counters, and service-level logs to diagnose failures.
12. The selected transport is tested without public Internet connectivity when a private IP-capable link is available.

A successful ping alone is insufficient. At least one real TCP application connection must be demonstrated.

## 7. Operational requirements

- Document key generation, secure exchange, storage permissions, and rotation for WireGuard keys.
- Document the exact routes and firewall rules on both gateways.
- Record MTU and test large TCP transfers to detect fragmentation/PMTU problems.
- Keep configuration in version control without private keys.
- Back up gateway configuration and document recovery.
- Do not expose the WireGuard UDP listener beyond the intended underlay policy.
- Do not claim production readiness or independent security review.

## 8. Deferred

- Automatic WireGuard peer provisioning by `ofnd`.
- Automatic route or firewall installation.
- Dynamic routing (Babel, BGP, or another protocol).
- Multiple paths and automatic failover.
- IPv6.
- Multi-peer daemon support.
- Service discovery and global naming.
- Delivery ACKs for metadata outbox.
- General-purpose transit between third-party domains.

## 9. Next implementation sequence

1. Run the disposable [network-namespace lab](../operations/NETWORK-NAMESPACE-LAB.md) using `scripts/lab/two-domain-netns.sh`.
2. Fix any failures in the manual WireGuard + static-route + nftables topology before adding automation.
3. Extend the lab only for demonstrated gaps: restart behavior, MTU/large TCP transfers, and observability.
4. Repeat the same acceptance checks on two disposable Linux hosts over the intended private IP-capable transport.
5. Only after these tests pass, decide which configuration or policy should be represented in OFN metadata and what the daemon may safely automate.
