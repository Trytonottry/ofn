# OFN Design Principles

These principles guide architecture and implementation. They are constraints for evaluating proposals, not claims that the current project already satisfies them.

## 1. Autonomy by default

A domain owns its infrastructure, local identity policy, resources, admission decisions, and operational lifecycle. Federation does not transfer administrative authority.

## 2. No mandatory global coordinator

No single service should be required for all domains to identify themselves, resolve every name, exchange every route, or continue local operation. Optional shared services may exist, but alternatives and failure behavior must be documented.

## 3. Reachability is not trust

A route proves, at most, that a path may exist. It does not establish that the remote domain is trustworthy or that a resource is authorized. Routing, authentication, trust, and authorization are separate decisions.

## 4. Scoped trust

Trust should be explicit, contextual, and revocable. A domain may trust another domain to carry a specific route or serve a specific resource without trusting its users, governance, or other announcements.

## 5. Pseudonymity without false anonymity claims

Cryptographic identifiers need not contain civil identity. However, identifiers, network metadata, usage patterns, and relationships can be correlated. Implementations must document metadata exposure and avoid promising anonymity.

## 6. Local-first operation

A domain should retain local name resolution, identity verification material, essential service discovery, and locally hosted services during loss of external connectivity, to the extent practical.

## 7. Hybrid transport

The architecture must not assume a single physical medium or provider. Transport adaptation should be separated from federation semantics. Transport diversity does not imply that every path is equally reliable, private, or secure.

## 8. Minimize data

Collect and retain only data required for a stated operational or security purpose. Define retention, access, and deletion policies. Avoid a universal user activity database.

## 9. Open specifications and independent implementations

Protocol behavior must be documented sufficiently for independent implementation. Interoperability tests should validate behavior rather than require one codebase.

## 10. Prefer existing standards

Reuse established networking, cryptographic, and serialization standards where they satisfy requirements. New protocol elements require a documented problem statement and comparison with existing alternatives.

## 11. Fail safely and visibly

Invalid signatures, expired announcements, policy violations, and ambiguous authorization must not silently become trusted state. Failures should be observable without collecting unnecessary personal data.

## 12. Operational simplicity

Every subsystem creates maintenance, upgrade, monitoring, and incident-response costs. Add components only when a demonstrated requirement justifies them.

## 13. Community governance with local sovereignty

Shared standards should be developed transparently. Communities retain control over their own deployments and may decline protocol extensions or federation relationships.

## 14. Incremental deployment

A useful local deployment must not depend on global adoption. Compatibility and migration paths should be considered from the beginning.
