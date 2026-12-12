# Offline UniFi management on OpenWrt

**Reference build** · UniFi OS Server 6.0.24 for Linux x64 · UniFi Network 10.6.109-36013-1 · reviewed 2026-12-12 against SimpleUbiquiti `012e1bb`, with repository comparisons updated for `838b7c5`

**Recommendation** — keep the Go controller and native LuCI UI. Implement the local device protocol with an explicit hardware allowlist. Start with a wired U6M on an isolated VLAN, then a single switch in observation mode. Hold provisioning on the current build. Its adoption response includes the site Wi-Fi configuration before the new management key has been confirmed.

| Read first | What it covers |
| --- | --- |
| [Device protocol](PROTOCOL.md) | Discovery fields, Inform framing, adoption, management and system configuration, command differences, STUN and firmware |
| [Offline operation and verification](OFFLINE.md) | Trace paths, external assets, privacy controls, firewall policy, failure tests and release criteria |
| [Device catalog](DEVICES.md) | Human-readable tables for every UIDB record, additional model codes and firmware labels |
| [AP family](aps.csv) · [Switch family](switches.csv) · [All devices](devices.csv) | Filterable rows with aliases and hardware identifiers |
| [Controller model index](controller-models.csv) · [Device metadata](catalog.json) | Compiled model codes and chipsets, product identifiers, capabilities, radio and port data, and firmware groupings |

This is a static interoperability study. I inspected the installer, image layers, embedded databases, selected Java bytecode and browser assets. I did not start the installer, run the vendor services, contact a device, or record a live session. References to a setting, endpoint or command establish that a path exists in this build. They do not establish its runtime frequency, its effect on every firmware version, or an absence of other paths.

## What changes the implementation

1. **Identification comes first.** The same U6-Mesh SKU maps to two different chipsets. The Network software also puts some power devices in its switch family. Only an explicitly tested model, system ID and firmware combination should receive configuration.
2. **Separate adoption and provisioning.** The inspected handler can send only management settings, wait for the next authenticated Inform, and subsequently reconcile the system configuration. A LuCI click is a request. It cannot establish that a device accepted a key.
3. **Match the wire fields.** The Network renderer writes bare names in `mgmt_cfg`. The Go implementation writes `mgmt.*`. Locate, reboot and the server timestamp also differ. Confirm each difference with sanitized local fixtures before changing production behavior.
4. **Enforce privacy at multiple boundaries.** AP crash and analytics flags, Network trace reporting, OS services, browser resource loading, forwarded DNS and firmware downloads have distinct controls. The current template still configures four public time servers. The current firmware RPCs can reach vendor servers on demand.
5. **Make observation cheap and short-lived.** A local heartbeat is necessary for this management protocol. Avoid requesting optional client history, DPI and diagnostics. Keep only the fields the operator explicitly needs. Discard the remaining data locally.

## How to identify a device offline

From the repository root, use the bundled Python 3 helper. It reads two local files and accepts known identifiers. It does no discovery, network access, adoption or configuration.

```sh
cd docs/unifi-6.0.24
python3 -B identify.py --label U6-Mesh
python3 -B identify.py --model U6M --sysid 42577
python3 -B identify.py --model USMINI2 --sysid 0xed31
python3 -B identify.py --label UVC-G4-Bullet
```

| Evidence | Correct interpretation |
| --- | --- |
| SKU `U6-Mesh` alone | Ambiguous. `UAM6` / `0xa611` is MediaTek. `U6M` / `0xa651` is QCA Maple. |
| SKU `USW-Flex-Mini` alone | Ambiguous. `USMINI` / `0xed30` is Nuvoton. `USMINI2` / `0xed31` is Espressif. Both have five ports. |
| System ID `0xa682` alone | Two records. One has the Network model `U7PRO`. Preserve both until more evidence arrives. |
| `USMINI` and `0xed31` | Conflict. Keep the previous trusted identity and request operator review. |
| `US8P150` and `0xeb10` | Older compiled variant associated with the US-8-150W product. Preserve the exact compiled code for the hardware profile. |
| `UVC-G4-Bullet` | Recognize as a camera. Do not adopt, request client data, or offer firmware. |

The helper returns `candidate`, `ambiguous`, `compiled-only`, `unknown` or `conflict`. Even a single marketing-label match is only a candidate. A compiled-only result can identify hardware omitted from the product database. Neither lookup nor MAC address establishes ownership. The helper accepts decimal Inform IDs or hexadecimal values starting with `0x`. Use `--guid` for catalog GUIDs. The UIDB record UUID identifies a product record, never a physical unit.

### Catalog coverage

| Source in this build | Count | Interpretation |
| --- | ---: | --- |
| Network UIDB | 698 | Snapshot shipped in the Network app |
| UniFi Core UIDB | 701 | Includes all 698 IDs plus two regional buttons and USW-LR-Switch-8-PoE |
| Union by UIDB UUID | 701 | Includes equipment outside UniFi Network and an unknown placeholder |
| Core records with Network metadata | 243 | 74 uap, 95 usw and 74 other family records |
| Network model enum | 247 | 82 UAP, 108 USW and 57 other codes, excluding the UNKNOWN sentinel |
| Firmware bundle keys | 161 | Firmware grouping metadata, including historical names |

