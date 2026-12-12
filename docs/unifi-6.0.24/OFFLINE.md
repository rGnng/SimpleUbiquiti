# Verifying offline operation

[Build and evidence](README.md) · [Protocol](PROTOCOL.md) · [Device catalog](DEVICES.md)

**Target** — manage owned APs and switches with the WAN disconnected. The controller, devices and management browser should make no external requests, load no CDN assets and export no telemetry. Ordinary client traffic can use a separate routed network. Management traffic must never borrow that path.

The vendor [local management guide](https://help.ui.com/hc/en-us/articles/28457353760919-UniFi-Local-Management) documents direct local access. The [6.0.24 release notes](https://community.ui.com/releases/UniFi-OS-Server-6-0-24/bbfe83c6-3b22-457c-98bb-80ae2520926d) mention an internet requirement for the Debian Trixie upgrade. Treat installation, upgrades, runtime management and egress as separate questions. A functioning local login alone proves very little about outbound activity.

## Define the claim before testing

| Claim | Passing evidence | Example failure |
| --- | --- | --- |
| Offline functionality | A fresh browser and cold router manage the lab devices with no working WAN or external DNS. | A cached page works but a new session needs a remote font, login or model lookup. |
| Zero successful external traffic | Deny-by-default policy plus observation at the WAN and any upstream resolver. | The AP queries a router resolver which forwards to a public service. |
| Zero attempted external traffic | No out-of-policy traffic at the source-side observation point, including DNS and rejected connections. | An AP repeatedly tries a public NTP server and the firewall drops it. |
| No telemetry export | No reporting requests, external callbacks, queued uploads or vendor reporting jobs in the custom stack. | A crash report spools locally and waits for a later connection. |
| Minimal local collection | Only necessary management fields survive parsing. No client identities, histories, packet payloads or diagnostic archives in strict mode. | A local overview poll returns full client MACs and a Wi-Fi password. |

A device must transmit some status for this protocol to work. If the requirement means no device metrics even on the LAN, ordinary Inform may be incompatible. The controller can avoid asking for optional blocks, discard unsolicited data and enforce no export. Only testing a specific firmware can establish what it attempts to send. Record any exceptions instead of silently weakening the target.

## What the supplied build contains

The following are static observations, grouped by process. The hostnames illustrate why a hostname blacklist would be incomplete. They are neither a list of sites to allow nor evidence that every path ran.

### Network application

- The device manager distinguishes `inform_as_notif` events, including crash, recovery and trace bodies. It can process `crash_sent_to_analytics`. A local notification, an AP making its own internet request, and a controller forwarding a report are three different events.
- The common system generator can write `system.analytics.status` when a model and firmware support the toggle. The examined management generator emits `report_crash=true`. The common UniFi system block writes `unifi.feature.always_send_crash_logs=enabled`. These are distinct settings. A site opt-out alone cannot prove how a given device handles all three.
- The AP system settings lookup uses the management setting `enable_analytics` with a false fallback. The batching tracer checks a different helper. In this build that helper permits enqueueing if the management setting is enabled **or** the application property `analytics.enabled` evaluates true. Its property reader uses true as the fallback. This is a code-level default. I did not verify effective runtime overrides, initialization or actual transmissions.
- The batching implementation has default queue capacity 512 and a scheduler argument of 5,000 ms. It drains queued events into JSON envelopes and has an HTTP PUT path. The production URL branch names `trace.svc.ui.com/traces`. Empty queue processing returns early, so the period is not a transmission rate. Metadata construction includes controller build, host OS and architecture, Java version, and a pseudonymous controller identifier. A pseudonymous identifier may still link reports over time.
- Device event classes cover adoption, connection, disconnection, topology changes and upgrades. Reporter registrations include Wi-Fi settings, network settings and switch-port features. The class names establish available categories. They do not prove that a particular client record was sent.
- Some Inform errors carry a marker used by `AnalyticsAppender`. The logging path has full-crash and message-report branches, client availability checks and throttling. `ReportSender` can issue a PUT with a timestamp and controller version. The application also contains a production crash-report service reference. Remove reporting clients and queues entirely from the independent controller.
- Network contains firmware API, fingerprint metadata and image references. Its on-disk UIDB and firmware groupings are sufficient for the included static lookup. No remote catalog request is necessary.

### UniFi Core, host services and browser

| Evidence in the application layer | Observed reference | Interpretation |
| --- | --- | --- |
| `/usr/share/unifi-core/app/config/default.yaml`, lines 147–164 | Public WebRTC ICE servers at Cloudflare, Google and Twilio. Error analytics enabled in the base settings. | Separate from the device-facing local STUN service. Omit WebRTC, remote access and reporting from the custom controller. |
| Same file, production cloud block around lines 201–213 | `sso.ui.com`, `config.ubnt.com`, `fw-update.ubnt.com`, `trace.svc.ui.com`, setup, organization, audit and other service URLs | These are configured destinations. Avoid cloud identity, remote setup and cloud backup dependencies. |
| Same file, discovery block around lines 225–231 | `static.ui.com` fingerprint metadata and icon bases, local UIDB path, loopback discovery client | Use local model metadata and packaged artwork or text. |
| `/etc/fluent-bit/audit.conf` | Tails local audit files and forwards to a Unix socket | The socket is local. The file alone does not determine downstream delivery. |
| Network `app-unifi/hybrid-swai-10.6.109.0-g2c6b0a256.js` | Conditional Google Fonts stylesheet reference for Lato | A conditional asset path needs a cold-browser test on each relevant screen. |
| Network `app-unifi/react/js/85104.fc95fe8f05d257016a86.js` | Mapbox RTL plugin URL | A library default might be unused. Avoid remote map integrations. |
| Core `@ubnt/unifi-portal/dist/local/main-2.76557e29b571f77c.js` | CSS import for IBM Plex Mono from Google Fonts | Even assets under a directory called local can refer to external resources. |

The browser bundles also contain ordinary links, documentation and feature-specific URLs. A clickable help link and an automatic resource fetch have different effects. Source inspection cannot establish which bundles load on first use. No evidence here establishes malicious intent.

## Required changes in SimpleUbiquiti

| Component | Current behavior | Strict offline requirement |
| --- | --- | --- |
| [Firmware backend](../../internal/firmware/firmware.go#L74-L190), [RPCs](../../internal/server/server.go#L550-L567) and [LuCI](../../openwrt/files/www/luci-static/resources/view/simpleubiquiti/firmware.js) | User-triggered external checks and downloads | Exclude external clients, methods, schema, ACL entries and buttons in the offline build. A hidden button alone leaves the RPC callable. |
| [AP template](../../internal/cfg/base_u6m.cfg#L602-L617) | Remote syslog and netconsole are disabled. Password SSH remains enabled alongside four `*.ubnt.pool.ntp.org` targets | Remove inherited destinations and keys. Use only local numeric time sources. Keep SSH off unless explicitly required and securely configured. |
| [Profile builder](../../internal/cfg/builder.go#L25-L47) | Tries to disable crash reporting using a prefixed key | Validate the bare management field on the exact firmware. Request all applicable analytics and crash opt-outs. Treat unverified toggles as untrusted. |
| [System template](../../internal/cfg/base_u6m.cfg#L1-L24) | IDP remains enabled. The revised template disables mesh. | Build only the intended profile. Local multicast is distinct from internet reporting. Inventory it and disable optional features if compatible. |
| [Listeners and URL selection](../../cmd/simpleubiquiti/main.go#L37-L44), [discovery](../../internal/discovery/discovery.go#L54-L118), [address selection](../../internal/server/server.go#L56-L99) | Wildcard listeners, broadcast discovery, route-based IP guess | Select an explicit management address and interface. Refuse invalid or WAN selections and keep admin RPC loopback-only. A UDP route lookup by itself does not prove a packet was sent. |
| [Overview](../../internal/server/server.go#L600-L743), [store](../../internal/store/store.go#L297-L375) and [ACL](../../openwrt/files/usr/share/rpcd/acl.d/luci-app-simpleubiquiti.json) | Per-client identity, aliases, addresses and rates. Overview now omits WLAN passwords and preview uses redaction. The management ACL still grants UCI read access. | Return an allowlisted nonsecret status object. Exclude credentials throughout. Strict mode omits stations and aliases and disables related UI and actions. Keep any optional client view explicit, volatile and locally authorized. |
| LuCI views | No direct public HTTPS asset literal found in the project's five JS files | Use system fonts and packaged assets. Test the installed LuCI theme, status page, login and browser too. Do not insert vendor image URLs, analytics, service workers, map tiles or external fallback assets. |

The current Go daemon uses no vendor runtime. Preserve that separation. Keep the documentation, product catalog and development scripts outside the shipped package. Avoid logging raw Informs, crash bodies, PSKs, device keys, identifiable station histories, or full generated configurations. Sanitize error messages. Disable automatic support bundles and persistent client statistics.

## Network design for the first lab

```text
Dedicated admin browser ── local HTTPS ── OpenWrt LuCI ── rpcd ── loopback Go RPC
                                              │
                               explicit management interface
                                              │
                      management VLAN ── AP management + test switch
                                              │
                         local DHCP, authoritative DNS, local clock

Client SSIDs ── separate tagged client VLANs ── independent client policy
Management WAN forwarding and controller internet output ── deny
```

| Source | Permit locally | Deny or isolate |
| --- | --- | --- |
| AP or switch management identity | DHCP as deployed, local-only DNS, local NTP, expected discovery, controller Inform and tested local STUN | Other VLANs, public or fallback resolvers, arbitrary multicast routing, external IPv4 and IPv6, QUIC, cloud endpoints and internet updates |
| Controller daemon | Replies on established local exchanges, management-interface discovery and verified local control traffic | Internet output, unintended interface broadcasts, redirects to external origins, inherited proxy services |
| Admin browser | Only the chosen local management origin and necessary local login assets | Third-party JavaScript, stylesheets, fonts, remote images, prefetch, browser sync and cloud-backed DNS |
| Local DNS and time services | Authoritative management-zone answers and a local time reference | Forwarding management queries or silently using public pool servers |
| Ordinary Wi-Fi clients | The site's separate client policy | Access to the controller and device management interfaces |

On OpenWrt, blocking VLAN forwarding alone does not cover the router's own outbound traffic. If the router must keep internet access for other duties, isolate the controller process with a dedicated service identity or network namespace and enforce an output rule there. Include traffic generated on its behalf by DNS, proxy and time services. Separate clients by VLAN and routing policy rather than blocking the AP's entire physical uplink. Apply the same policy to IPv6, including alternate gateways and resolver advertisements. Start with a spare router and retain a separate local recovery path.

Serve DNS from a management-only view with no upstream for unknown names. A public hostname sent to that resolver still counts as an attempted external lookup, even if answered locally with an error. Use a local clock with a documented source. For a strictly disconnected installation, use a local time reference independent of WAN.

Use a clean browser profile without extensions, sync or background services during the test. A dedicated origin can enforce a restrictive Content Security Policy with same-origin scripts, styles, images, fonts and connections. Verify compatibility with LuCI before applying policy to shared pages. Include blocked asset loads and DNS prefetch in the failure record. A browser with WAN access can fetch assets even when the router daemon cannot.

## Firmware without a WAN path

1. Obtain approved firmware outside the management network. Transfer the image with a separately authenticated manifest containing exact model and board allowlist, version, size, digest and provenance. Keep the controller offline throughout.
2. Check the manifest trust source, model, version, free storage, digest and available vendor signature validation before admitting the image. A digest received with an untrusted file proves no origin. Reject unknown compatibility and missing integrity data.
3. Write to a private staging location, verify, then publish atomically. Restrict the HTTP handler to the approved immutable artifact, expected management peer and bounded maintenance window. No remote redirects or fallback download.
4. Confirm the target version on a later authenticated Inform, recheck privacy and connectivity, and expire the cached copy. If storage or trust checks fail, leave the device unchanged. Never schedule automatic flash attempts.

## Acceptance plan and release evidence

Run these tests on owned, isolated hardware. No row below has been certified on a physical device in this review.

| Phase | Exercise | Required evidence |
| --- | --- | --- |
| Baseline | Observe the empty lab, browser and stock device separately before enrollment. | Establish which component originates each query. Include pre-adoption attempts. |
| Cold start | Clear test browser cache and volatile controller state. Boot without WAN. | Login, Overview, Devices, Wireless, Clients and Firmware views work locally or are deliberately absent. No off-origin requests. |
| Adoption | Enroll one known wired AP. Interrupt the handoff once. | One durable device, no site WLAN data during bootstrap, confirmed new key, correct revision, no remote assistance. |
| Drift | Apply an SSID change twice, remove the last WLAN, then interrupt a response. | No duplicate work. Old SSID disappears. Latest configuration is confirmed after recovery. |
| Switch | Observe a known isolated switch and verify port indices from physical link changes. | Correct hardware profile, counters and uplink identity. No implicit VLAN or PoE writes. |
| Failure | Stop DNS, NTP and local STUN separately. Restart controller and devices. | Local degraded status, no public fallback, no adoption loss and no unrelated configuration changes. |
| Browser | Visit every enabled page with cache disabled, including empty and error states. | Zero external origin loads, blocked resource attempts, preconnects and public DNS queries attributable to the app. |
| Firmware | Test wrong board, mismatched digest, missing file and approved local staging. | Invalid images never appear as upgrade options. Only the expected local origin serves the approved artifact. |
| Soak | Observe at least 72 hours and repeat through a scheduled maintenance window and a WAN-link change behind the deny rules. | Separate counts for allowed LAN activity, denied attempts and successful off-LAN transfers. No accumulated report spool. Repeat after firmware changes. |

Observe the AP-side management link, router input/output/forward counters, resolver logs, WAN boundary and browser Network panel simultaneously. Use metadata-only counters whenever possible. Use synthetic identifiers and lab WLANs. Keep temporary captures local, redact before sharing and destroy raw captures when finished. A clean WAN counter cannot reveal retries stopped on the management side.

For each run record the controller commit, package hash, exact model and system ID, firmware version, topology, browser build, test window, DNS questions outside the allowed zone, denied egress attempts, successful external bytes, browser origins and outcome. Report counts per component. Use **contained, still attempting** when even one denied external attempt occurs. Reserve **no external attempts observed** for a clean, explicitly bounded test window. Neither result guarantees future firmware behavior.
