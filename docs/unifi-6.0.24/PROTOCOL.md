# Local device protocol in UniFi Network 10.6.109

[Build and evidence](README.md) · [Hardware catalog](DEVICES.md) · [Privacy and acceptance tests](OFFLINE.md)

The device initiates the HTTP exchange. During normal operation the controller returns work in the response to an Inform. The admin browser talks to the controller separately. The inspected paths for discovery, heartbeats, adoption and configuration can use local addresses. This is a basis for an independent LAN controller. It does not certify the stock OS or a particular AP firmware as silent on the internet.

Throughout this document, **observed** means visible in the supplied build's code or metadata. **Proposed** describes SimpleUbiquiti behavior to implement and test. Names of Java components refer to the [evidence index](README.md#evidence-and-reproduction).

## 1. Transport boundaries

| Flow | Function | Offline design |
| --- | --- | --- |
| Device ↔ management LAN, UDP 10001 | Local discovery and candidate metadata | Bind only to intended management interfaces. A known device can use a configured local Inform address across subnets. |
| Device → controller, TCP 8080 | HTTP `/inform` request, binary response | Reserve the path for devices. No public listener, port forward, browser login, redirects or cloud proxy. |
| Device ↔ local controller, UDP 3478 | STUN binding and connection-request service | Implement and test locally. Never substitute a public STUN endpoint. |
| Device → local controller, TCP 8080, optional | Firmware retrieval by local URL | Permit only a verified staged image during an approved upgrade. |
| Administrator → OpenWrt | LuCI over the site's local HTTPS port | LuCI → rpcd → loopback daemon. Keep admin RPC inaccessible to the AP VLAN. |

