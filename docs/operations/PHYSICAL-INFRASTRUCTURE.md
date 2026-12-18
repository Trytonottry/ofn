# OFN Physical Infrastructure: Equipment Requirements

**Status:** Preliminary hardware profile for planning and lab procurement.  
**Scope:** Point-to-point radio backhaul, site routing, and a Linux host for the OFN agent. This is not a final bill of materials for a multi-site deployment.

This document separates equipment roles so that radio, routing, and OFN software responsibilities do not become coupled to one vendor or device.

## 1. Reference site topology

A basic two-site link has one radio at each end. Each radio pair forms one point-to-point backhaul link.

```text
Domain A                                                   Domain B

 LAN / clients                                              LAN / services
      |                                                          |
 MikroTik hEX S                                             MikroTik hEX S
      |                                                          |
 Linux gateway / OFN agent                              Linux gateway / OFN agent
      |                                                          |
 PoE injector / power                                      PoE injector / power
      |                                                          |
 Outdoor radio A  )))))) point-to-point radio link ((((((  Outdoor radio B
```

The diagram is a functional reference, not a requirement to stack three separate boxes at every site. The Linux host may perform the WireGuard gateway role in the first MVP. The hEX S provides site edge routing, local segmentation, and management functions where appropriate. The radio pair provides only the physical/IP underlay.

For the initial MVP, keep the roles explicit:

- **Radio bridge:** transports Ethernet/IP between sites. It does not decide which OFN services are authorized.
- **MikroTik hEX S:** local routing, VLANs, firewall, and management. It is not a Linux host and does not run the Linux OFN agent.
- **Linux gateway/agent host:** runs Linux, WireGuard for the current data-plane profile, and the OFN agent when that component is implemented.
- **Local switch/AP:** connects clients and local services; size and PoE requirements depend on the site.

Avoid deploying the radio in router/NAT mode unless a specific topology requires it. A transparent bridge or a deliberately routed underlay is easier to reason about. Do not accidentally create double NAT between domains.

## 2. Radio backhaul

### One link

A point-to-point link requires **two outdoor radios**, one at each endpoint. A relay site that connects two separate directions normally needs two independent radio links and therefore four radios, unless a different multi-point design is selected.

Previously considered equipment families:

- MikroTik **LHG 5 ax** — candidate integrated 5 GHz outdoor CPE for a point-to-point link.
- Ubiquiti **PowerBeam 5AC Gen2** — previously considered alternative for a dedicated 5 GHz bridge.

These are candidate examples, not a final selection. Do not mix radio models or assume interoperability without checking the actual bridge mode, frequency regulations, channel width, antenna gain, firmware, and management requirements.

### Radio selection criteria

Before buying, verify at the actual installation locations:

- line of sight and Fresnel-zone clearance;
- legal frequency range, EIRP limits, DFS requirements, and permitted channel widths;
- expected distance, interference, and channel reuse;
- target throughput in both directions under realistic channel conditions;
- weather rating, operating temperature, wind loading, and mounting hardware;
- Ethernet speed and PoE standard/voltage;
- management access and firmware update process;
- whether the radio can operate as a transparent bridge without NAT.

Do not infer real throughput from the advertised PHY rate. The acceptance target for the first network should be based on measured application throughput and latency at the intended sites.

### Physical installation per endpoint

Minimum installation accessories:

- suitable mast/wall mount and corrosion-resistant fasteners;
- outdoor UV-resistant Ethernet cable, correctly rated for the environment;
- compatible PoE injector or PoE switch port, with voltage and polarity verified against the radio;
- Ethernet surge protection appropriate to the cable run;
- correctly bonded mast and surge protector grounding, installed according to local electrical and lightning-protection requirements;
- weatherproof cable entry, drip loop, glands, and enclosure where needed;
- protected indoor power supply.

Outdoor Ethernet runs and antennas create lightning/surge exposure. Do not omit bonding and surge protection, and do not treat a small UPS as lightning protection.

## 3. Site router: MikroTik hEX S

The previously discussed **MikroTik hEX S (RB760iGS)** is a compact site router candidate.

Intended roles:

