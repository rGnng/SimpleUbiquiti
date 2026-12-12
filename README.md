# SimpleUbiquiti

Lightweight, pure-LAN UniFi device controller for OpenWrt (`24.10+`) with a native LuCI Bootstrap interface.

See the [UniFi OS Server 6.0.24 protocol study](docs/unifi-6.0.24/README.md), [device catalog](docs/unifi-6.0.24/DEVICES.md) and [offline verification plan](docs/unifi-6.0.24/OFFLINE.md). Catalog entries identify hardware. Device compatibility and zero outbound traffic still require testing on the target firmware.

## Features

- **Zero external Go dependencies**: Built strictly with the Go standard library (`CGO_ENABLED=0`), static single binary (~3 MB `.ipk`, ~7 MB RAM).
- **LAN-only operation**:
  - No automatic outbound requests, telemetry, or external assets in LuCI.
  - Provisioned AP configs disable Ubiquiti analytics and crash log uploads.
  - Official firmware lookup and download are strictly user-triggered; firmware is cached in `/tmp/simpleubiquiti/firmware/` and served to APs over LAN.
- **Native OpenWrt integration**:
  - UCI configuration (`/etc/config/simpleubiquiti`) with standard LuCI `Save & Apply / Save / Reset / Revert`.
  - Auto-provisions changed configs on `Save & Apply` (`SIGHUP` reload).
  - Runtime state stored in `/tmp/simpleubiquiti/state.json` (tmpfs, zero flash wear).
  - OpenWrt Status Overview widget (`UniFi Devices`).
  - Ubiquiti L2 Discovery (`UDP 10001`) + Inform protocol (`AES-128-GCM` / `AES-128-CBC`, Zlib / pure-Go Snappy).
  - AP control: wireless SSIDs, 2.4G/5G channels, RGB LED color & brightness, locate LED, reboot, client list & kick, LAN firmware upgrade.

## Build OpenWrt Packages (`.ipk`)

Requires Go 1.22+. No OpenWrt SDK needed.

```sh
./openwrt/build_ipk.sh x86_64 amd64
./openwrt/build_ipk.sh aarch64_generic arm64
./openwrt/build_ipk.sh aarch64_cortex-a53 arm64
GOARM=7 ./openwrt/build_ipk.sh arm_cortex-a7_neon-vfpv4 arm
GOMIPS=softfloat ./openwrt/build_ipk.sh mipsel_24kc mipsle
```

Outputs in `build/`:
- `simpleubiquiti_<version>_<arch>.ipk` — Go daemon, UCI config, `procd` init, `rpcd` bridge
- `luci-app-simpleubiquiti_<version>_all.ipk` — Architecture-independent LuCI views, menu, ACL, and Status Overview widget

## Install on OpenWrt

```sh
opkg install simpleubiquiti_1.0.0-1_<arch>.ipk luci-app-simpleubiquiti_1.0.0-1_all.ipk
```

Access via LuCI: **Services → SimpleUbiquiti** and **Status → Overview → UniFi Devices**.