The [official port reference](https://help.ui.com/hc/en-us/articles/218506997-Required-Ports-Reference) also lists syslog, flow logging, hotspot and support features. The installer's `portmap.json` maps UDP 3478 and 5514 plus TCP 5671, 6789, 8080, 8444, 8880–8882 and 28082 under NETWORK. It lists UDP 10003 under UOS. The outer archive has a separate discovery executable and Core has a loopback discovery-client URL. Do not infer a requirement to expose every mapped port, or substitute UDP 10003 for 10001.

For a routed site, give the AP an explicit reachable LAN address. Ubiquiti documents local DNS for `unifi`, DHCP options and direct Inform URL configuration in its [adoption guide](https://help.ui.com/hc/en-us/articles/360012622613-UniFi-Device-Adoption) and [Layer 3 guide](https://help.ui.com/hc/en-us/articles/204909754-Remote-Adoption-Layer-3). Prefer a numeric management IP during initial tests. Avoid making controller discovery depend on a public resolver.

## 2. Discovery and identity

**Observed.** The Network discovery parser has a legacy v0 path and a shared v1/v2 parser. The latter reads a one-byte version, one-byte command and two-byte big-endian payload length. Each item has a one-byte type, two-byte big-endian length and that many value bytes. There can be multiple interface tuples. The selected response path handles commands `0x06` and `0x80`. A v2 branch treats `0x08` separately. The parser also tracks v2 sender and sequence information to suppress duplicates.

| Tag, hex | Interpretation in this build | Implementation note |
| --- | --- | --- |
| 01 | Six-byte device MAC | Keep distinct from interface addresses. |
| 02 | Six-byte interface MAC plus four-byte IPv4 address | Collect every tuple. Do not assume the last one is the management address. |
| 03 | Firmware/platform text | Keep as fallback when a dedicated version is missing. |
| 0A, 0B, 0C | Uptime, hostname, platform | Hostnames and platform labels are hints. |
| 10 | Numeric system ID | Compare as an integer. Render in hex for the catalog. |
| 12, 13 | v2 sequence and sender MAC | Preserve separately from the device MAC. |
| 15, 16 | Model code and firmware version | The adapter uses the model field and prefers the dedicated version when present. |
| 17, 18 | Factory-default and locating flags | Preserve missing as unknown. Neither flag proves ownership. |
| 19, 1A | DHCP use and bound state | Useful for reachability diagnostics. |
| 1B, 1C | Required version and SSH port | Display if needed. Do not start an SSH session. |
| 35 | IPv4 netmask | Optional. |
| 3B, 3C | Stack unit count and maximum unit field | Do not flatten a stacked switch into a standalone one. |

**Repository difference.** [discovery.go](../../internal/discovery/discovery.go#L121-L185) assigns the model from tag 0C, displays 14, and omits 10, 15 and 16. It replaces the IP for every tag 02. Preserve compatibility with older reports while adding the newer fields. Malformed or incomplete messages should produce no managed state. Require a bounded, fully parsed observation and age it out.

**Identity precedence.** In the inspected Java discovery adapter, a known model string is tried before a system ID fallback. The Inform handler tries the numeric `sysid` first and then `model`. The enum lookup normalizes case. These paths can disagree. Preserve both observations, their source and the firmware version. Refuse writes on conflict. A corrected match still requires a trusted device key and operator-approved profile.

For example, `sysid=42577` means `0xa651`, corresponding to U6M. The same retail SKU includes UAM6 at `0xa611`. The physical unit is indexed separately by a normalized MAC and its durable ownership record. The [offline lookup helper](identify.py) also resolves names, aliases and GUIDs without querying UIDB online.

## 3. Binary Inform framing

**Observed.** The normal encrypted path carries a binary HTTP body. The response sets `Content-Type: application/x-binary` and a length. The servlet uses the declared request length, rejects lengths above 10 MiB and requires enough bytes for the header and declared payload. A chunked request with no declared length cannot be assumed to work. The following multi-byte fields are big-endian.

| Offset | Bytes | Meaning |
| ---: | ---: | --- |
| 0 | 4 | ASCII `TNBU`, integer `0x544e4255` |
| 4 | 4 | Packet version. The response serializer reuses the header's version. |
| 8 | 6 | Raw MAC bytes |
| 14 | 2 | Flags |
| 16 | 16 | Per-message IV or GCM nonce |
| 32 | 4 | Data version. The inspected JSON decoder accepts 1. |
| 36 | 4 | Encoded payload length in bytes, excluding this header |
| 40 | variable | Encrypted body, including any GCM authentication tag |

| Flag | Meaning |
| --- | --- |
| `0x01` | Encrypted |
| `0x02` | zlib |
| `0x04` | Snappy block |
| `0x08` | AES-GCM rather than legacy CBC |

Processing order for the encrypted path is header validation → ownership and key policy → decryption → optional decompression → JSON object → state transition. The handler rejects simultaneous zlib and Snappy flags. Snappy uses the block-buffer API. The ordinary device path rejects plaintext. A stored GCM-only policy can reject CBC. Use that policy for known modern profiles. CBC has padding but lacks GCM's authenticated integrity.

The GCM path uses the serialized 40-byte header as additional authenticated data, a 16-byte nonce and a 128-bit tag. The outgoing length includes the 16-byte tag. CBC uses block padding. The reply renderer creates a fresh IV, serializes JSON, clears compression flags and emits flags 9 for GCM or 1 for CBC. It adds `server_time_in_utc` as a **decimal string of Unix milliseconds**. Use the accepted session's key for the reply, including a handover response. Keep key bytes out of documentation, logs and test captures.

The servlet can signal malformed input with 400, an unknown device with 404, an incomplete read with 400 or 408, and overload with 503. These describe branches in this server. Do not treat any HTTP status alone as proof of adoption or an applied configuration.

**Proposed Go checks.** [inform.go](../../internal/protocol/inform.go#L218-L291) and [server.go](../../internal/server/server.go#L108-L229) already implement much of the layout. Require the supported version, encryption and a valid flag combination. Check sizes against remaining bytes before converting lengths to platform-sized integers. Reject oversized bodies explicitly. Bound zlib and Snappy output during production of the output, including each copy, and bound concurrent work on 32-bit routers. Keep the existing smaller input limit until measurements justify changing it. Record only aggregate rejection reasons. Test a synthetic valid object for each supported compression and cipher combination with independent fixtures, including response timestamp type and header integrity.

## 4. Adoption and configuration state

The diagram shows a proposed minimal wired workflow based on the observed management-only branch. Some devices require additional steps.

```text
Device                         Local controller                      Operator
  |-- discovery / first Inform -->|  candidate only                       |
  |<--------- idle reply ---------|                                       |
  |                               |<-- approve verified device/profile ---|
  |                               |  durably save pending key and version |
  |-- bootstrap Inform ---------->|                                       |
  |<-- setparam with mgmt_cfg ----|  no site WLAN secrets                 |
  |-- Inform under new key ------>|  confirm ownership                     |
  |<-- setparam with full config -|  record desired revision               |
  |-- Inform reporting revision ->|  confirm applied state                 |
  |<-- noop with interval --------|---------------------- status --------->|
```

**Observed.** The Network server distinguishes its factory key context, a device key list, adoption state, completion, GCM status, desired `cfgversion` and reported version. It checks when a factory-key exchange is allowed. An initial `setparam` path sends only `mgmt_cfg`. In one branch the controller advances the target version after generating that management payload. A later Inform can complete adoption and a version discrepancy drives full provisioning. There is also a separate management update before provisioning for some devices lacking confirmed GCM state.

Network's specifically named `two_phase_adopt` branch also deals with upgrade and pre-provisioning requirements. It can track `two_phase_adopt_expected_cfgversion` and send `preprovision_system_cfg`. Keep this distinct from the ordinary management-only handoff. There is no evidence that all APs need a pre-provisioning upgrade. If a particular firmware requires one and no verified local image exists, stop and report that condition.

**Proposed persistent state** per unit consists of identity, verified profile, pending or active key reference, minimum allowed cipher, adoption phase, desired revision, last confirmed revision and bounded retry metadata. Use a protected file or service for secrets and a separate nonsecret UCI device section. Avoid rewriting flash on every heartbeat. Update volatile reachability, last-seen time and counters separately.

| Condition | Controller behavior |
| --- | --- |
| Discovery only or no approval | Show a candidate, never send configuration or queued management actions. |
| Pending handoff, lost reply or restart | Recover the same pending transaction and limit retries. Do not rotate on every Inform or repeated click. |
| Confirmed key, old configuration | Offer the newest compatible configuration once per retry window. |
| Matching authenticated version | Mark that revision confirmed. Verify the applied radio, SSID or port state where reported. |
| Established device returns in factory state | Pause writes and require explicit recovery. Preserve the previous record. |
| New desired state while delivery is pending | Supersede older configuration work and generate from one consistent snapshot. |
| Unsupported firmware, identity conflict or failed persistence | Hold writes and display the reason. |

The [earlier synthetic review](../../PLAN.md) reproduced a failed adoption transition and unstable version generation. Revision `838b7c5` introduced pending and confirmed adoption, deterministic configuration ordering and retries. The [pending handoff](../../internal/server/server.go#L183-L202) still includes `system_cfg` before the new key is confirmed. Split this response and defer the site settings until a subsequent authenticated Inform.

## 5. Management and system payloads

**Observed management format.** In the standard renderer, `mgmt_cfg` is a JSON string of LF-terminated `key=value` lines. The string builder accepts a bare key and a value. The configuration equality helper also removes bare `cfgversion` lines before comparing content. This evidence concerns the controller-to-device payload. Files stored internally by firmware can use different names.

| Field | Observed behavior and local design |
| --- | --- |
| `cfgversion` | Opaque revision. The server generates 16-character hex values in several paths. A device's report is the acknowledgement signal. |
| `capability` | Can contain `notif`, `notif-assoc-stat` and conditional `fastapply-bg`. Advertise only implemented features. |
| `authkey` | Conditional key transition field. Do not include it in idle replies or status views. |
| `inform_url` | Conditional controller override or migration. Keep the original reachable LAN address unless an explicit migration is in progress. |
| `stun_url` | Device STUN defaults to the controller host with a locally configured port. |
| `mgmt_url` | The observed product builds a site management URL. Test whether omission is accepted before mapping it to a local UI. |
| `use_aes_gcm` | The inspected management renderer requests true. Confirm successful use before pinning. |
| `report_crash` | The inspected renderer emits true. The proposed offline profile requests false and drops unsolicited diagnostics. |
| `led_enabled`, `selfrun_guest_mode` | Device- and site-dependent settings. Extra setup and unit-version fields exist for other families. |

[BuildMgmtCfg](../../internal/cfg/builder.go#L25-L47) currently prefixes keys with `mgmt.`, uses `mgmt.servers.1.url`, always includes a key and lacks a local STUN URL. Treat this as a high-priority interoperability difference, including for the apparent crash opt-out. Verify a management-only exchange on an isolated AP before trusting any setting. Do not send both spellings speculatively.

**Observed system format.** The standard full `setparam` branch includes `cfgversion`, `system_cfg` and `mgmt_cfg`. Supported hardware may receive `blocked_sta`. A capability- and setting-dependent test-and-commit path sets `cfgtimeout` to 300. Do not enable this path until commit, failure and rollback are understood for the exact firmware. One equality path computes a checksum over system config, blocked stations and management configuration with version lines removed. It does not prescribe the algorithm for an independent controller's revision tokens.

**Proposed generator.** Canonicalize the effective profile, local URLs, radio/port settings, WLAN data and relevant management settings. Sort extra keys, preserve semantic interface order and exclude self-referential version lines. Use a durable opaque revision per effective change. Keep any content checksum private, especially when it covers passwords. Recheck the desired snapshot before delivery. Repeated saves of an unchanged configuration must produce identical bytes and no new work.

### AP profiles

The renderer dispatches different implementations for Atheros-family, Broadcom, MediaTek and Espressif APs. Radio topology and feature support affect generation. Treat the [embedded U6M file](../../internal/cfg/base_u6m.cfg) as a historical example only.

- Derive radio and VAP mappings from a tested model profile. Validate country, band, channel, width, power, bridge, VLAN and interface names together. A UI band selector cannot determine the correct interface number.
- Keep `radio.N`, `wireless.N`, `aaa.N`, bridge ports and enabled states consistent. Network uses `true` and `false` for the observed hidden-SSID fields in both wireless and AAA groups. The revised builder writes both fields as booleans in text form. Several other status keys genuinely use enabled/disabled.
- Treat WPA mode, SAE, key management, PMF and the WLAN passphrase as one security profile. Reject unsupported combinations, unrepresentable input, excess SSIDs and line breaks. Clear unused slots and stale secrets. Validate the resulting SSIDs with a local client.
- [Current slot mapping](../../internal/cfg/builder.go#L75-L99) assigns two slots per band and rejects excess WLANs. Check the mapping on the exact target firmware. Disable mesh, unexpected hidden VAPs and remote logs unless explicitly tested and requested.
- Read `radio_table`, `radio_table_stats`, `vap_table`, `system-stats` and uptime as optional observations. Do not infer a missing block means the radio went away. Keep per-station processing off for the strict privacy profile.

### Switch profiles

Network selects a separate switch renderer. It has management VLAN, `switch.port.N`, `switch.vlan`, spanning tree, tagged VLAN, native PVID, link negotiation, LLDP and PoE logic. Capabilities and overrides affect the generated values. A firmware bundle relationship does not establish a shared port map.

1. Begin with read-only `port_table`, `lldp_table`, uptime and aggregate counters. Compare reported port indices to a physical chassis. Preserve distinctions between copper ports, uplinks, SFP groups and stack units.
2. Verify a disposable non-uplink port on one specific switch. Preserve the management path and all unrelated ports. Require a recovery path before attempting any configuration change. Avoid translating a partial UI change into a replacement config with missing defaults.
3. Model native, tagged and management VLANs independently. Validate that the management VLAN remains reachable over the uplink. Gate PoE, aggregation and spanning-tree changes separately. Keep power-only devices out of switch provisioning.

## 6. Reports, replies and asynchronous actions

| Device input | How to treat it |
| --- | --- |
| Ordinary Inform | Update last seen, capabilities, firmware, version and permitted metrics. Check ownership and configuration drift. |
| `inform_as_notif` | Route `notif_reason` and `notif_payload` to an event handler. The enumerated reasons include `cmd`, `setparam`, `cmd-provision`, `cmd-upgrade`, `cli-upgrade`, `event`, `crashlog`, `recovery` and `trace`. Discard diagnostic bodies in the strict profile. |
| `inform_as_request` | Route `request_reason` and `request_payload` separately. The unknown-reason path returns a noop. Do not allow a partial report to erase a complete snapshot. |

An ordinary `noop` can specify `interval` in seconds. The device model uses a fallback of 30 seconds and can constrain the next interval using `inform_min_interval`. The handler also knows `immediate`. Optional response fields include `live_update`, `fingerprint`, `include_blocks` and `exclude_blocks`. Omit optional requests by default. A conditional exclusion of `fingerprints` and `dpi_stats` appears for controllers with UCore. Its presence does not establish AP support for suppression.

| Action | Observed Network response | SimpleUbiquiti comparison |
| --- | --- | --- |
| Idle | `_type=noop`, interval and server time | Add server time, honor the reported minimum and base missed-heartbeat state on the negotiated interval. |
| Locate start / stop | `_type=cmd` with `cmd=set-locate` or `unset-locate` | [Go dispatch](../../internal/server/server.go#L489-L544) uses locate and unlocate. Keep UI names independent from wire names. |
| Reboot | Dedicated `_type=reboot`, soft path has `reboot_type=soft` | Current Go dispatch wraps reboot inside cmd. Verify on a spare device. |
| Station disconnect | `_type=cmd`, `cmd=kick-sta` and client MAC | Same general shape in Go. Disable in strict mode if station tracking is off. |
| Provision | `_type=setparam` with fields appropriate to the phase | Split ownership from full site configuration. |
| Firmware | `_type=upgrade` with version and URL, plus conditional metadata | Go supplies a cached file URL only. Verify compatible model, digest, version and local origin. |
| Reset | Separate `setdefault` response type exists | Exclude from initial implementation. |

For one-off actions distinguish requested, offered, observed and expired states. Locate can be checked against `locating`. Uptime returning to a smaller value is evidence of a reboot, not proof of cause. An upgrade completes only after an authenticated report shows the intended firmware and the device remains reachable. Never automatically repeat disruptive actions on a lost reply.

## 7. Local STUN and firmware

The Network STUN service uses a legacy binding exchange. Its binding response echoes the transaction ID and contains mapped, changed and source addresses. The parser checks for a Change Request attribute. The device manager also records `connect_request_ip` and `connect_request_port` and has a separate connection-request mechanism. Its role is consistent with prompting an earlier check-in. Verify timing on hardware. It is distinct from delivery of configuration in the HTTP response.

SimpleUbiquiti has no corresponding service. Test periodic polling first, then compare local STUN enabled and disabled on the same firmware. For any implementation, bind to the configured management interface and constrain replies to the intended local peer. Never relay to arbitrary addresses supplied in a report. Core's public WebRTC ICE servers belong to another feature.

The vendor URL builder has local `/dl/firmware/` and `/dl/firmware-cached/` paths. Other upgrade branches can supply remote URLs. The offline design serves only pre-imported, verified images at a local address. See the [offline policy](OFFLINE.md) for the package and network controls. No firmware was downloaded, flashed or verified in this study.
