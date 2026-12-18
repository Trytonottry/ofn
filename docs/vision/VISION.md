# OFN Vision

## Purpose

Open Federation Network (OFN) aims to make it practical for independent communities, organizations, and individuals to create and operate interoperable network domains and to selectively connect those domains.

The project treats network infrastructure as an ecosystem of autonomous participants rather than a single service operated by one provider or governed by one mandatory control plane.

## Problem statement

Many useful information services depend on a small number of infrastructure providers, naming systems, platforms, and network paths. This concentration creates operational dependencies and can make local services unavailable when external connectivity or centralized services fail.

OFN explores an alternative architecture in which:

- independent domains can operate useful local services;
- domains can establish explicit, selective interconnection;
- users can carry cryptographic identities between compatible services;
- no global identity provider or directory is mandatory;
- multiple physical and logical transports can be used;
- communities retain control over their own resources and policies.

## Vision

A global, open ecosystem of interoperable network domains. Each domain is independently operated and can choose which other domains, routes, identities, and services it accepts.

OFN is not one network with one owner. It is a common set of protocols, specifications, and software that enables many networks to interoperate.

## Desired properties

1. **Autonomy:** each domain controls its own infrastructure and policies.
2. **Federation:** domains can selectively exchange reachability and services.
3. **Pseudonymous identity:** users and services can authenticate cryptographically without a mandatory real-world identity registry.
4. **Community governance:** shared standards evolve through transparent, documented processes.
5. **Hybrid connectivity:** deployments can combine private physical infrastructure and existing network transports.
6. **Local continuity:** local services remain useful when external links fail.
7. **Interoperability:** independent implementations can communicate using published specifications.
8. **Operational sustainability:** deployments should be maintainable by real communities with finite resources.

## Boundaries and limitations

OFN cannot remove dependence on physical infrastructure, spectrum regulation, power, equipment vendors, or applicable law. It cannot guarantee anonymity or prevent all forms of traffic analysis. A distributed design can reduce single points of failure, but it does not eliminate coercion, compromise, outages, or governance disputes.

OFN should provide technically meaningful autonomy and resilience without claiming that software architecture can override the legal obligations of operators or infrastructure owners.

## Success criteria

The first meaningful success is not global scale. It is a small, reproducible deployment in which two independently administered domains can:

- establish connectivity over more than one transport;
- authenticate domain and service announcements;
- apply independent peering and access policies;
- exchange access to explicitly published resources;
- continue local operation during inter-domain disconnection;
- be implemented and operated without a mandatory central service.