- route the local site LAN;
- terminate VLANs and apply local firewall policy;
- provide a management path to radios and site equipment;
- provide static routes between local segments and the Linux gateway where the topology requires it;
- expose operational counters and status for monitoring.

Important boundary:

- RouterOS is not a general-purpose Linux environment. The OFN Linux agent cannot be installed on the hEX S as an ordinary Linux daemon.
- The hEX S is not the selected Linux WireGuard gateway in the current MVP profile. RouterOS has its own WireGuard implementation, but using it as the tunnel endpoint would be a separate implementation choice requiring interoperability and policy tests. Do not silently substitute it for the Linux gateway described in the MVP.
- Check the exact RB760iGS hardware revision, RouterOS version, interface/PoE capabilities, and throughput with the intended firewall/VLAN configuration before deployment.

For a simple site, one hEX S per site is a reasonable starting point. Larger PoPs with several radios, sector access points, many VLANs, or higher aggregate throughput may need a more capable router and a managed PoE switch. Do not buy the larger PoP design for a two-site proof of concept.

## 4. Linux host for the OFN agent and data-plane gateway

The agent is not yet a production component and its final resource profile has not been measured. The figures below are procurement guidance for a small Go-based daemon, not a verified minimum specification.

### Preferred initial option: x86-64 mini-PC

Recommended baseline per site:

| Component | Planning target |
|---|---|
| CPU | Modern low-power x86-64, 2–4 cores |
| RAM | 8 GB preferred; 4 GB may be sufficient for an isolated agent/gateway |
| Storage | 64 GB SSD minimum planning size; prefer replaceable SSD over soldered flash |
| Network | At least 2 × 1 GbE if the host routes between LAN and radio/underlay; 1 × 1 GbE if it is only an agent host |
| OS | Maintained Linux distribution with WireGuard kernel support |
| Power | Stable DC supply; include in site UPS/DC-UPS budget |
| Management | SSH, serial/console recovery where available, watchdog support desirable |

A low-power Intel N-series class mini-PC is an example of the category, not a mandated model. Prefer a unit with two independent Ethernet interfaces, documented Linux support, replaceable storage, and a vendor that publishes firmware/BIOS updates.

### Lower-cost alternative: ARM single-board computer

An ARM board can run the agent if all of the following are true:

- the OS is a maintained 64-bit Linux distribution;
- the board exposes a supported `arm64/aarch64` userspace and kernel;
- the project builds and tests the agent for that architecture;
- it has at least 2 GB RAM (4 GB preferred for gateway plus diagnostics);
- it has reliable Ethernet, preferably native Gigabit Ethernet;
- persistent storage is eMMC or NVMe/SSD, not a microSD card for continuous write workloads;
- it supports unattended boot, watchdog/recovery, and a stable power supply;
- the selected WireGuard implementation and kernel modules are supported.

For a gateway, check that Ethernet is not internally bottlenecked by a shared USB 2.0 bus. Some inexpensive boards advertise Gigabit Ethernet but cannot sustain useful line-rate forwarding. Measure real throughput, CPU load, packet loss, and temperature with the actual WireGuard and firewall configuration.

ARM is technically viable for a lightweight Go agent; it is not automatically the better choice for a network gateway. The current agent's actual CPU/RAM use is unknown, and the board must be validated before buying multiple units.

### Decision

Use an x86-64 mini-PC for the first physical two-site prototype. It reduces architecture and driver uncertainty and can run both the Linux WireGuard gateway and the future agent. Consider ARM only after the agent has an ARM64 CI build and a representative board passes throughput, storage, reboot, and long-duration tests.

Do not add a separate mini-PC solely for the agent if the Linux gateway host already has sufficient capacity. Conversely, do not try to force the agent onto the hEX S.

## 5. Power, enclosure, and environmental protection

For each outdoor site, budget for:

- UPS or DC UPS sized for the router, radio PoE load, Linux host, and switch/AP if present;
- measured load and required autonomy, including battery ageing and cold-temperature derating;
- separate protected power feeds where practical;
- ventilated indoor cabinet or appropriately rated outdoor enclosure;
- cable glands, strain relief, and service loops;
- surge protection and grounding;
- temperature monitoring where equipment is exposed to heat/cold.

