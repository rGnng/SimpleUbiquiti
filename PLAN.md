# SimpleUbiquiti next steps

Reviewed `main` at `6e7d884` on 2026-12-12.

**Recommendation — hold deployment.** Make one U6M access point (AP) work reliably through adoption, a Wi-Fi change, and a router reboot before expanding model support. U6M is the proposed first target because it is the only embedded profile. Hardware compatibility is still unverified.

## How the controller fits together

LuCI edits UCI configuration and calls the Go daemon through rpcd and loopback HTTP. The daemon imports UCI on startup and SIGHUP. UDP discovery lists candidates. An AP picks up queued work when it sends an Inform request. The store keeps device state in RAM and a file under `/tmp`, while the command queue exists only in memory.

Keep the standard-library Go binary and native LuCI forms. The main design change is to give each kind of data one owner. Use UCI for durable user settings, protected storage for device keys, and RAM for live observations. Rebuild pending configuration from desired settings and AP reports after a restart.

## What I reproduced

These observations come from temporary Go tests against an exported copy of the reviewed commit, using synthetic data and in-process HTTP handlers. Counts from map iteration vary by run.

| Scenario | Observed result | Source |
| --- | --- | --- |
| Build the same two dual-band WLANs 100 times | 64 distinct versions. The second SSID appeared on only one band. | `internal/cfg/builder.go:55–67,176–184` |
| Run automatic provisioning 100 times with unchanged settings and no initial version | 100 configurations queued for one registered AP | `internal/server/server.go:374–400` |
| Request adoption, deliver the new settings, then report the matching version with the new key | Adopted changed from true to false during handoff and stayed false. A subsequent WLAN change queued nothing. | `internal/server/server.go:92–110,207–229`, `internal/store/store.go:310–317` |
| Reload UCI after deleting the only WLAN | The store still contained one WLAN | `internal/uci/uci.go:174–200` |
| Inspect generated configuration and the overview response | Template password placeholders, enabled extra wireless settings, remote logging and netconsole remained. Overview returned the synthetic Wi-Fi passphrase. | `internal/cfg/base_u6m.cfg:17–24,387–503,621–644`, `internal/server/server.go:518–526` |

## Implementation order

### 1. Make generated configuration safe and repeatable

Start with regression tests for the configuration builder and read-only RPC responses. These can run offline before touching an AP.

- Replace site-specific template content with explicit U6M defaults. Remove inherited credentials and destinations. Disable unused wireless, mesh, remote logging and netconsole settings. Make time servers deliberate and document which network activity belongs to the AP. The SSH password field and WLAN passphrases are placeholders. Check whether the remaining fixed keys were ever deployed and rotate any that were.
- Sort extra keys before serializing and hashing. Generate WPA and SAE values consistently. Validate band capacity and model before queuing changes. Until more profiles are tested, keep unknown models visible for monitoring only.
- Remove secrets from `overview` and redact `preview_cfg`. Review the read ACL for the underlying UCI file too. Separate status access from credential editing and restrict secret-bearing files to their intended owner.

**Done when** 100 identical renders produce one byte sequence and version, unused networks are disabled, unsupported requests give a clear error, and a status-only user cannot retrieve credentials through RPC or UCI.

### 2. Finish adoption and preserve ownership across reboots

The adoption RPC marks a device adopted before confirmation. The next Inform can clear that flag, and the new key only lands in temporary state. The LuCI managed table requires a UCI device section, but the Adopt button only calls the RPC (`devices.js:38–41,229–258`).

- Track pending and confirmed adoption separately. Persist the pending key securely before handoff. Confirm ownership only after an Inform with the new device key. Keep configuration acknowledgement separate. Restrict normal commands to confirmed devices using the expected credentials.
- Create or update exactly one durable device record per normalized MAC, preserve unrelated LuCI edits, refresh pending and managed rows, and surface persistence errors. Provide a recovery path for interrupted adoption and existing manually configured devices.

**Done when** the simulated sequence above creates one managed row, survives a daemon restart and an empty `/tmp`, and accepts a later WLAN change. Test interrupted handoff, repeated clicks and failed writes.

### 3. Make Save & Apply converge on the requested settings

- Parse and validate a complete UCI snapshot before replacing active settings. Distinguish deliberate deletion from invalid input. Reconcile removed devices, removed options and zero WLANs. Retire or reconcile the parallel runtime-only WLAN write methods.
- Keep only the latest desired configuration per AP. Compare it to the reported version at startup, reload and subsequent Informs. Retry unacknowledged configuration with backoff. Keep one-off actions such as reboot separate from retries. Today the queue is popped before delivery and a saved desired version can suppress retries (`server.go:102–117,384–397`).
- Restart or rebind when enablement or ports change. The current init script only sends HUP, and the Go reload handler leaves listeners unchanged. Show RPC failures in LuCI and distinguish queued changes from confirmed changes.

**Done when** deleting the last WLAN clears it, invalid input preserves the last valid settings, repeat applies queue no duplicates, and a missed response or restart still leads to the newest configuration being confirmed.

### 4. Verify OpenWrt operation before release

- Configure the management interface and advertised address explicitly. Inform and discovery currently bind all interfaces, and `DetectLANIP` uses a route lookup that may select the wrong address. Test on a router with separate WAN and LAN interfaces.
- Bound decoded Inform sizes, concurrent work, HTTP timeouts and firmware cache use. Require a verified digest and a compatible device profile before offering an upgrade. Validate redirect destinations and serve only completed downloads. Keep firmware checks user-triggered.
- Normalize package ownership to root and check configuration permissions. Add CI for formatting, tests, race checks, vet, LuCI syntax, RPC/ACL agreement and package contents. Document tested AP firmware, recovery steps and measured router memory use.

**Release check** on an isolated OpenWrt router and spare U6M, install both packages, adopt once, change and remove an SSID, confirm client connectivity, reboot the router, and verify management resumes without re-adoption. Check the advertised address, network traffic and memory use. Test firmware compatibility checks with fixtures before any live upgrade.

## Verification scope

Go 1.22.2 compiled all eight packages and `go vet ./...` passed. The repository contains no Go tests. The temporary adoption, configuration and reload checks also ran under the race detector. `gofmt -l` flagged `internal/cfg/builder.go`. All five JavaScript files, both JSON files and the three shell scripts passed syntax checks.

All five README build targets produced packages. The x86-64 binary was statically linked and its 11 RPC method names matched the ACL. The archives recorded the build user's UID/GID, and the UCI file was packaged with mode 0644. No packages were installed on a router, no live AP was contacted, and no firmware was downloaded. The temporary checks are observations to turn into permanent regression tests.