The counts overlap. They are complete for these specific sources, not a claim about every product ever sold. Ten system IDs and sixteen case-folded SKUs each map to multiple records. The catalog keeps both UIDB snapshots' aliases. Core supplies the primary metadata, with differing older Network fields retained in `network_uidb_differences` for the selected hardware fields. The JSON preserves raw triplet components and GUIDs. No meaning is assumed for an undocumented triplet position. The catalog omits artwork, compliance documents, videos and vendor code.

Use the compiled CSV to map an exact code to chip and system ID. Its 224 codes associated by system ID with UIDB products include historical variants. The [remaining 23](DEVICES.md#additional-controller-codes) stay separate. A single product row can represent several revisions. Treat firmware `base_model`, `include_fw`, `aka_by` and hidden flags as hints for research. None establish image compatibility. The CSV family extracts group by UIDB Network type. All remaining physical APs and switches are listed in the other device groups.

## Evidence and reproduction

The [vendor release notes](https://community.ui.com/releases/UniFi-OS-Server-6-0-24/bbfe83c6-3b22-457c-98bb-80ae2520926d) identify Network 10.6.109. The [supplied installer](https://fw-download.ubnt.com/data/unifi-os-server/e092-linux-x64-6.0.24-505c8a4f-4ea0-58f5-8d6b-51c934151388.24-x64) contains a ZIP appended to an x86-64 ELF file. Its `image.tar` is an OCI image with two gzip layers. Both layer hashes matched the embedded manifest. The Debian package status inside the larger layer confirms the build suffix. These hashes identify the bytes inspected. They do not independently authenticate the publisher.

| Artifact | SHA-256 |
| --- | --- |
| Installer, 757,100,887 bytes | `521b5ba4c627ad8a67e847a7bc935927db98892c2f93188a8f88f803df1cbcd4` |
| Application layer | `2f6e459a89a94fc0284668dd5289f69354039753c1911919ba5c6f929105ee9e` |
| `/usr/lib/unifi/lib/ace.jar` | `dd7cf96fcdbc656f509d47e0fec650ded11a6901c72468bc6b80dba87b2e9c19` |
| Nested `BOOT-INF/lib/internal-dependencies.jar` | `933989504d61fc6b1ef9c5ee59b6e332aab5c506ee200fd6e44982d2a9be5a1f` |

I used CFR 0.152 to inspect selected classes in the nested JAR. Obfuscated names below identify this build only. In the model enum, I recorded the model name, family, chipset, numeric system ID and port count from the constructor arguments. The compiled CSV is a separate, version-pinned input. Check it against the enum again for each new release. The renderer does not run or import the JAR.

| Subject | Evidence locator inside the nested JAR, relative to `com.ubnt` unless indicated |
| --- | --- |
| Discovery TLVs and normalization | `com.a.a.a.semXpEF`, `com.a.a.a.CQQKEnCwfGhMbyNL`, `net.neZPfPqPW` |
| Model lookup | `i.g.a.yItwtByRuCdVHkTKtR` and `data.yItwtByRuCdVHkTKtR` |
| Servlet registration, framing and crypto | `service.GZDtmG`, `net.InformServlet` and its nested header class, `com.a.a.pLZcbZDS` |
| Inform routing, adoption, config equality | `service.devmgr.l.GZDtmG`, `service.devmgr.l.lEqnHBvr`, `service.devmgr.eIKJEjCLEp` |
| Notifications, optional blocks, commands | `service.devmgr.l.TyDxa`, `service.devmgr.l.HNJb`, `service.devmgr.b.b.JqavkCnR`, `service.devmgr.pwrBbMmsTA` |
| STUN, URL selection and management strings | `net.AecetMwbYgssDkXjiIU`, `service.config.TyDxa`, `service.config.xjIMkw`, `ace.MDXZdX` |
| Renderer dispatch, common settings, APs, switches | `service.config.fYGnwOUpd`, `service.config.LMXTHwTmoIKsA`, `service.config.wlCIXNdwAfMrKZjoT`, `service.config.VCbQOplVXDAdHIkkuKO` |
| Reporting | `service.system.TLBZlIPPxYdAQ`, `g.pLZcbZDS`, `service.trace.CQQKEnCwfGhMbyNL`, `service.trace.logerror.AnalyticsAppender`, `ReportSender` and `FullCrashReportSender` in the same package |

[Catalog generator](catalog.py) pins the three source JSON paths and their hashes. To reproduce the tables locally with the checked-in data, run the first command below from this directory. With an already extracted copy of the layer, the second command also rebuilds the JSON. Neither command needs an internet connection.

```sh
python3 -B catalog.py --out /tmp/unifi-tables
python3 -B catalog.py --root /path/to/extracted-layer --out /tmp/unifi-rebuilt
python3 -B -m unittest -v
```

The [offline tests](test_catalog.py) cover all 701 UUIDs, 247 compiled models, 626 distinct UIDB system IDs, ambiguous labels, conflicts, device categories and reproducible tables. They check the catalog independently of any live network.

The catalog and helpers are research material. The OpenWrt package script does not include this directory. For embedded use, generate a small index for explicitly supported devices and keep the full inventory on the engineering workstation.