Calculate autonomy from measured watts, not device-advertised maximum power alone. Verify the actual PoE voltage and power budget before selecting injectors or a DC UPS.

## 6. Example equipment sets

### A. Minimal two-site point-to-point prototype

Per complete link:

| Qty | Equipment | Purpose |
|---:|---|---|
| 2 | Outdoor radio units (one per endpoint) | Point-to-point backhaul |
| 2 | Compatible PoE injectors or PoE ports | Radio power |
| 2 | Mounting kits | Outdoor installation |
| 2 | Ethernet surge protectors and grounding/bonding hardware | Cable/surge protection |
| As needed | Outdoor Ethernet cable and glands | Radio-to-indoor connection |
| 2 | MikroTik hEX S, if used at both site edges | Local routing/firewall |
| 2 | Linux mini-PCs for the initial profile | WireGuard gateway and future OFN agent |
| 2 | UPS/DC UPS units | Site power continuity |

This is a planning list. Existing switches, routers, computers, and UPS units may be reused if they meet the requirements.

### B. Intermediate relay site

For a relay connecting two independent radio directions:

- 2 radio units for the upstream link;
- 2 radio units for the downstream link;
- 1 MikroTik hEX S as the basic routing/firewall/management device;
- PoE injectors or a correctly sized PoE switch;
- UPS/DC UPS;
- protected enclosure, mounts, outdoor cable, surge protection, and grounding.

A pure transit relay does not automatically need an OFN agent host. Add a Linux host only if the site actually provides a gateway, control-plane, monitoring, local service, or other compute function.

### C. Hybrid point-of-presence (future, not MVP)

A larger PoP may require:

- two independent backhaul radios;
- one sector/access-point radio (previously considered MikroTik mANTBox ax 15s);
- a capable router (previously considered MikroTik RB5009UG+S+IN);
- managed VLAN/PoE switch;
- Linux compute host only for services that need it;
- UPS/DC UPS, cabinet, grounding, and multiple mounts.

This is a later expansion profile. It is not a requirement for the first two-domain link.

## 7. Procurement and acceptance checklist

Before ordering:

- [ ] Confirm site coordinates, path profile, line of sight, Fresnel clearance, and mounting permissions.
- [ ] Confirm legal frequency/EIRP and channel plan for the jurisdiction.
- [ ] Select one radio model per link and verify bridge compatibility.
- [ ] Confirm PoE voltage, polarity, and power budget for every radio.
- [ ] Confirm hEX S hardware revision and RouterOS feature/throughput requirements.
- [ ] Choose Linux host architecture; prefer x86-64 for the first prototype.
- [ ] Confirm the Linux host has enough Ethernet interfaces for its actual gateway role.
- [ ] Select storage and power protection suitable for unattended operation.
- [ ] Check overlap between site prefixes and existing LAN/VPN networks.

Before accepting a site:

- [ ] Verify radio link stability, signal/noise, modulation changes, latency, packet loss, and throughput over a sustained period.
- [ ] Verify local LAN operation with the inter-site radio link disconnected.
- [ ] Verify WireGuard and static routes over the real underlay.
- [ ] Verify allowed and denied TCP flows against the [data-plane MVP acceptance profile](../roadmap/MVP-DATA-PLANE.md).
- [ ] Verify reboot recovery after power interruption.
- [ ] Verify monitoring and remote management without exposing management interfaces to untrusted networks.
- [ ] Record device model, hardware revision, firmware, configuration backup, keys owner, and recovery procedure.

## 8. Explicitly unresolved

The following cannot be finalized from the current architecture alone:

- exact radio model and antenna configuration (requires site survey and regulatory review);
- channel/frequency plan and legal EIRP;
- exact mini-PC or ARM board model (requires agent build and gateway benchmark);
- UPS capacity (requires measured site load and autonomy target);
- number of switches, access points, and client radios (depends on site topology);
- whether the hEX S remains a separate edge router or a later RouterOS WireGuard endpoint is tested.

Do not turn this preliminary list into a bulk purchase order before validating one complete link and one representative site.
