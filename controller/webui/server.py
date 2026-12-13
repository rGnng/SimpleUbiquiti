#!/usr/bin/env python3
"""
Local offline server that serves the EXACT extracted factory UniFi OS 6.0.24
+ UniFi Network 10.6.109 web UI (`build/factory-webui/`) backed by a local
UniFi-compatible REST API populated with 20 APs, 5 Switches, and 15 Clients.
Zero external CDN/cloud traffic.
"""

import argparse
import base64
import hashlib
import json
import mimetypes
import os
import re
import struct
import time
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlparse

ROOT = Path(__file__).resolve().parent.parent.parent
WEBUI = ROOT / "build" / "factory-webui"
PORTAL_DIR = WEBUI / "portal"
NETWORK_DIR = WEBUI / "network"
FIXTURES_DIR = WEBUI / "fixtures"
UOS_ICON = PORTAL_DIR / "apple-touch-icon.png"

MANIFEST_SCRIPT = (
    '<script>window.UNIFI_OS_MANIFEST = {"model":{"id":"UOSSERVER","shortName":"OpenWrt","longName":"SimpleUbiquiti Local"},'
    '"images":[{"size":1024,"url":"/assets/images/1024.png"},{"size":64,"url":"/assets/images/64.png"},{"size":48,"url":"/assets/images/48.png"}]};</script>'
)


def load_fixture(name: str, default):
    p = FIXTURES_DIR / name
    if p.is_file():
        try:
            return json.loads(p.read_text(encoding="utf-8"))
        except Exception:
            pass
    return default


def make_ports(count: int, up_count: int, poe_start: int, poe_end: int):
    ports = []
    for i in range(1, count + 1):
        is_uplink = (i == count)
        is_up = (i <= up_count) or is_uplink
        has_poe = is_up and (not is_uplink) and (poe_start <= i <= poe_end)
        ports.append({
            "port_idx": i,
            "media": "SFP+" if is_uplink else "GE",
            "port_poe": poe_end > 0 and not is_uplink,
            "poe_caps": 3 if (poe_end > 0 and not is_uplink) else 0,
            "poe_enable": has_poe,
            "poe_mode": "auto" if (poe_end > 0 and not is_uplink) else "off",
            "poe_good": has_poe,
            "poe_power": f"{4.2 + (i % 7) * 1.3:.2f}" if has_poe else "0.00",
            "poe_voltage": "52.80" if has_poe else "0.00",
            "speed_caps": 1048575,
            "op_mode": "switch",
            "enable": True,
            "up": is_up,
            "is_uplink": is_uplink,
            "full_duplex": is_up,
            "speed": 10000 if is_uplink else (1000 if is_up else 0),
            "name": f"SFP+ Uplink {i}" if is_uplink else f"Port {i}",
            "tx_bytes": (180_000_000 + i * 42_310_000) if is_up else 0,
            "rx_bytes": (95_000_000 + i * 28_190_000) if is_up else 0,
            "tx_bytes-r": (125_000 + i * 8_000) if is_up else 0,
            "rx_bytes-r": (92_000 + i * 6_000) if is_up else 0,
            "stp_state": "forwarding" if is_up else "disabled",
        })
    return ports


class DemoBackend:
    def __init__(self):
        self.site_id = "6b1ca7199c840d8973944fc9"
        self.devices = []
        self.clients = []
        self.wlans = []
        self._build()

    def _build(self):
        now = int(time.time())
        self.wlans = [
            {
                "_id": "661f8531e78db50416deea01",
                "site_id": self.site_id,
                "name": "La Unifi",
                "enabled": True,
                "security": "wpapsk",
                "wpa_mode": "wpa2",
                "wpa3_support": True,
                "wpa3_transition": True,
                "wlan_bands": ["2g", "5g"],
                "hide_ssid": False,
                "is_guest": False,
                "ap_group_ids": ["6b1ca7199c840d8973944fd0"],
            },
            {
                "_id": "661f8531e78db50416deea02",
                "site_id": self.site_id,
                "name": "Office-Corp",
                "enabled": True,
                "security": "wpapsk",
                "wpa_mode": "wpa2",
                "wpa3_support": True,
                "wpa3_transition": True,
                "wlan_bands": ["5g"],
                "hide_ssid": False,
                "is_guest": False,
                "ap_group_ids": ["6b1ca7199c840d8973944fd0"],
            },
            {
                "_id": "661f8531e78db50416deea03",
                "site_id": self.site_id,
                "name": "OnIoT",
                "enabled": True,
                "security": "wpapsk",
                "wpa_mode": "wpa2",
                "wpa3_support": False,
                "wlan_bands": ["2g"],
                "hide_ssid": False,
                "is_guest": False,
                "ap_group_ids": ["6b1ca7199c840d8973944fd0"],
            },
        ]

        sw_specs = [
            ("Core-USW-24-PoE",    "USL24P",   0xed21, "10.0.0.10", 26, 18, 1, 12, "7.1.26.15869"),
            ("Floor2-USW-16-PoE",  "USL16P",   0xed20, "10.0.0.11", 18, 12, 1, 8,  "7.1.26.15869"),
            ("Lab-US-8-150W",      "USC8P150", 0xed03, "10.0.0.12", 10, 7,  1, 5,  "7.1.26.15869"),
            ("Desk-USW-Flex-Mini", "USMINI2",  0xed31, "10.0.0.13", 5,  4,  0, 0,  "2.1.0.708"),
            ("Rack-USW-48-PoE",    "USL48P",   0xed22, "10.0.0.14", 52, 31, 1, 18, "7.1.26.15869"),
        ]
        sw_by_name = {}
        for idx, (name, model, sysid, ip, pcnt, pup, ps, pe, ver) in enumerate(sw_specs):
            mac = f"74:ac:b9:10:00:{10 + idx:02d}"
            ports = make_ports(pcnt, pup, ps, pe)
            poe_total = sum(float(p["poe_power"]) for p in ports)
            uplink_mac = "74:ac:b9:10:00:10" if idx > 0 else "00:00:00:00:00:01"
            dev = {
                "_id": f"6700000000000000000000{idx:02x}",
                "site_id": self.site_id,
                "mac": mac,
                "name": name,
                "model": model,
                "type": "usw",
                "sysid": sysid,
                "ip": ip,
                "version": ver,
                "adopted": True,
                "state": 1,
                "uptime": 1_842_000 + idx * 310_200,
                "last_seen": now - idx * 2,
                "cfgversion": f"sw000000000000{idx:02d}",
                "locating": False,
                "led_override": "default",
                "system-stats": {"cpu": f"{4.2 + idx * 1.4:.1f}", "mem": f"{24.0 + idx * 3.1:.1f}", "uptime": str(1_842_000 + idx * 310_200)},
                "port_table": ports,
                "total_used_power": round(poe_total, 2),
                "total_max_power": 150 if pcnt <= 18 else (250 if pcnt <= 26 else 500),
                "num_sta": 0,
                "user-num_sta": 0,
                "guest-num_sta": 0,
                "tx_bytes": 12_400_000_000 + idx * 3_100_000_000,
                "rx_bytes": 9_800_000_000 + idx * 2_400_000_000,
                "tx_bytes-r": 4_200_000 + idx * 800_000,
                "rx_bytes-r": 3_100_000 + idx * 600_000,
                "uplink": {
                    "type": "wire",
                    "up": True,
                    "speed": 10000 if idx > 0 else 1000,
                    "full_duplex": True,
                    "uplink_mac": uplink_mac,
                    "uplink_device_name": "Core-USW-24-PoE" if idx > 0 else "OpenWrt",
                    "uplink_remote_port": idx + 1,
                },
            }
            self.devices.append(dev)
            sw_by_name[name] = dev

        ap_specs = [
            ("Lobby-U6M",          "U6M",     0xa651, 1,  36,  "Core-USW-24-PoE",    1, True),
            ("Reception-U6-Pro",   "UAP6MP",  0xa650, 6,  44,  "Core-USW-24-PoE",    1, True),
            ("Lounge-U6M",         "U6M",     0xa651, 11, 52,  "Core-USW-24-PoE",    1, True),
            ("Cafe-U6-Lite",       "UAL6",    0xa612, 1,  60,  "Core-USW-24-PoE",    1, True),
            ("Conf-A-U6-IW",       "U6IW",    0xa652, 6,  64,  "Core-USW-24-PoE",    1, True),
            ("Conf-B-U6-IW",       "U6IW",    0xa652, 11, 100, "Core-USW-24-PoE",    1, True),
            ("Office-N-U6-Pro",    "UAP6MP",  0xa650, 1,  108, "Floor2-USW-16-PoE",  1, True),
            ("Office-S-U6-LR",     "UALR6v3", 0xa638, 6,  116, "Floor2-USW-16-PoE",  1, True),
            ("Dev-Lab-U6M",        "U6M",     0xa651, 11, 149, "Lab-US-8-150W",      1, True),
            ("Studio-U7-Pro",      "U7PRO",   0xa682, 1,  157, "Floor2-USW-16-PoE",  1, True),
            ("Meeting-201-U6M",    "U6M",     0xa651, 6,  36,  "Floor2-USW-16-PoE",  1, True),
            ("Meeting-202-nanoHD", "U7NHD",   0xec20, 11, 44,  "Floor2-USW-16-PoE",  1, True),
            ("Breakroom-U6-Lite",  "UAL6",    0xa612, 1,  52,  "Desk-USW-Flex-Mini", 1, True),
            ("Exec-Suite-U6M",     "U6M",     0xa651, 6,  64,  "Rack-USW-48-PoE",    1, True),
            ("Boardroom-U7-Pro",   "U7PRO",   0xa682, 11, 149, "Rack-USW-48-PoE",    1, True),
            ("Terrace-W-U6M",      "U6M",     0xa651, 1,  153, "Rack-USW-48-PoE",    1, True),
            ("Courtyard-E-ACM",    "U7MSH",   0xe557, 6,  157, "Rack-USW-48-PoE",    1, True),
            ("Rooftop-FlexHD",     "UFLHD",   0xec26, 11, 161, "Rack-USW-48-PoE",    1, True),
            ("Annex-New-U6M",      "U6M",     0xa651, 1,  36,  "Lab-US-8-150W",      2, False),
            ("Warehouse-S-U6M",    "U6M",     0xa651, 1,  36,  "Rack-USW-48-PoE",    0, True),
        ]
        aps = []
        for idx, (name, model, sysid, ch2, ch5, sw_name, st, adopted) in enumerate(ap_specs):
            mac = f"d0:21:f9:f4:66:{0x10 + idx:02x}"
            sw = sw_by_name[sw_name]
            ver = "7.0.95.15999" if model == "U7PRO" else "6.8.2.15592"
            ap = {
                "_id": f"6800000000000000000000{idx:02x}",
                "site_id": self.site_id,
                "mac": mac,
                "name": name,
                "model": model,
                "type": "uap",
                "sysid": sysid,
                "ip": f"10.0.0.{101 + idx}",
                "version": ver,
                "adopted": adopted,
                "state": st,
                "default": not adopted,
                "uptime": (420_000 + idx * 86_400) if st == 1 else 0,
                "last_seen": (now - (idx % 10)) if st != 0 else (now - 4200),
                "cfgversion": "2adaf4c81d8127f4" if adopted else "0000000000000000",
                "locating": False,
                "led_override": "on" if (idx % 3 != 0) else "off",
                "led_override_color": "#0069d6",
                "led_override_color_brightness": 80,
                "satisfaction": 99 if st == 1 else -1,
                "system-stats": {"cpu": f"{5.2 + (idx % 9) * 1.7:.1f}", "mem": f"{26.5 + (idx % 7) * 2.1:.1f}", "uptime": str(420_000 + idx * 86_400)},
                "radio_table": [
                    {"radio": "ng", "name": "wifi0", "channel": ch2, "ht": 20, "tx_power_mode": "auto"},
                    {"radio": "na", "name": "wifi1", "channel": ch5, "ht": 80, "tx_power_mode": "auto"},
                ],
                "radio_table_stats": [
                    {"radio": "ng", "name": "wifi0", "channel": ch2, "cu_total": 14 + (idx % 12), "tx_retries": 4, "num_sta": 0},
                    {"radio": "na", "name": "wifi1", "channel": ch5, "cu_total": 9 + (idx % 10),  "tx_retries": 2, "num_sta": 0},
                ],
                "vap_table": [
                    {"essid": "La Unifi", "radio": "na", "channel": ch5, "up": st == 1, "is_guest": False, "num_sta": 0},
                    {"essid": "OnIoT",    "radio": "ng", "channel": ch2, "up": st == 1, "is_guest": False, "num_sta": 0},
                ],
                "num_sta": 0,
                "user-num_sta": 0,
                "guest-num_sta": 0,
                "tx_bytes": 1_850_000_000 + idx * 410_000_000,
                "rx_bytes": 920_000_000 + idx * 210_000_000,
                "tx_bytes-r": 640_000 + idx * 45_000,
                "rx_bytes-r": 320_000 + idx * 28_000,
                "uplink": {
                    "type": "wire",
                    "up": st != 0,
                    "speed": 1000,
                    "full_duplex": True,
                    "uplink_mac": sw["mac"],
                    "uplink_device_name": sw["name"],
                    "uplink_remote_port": (idx % 8) + 1,
                },
            }
            self.devices.append(ap)
            aps.append(ap)

        cli_specs = [
            ("MacBook-Pro-M3",    "Workstation",   "10.0.0.21", "a4:83:e7:11:22:01", 0,  "La Unifi",    "na", "ax", 36,  -38, 2401900, 1921600, "Apple"),
            ("iPhone-16-Pro",     "",              "10.0.0.22", "cc:3f:36:1e:69:02", 0,  "La Unifi",    "na", "ax", 36,  -44, 1201000, 1080900, "Apple"),
            ("iPad-Pro",          "Living iPad",   "10.0.0.23", "0c:a3:b2:24:62:03", 2,  "La Unifi",    "na", "ax", 52,  -51, 864700,  720600,  "Apple"),
            ("Apple-Watch-Ultra", "",              "10.0.0.24", "90:9c:4a:31:10:04", 2,  "La Unifi",    "ng", "ng", 11,  -58, 72200,   65000,   "Apple"),
            ("Pixel-9-Pro",       "Test Phone",    "10.0.0.25", "f4:f5:d8:44:91:05", 8,  "Office-Corp", "na", "ax", 149, -41, 1441200, 1201000, "Google"),
            ("Galaxy-Tab-S9",     "",              "10.0.0.26", "88:36:6c:51:a2:06", 6,  "Office-Corp", "na", "ax", 108, -49, 960800,  864700,  "Samsung"),
            ("Win11-Render-Box",  "Studio PC",     "10.0.0.27", "34:10:be:31:dc:07", 9,  "Office-Corp", "na", "ax", 157, -35, 2401900, 2401900, "Microsoft"),
            ("ubuntu-build-01",   "CI Runner",     "10.0.0.28", "b0:be:83:58:9a:08", 8,  "Office-Corp", "na", "ax", 149, -42, 1201000, 1201000, "Intel"),
            ("Doorbell-Front",    "Front Door",    "10.0.0.201","54:ef:44:4b:3f:09", 0,  "OnIoT",       "ng", "ng", 1,   -57, 72200,   54000,   "Xiaomi"),
            ("tasmota-C0CB78",    "Desk Plug",     "10.0.0.202","34:98:7a:c0:cb:10", 8,  "OnIoT",       "ng", "ng", 11,  -39, 72200,   54000,   "Espressif"),
            ("AC-LivingRoom",     "Living AC",     "10.0.0.203","64:9e:31:a1:5f:11", 2,  "OnIoT",       "ng", "ng", 11,  -43, 72200,   65000,   "Espressif"),
            ("AC-Bedroom",        "Bedroom AC",    "10.0.0.204","68:ab:bc:de:6f:12", 13, "OnIoT",       "ng", "ng", 6,   -47, 72200,   72200,   "Espressif"),
            ("ha-remote-panel",   "Wall Panel",    "10.0.0.205","3c:8a:1f:d7:5e:13", 10, "OnIoT",       "ng", "ng", 6,   -52, 72200,   65000,   "Espressif"),
            ("Mac-Studio-Board",  "Boardroom Mac", "10.0.0.29", "a8:66:7f:99:12:14", 14, "La Unifi",    "na", "ax", 149, -36, 2401900, 2161800, "Apple"),
            ("Cam-Courtyard-01",  "Garden Cam",    "10.0.0.206","e0:63:da:77:88:15", 16, "OnIoT",       "ng", "ng", 6,   -66, 58500,   39000,   "Ubiquiti"),
        ]
        for idx, (host, alias, ip, mac, ap_idx, essid, radio, proto, ch, sig, txr, rxr, oui) in enumerate(cli_specs):
            ap = aps[ap_idx]
            ap["num_sta"] += 1
            ap["user-num_sta"] += 1
            for rs in ap["radio_table_stats"]:
                if rs["radio"] == radio:
                    rs["num_sta"] += 1
            self.clients.append({
                "_id": f"6900000000000000000000{idx:02x}",
                "id": f"6900000000000000000000{idx:02x}",
                "user_id": f"6900000000000000000000{idx:02x}",
                "site_id": self.site_id,
                "mac": mac,
                "ip": ip,
                "hostname": host,
                "name": alias or host,
                "display_name": alias or host,
                "oui": oui,
                "vendor": oui,
                "status": "online",
                "type": "WIRELESS",
                "is_wired": False,
                "is_guest": False,
                "ap_mac": ap["mac"],
                "uplink_mac": ap["mac"],
                "uplink_device_name": ap["name"],
                "uplink": {"mac": ap["mac"], "name": ap["name"]},
                "essid": essid,
                "radio": radio,
                "radio_name": "wifi1" if radio == "na" else "wifi0",
                "radio_proto": proto,
                "channel": ch,
                "signal": sig,
                "rssi": sig + 95,
                "noise": -95,
                "satisfaction": 99 if sig > -60 else 92,
                "wifi_experience_score": 99 if sig > -60 else 92,
                "wifi_tx_retries_percentage": round(1.2 + (idx % 5) * 0.6, 1),
                "tx_rate": txr,
                "rx_rate": rxr,
                "tx_bytes": 12_000_000 + idx * 145_000_000,
                "rx_bytes": 8_500_000 + idx * 62_000_000,
                "usage_bytes": 20_500_000 + idx * 207_000_000,
                "tx_bytes-r": 48_000 + idx * 12_000,
                "rx_bytes-r": 22_000 + idx * 7_500,
                "uptime": 18_400 + idx * 7_320,
                "last_seen": now - (idx % 5),
                "first_seen": now - 86_400 * 7,
                "network": "Default",
                "network_name": "Default",
                "network_id": self.site_id,
                "network_members_group_ids": [],
                "fingerprint": {
                    "computed_dev_id": 4970,
                    "dev_id": 4970,
                    "dev_id_override": 0,
                    "has_override": False,
                },
            })

    def health(self):
        aps = [d for d in self.devices if d["type"] == "uap"]
        sws = [d for d in self.devices if d["type"] == "usw"]
        return [
            {
                "subsystem": "wlan",
                "status": "ok",
                "num_user": len(self.clients),
                "num_guest": 0,
                "num_iot": 6,
                "tx_bytes-r": 2_450_000,
                "rx_bytes-r": 1_280_000,
                "num_ap": len(aps),
                "num_adopted": sum(1 for d in aps if d["adopted"]),
                "num_disabled": 0,
                "num_disconnected": sum(1 for d in aps if d["state"] == 0),
                "num_pending": sum(1 for d in aps if not d["adopted"]),
            },
            {
                "subsystem": "lan",
                "status": "ok",
                "lan_ip": "10.0.0.68",
                "num_user": 0,
                "num_guest": 0,
                "num_sw": len(sws),
                "num_adopted": len(sws),
                "num_disconnected": 0,
                "num_pending": 0,
                "tx_bytes-r": 8_400_000,
                "rx_bytes-r": 5_100_000,
            },
            {"subsystem": "wan", "status": "ok", "num_gw": 0, "num_adopted": 0, "num_disconnected": 0, "num_pending": 0},
            {"subsystem": "www", "status": "ok"},
            {"subsystem": "vpn", "status": "unknown"},
        ]

    def hourly_report(self):
        now_ms = int(time.time()) * 1000
        out = []
        for h in range(24):
            t = now_ms - (23 - h) * 3600 * 1000
            out.append({
                "time": t,
                "num_sta": 10 + (h % 6),
                "wlan_bytes": 180_000_000 + (h % 8) * 95_000_000,
                "lan-tx_bytes": 240_000_000 + (h % 7) * 110_000_000,
                "lan-rx_bytes": 120_000_000 + (h % 5) * 65_000_000,
                "tx_retries": 3 + (h % 5),
                "wlan-num_sta": 10 + (h % 6),
                "lan-num_sta": 0,
            })
        return out

    def handle_cmd(self, mgr: str, body: dict):
        cmd = body.get("cmd", "")
        mac = str(body.get("mac", "")).lower()
        if mgr == "devmgr":
            for d in self.devices:
                if d["mac"] == mac:
                    if cmd == "set-locate":
                        d["locating"] = True
                    elif cmd == "unset-locate":
                        d["locating"] = False
                    elif cmd == "adopt":
                        d["adopted"] = True
                        d["state"] = 1
                        d["default"] = False
                    break
        elif mgr == "stamgr" and cmd == "kick-sta":
            self.clients = [c for c in self.clients if c["mac"] != mac]
        return {"meta": {"rc": "ok"}, "data": []}


class LiveGoBackend:
    """Live adapter backed by the running SimpleUbiquiti Go backend (/rpc/overview)."""

    def __init__(self, rpc_url: str):
        self.rpc_url = rpc_url.rstrip("/")
        self.site_id = (FIX_SITES.get("data") or [{}])[0].get("_id") or "f77189b7-4def-4a78-a908-09d394386483"
        self._opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        self._cache_ts = 0.0
        self._devices = []
        self._clients = []
        self._wlans = []
        self._lan_ip = "10.0.0.68"
        self._refresh(force=True)

    def _rpc_get(self, method: str):
        req = urllib.request.Request(f"{self.rpc_url}/rpc/{method}")
        with self._opener.open(req, timeout=5) as resp:
            return json.loads(resp.read().decode("utf-8"))

    def _rpc_post(self, method: str, payload: dict):
        data = json.dumps(payload).encode("utf-8")
        req = urllib.request.Request(
            f"{self.rpc_url}/rpc/{method}",
            data=data,
            headers={"Content-Type": "application/json"},
            method="POST",
        )
        with self._opener.open(req, timeout=8) as resp:
            return json.loads(resp.read().decode("utf-8"))

    @staticmethod
    def _parse_channels(channels):
        ch2, ch5 = 6, 36
        for item in channels or []:
            s = str(item)
            m2 = re.search(r"2\.4G:ch(\d+)", s)
            if m2:
                ch2 = int(m2.group(1))
            m5 = re.search(r"5G:ch(\d+)", s)
            if m5:
                ch5 = int(m5.group(1))
        return ch2, ch5

    @staticmethod
    def _guess_oui(mac: str, hostname: str) -> str:
        h = (hostname or "").lower()
        if "ipad" in h or "iphone" in h or "mac" in h:
            return "Apple"
        if "tasmota" in h or "ha-remote" in h or "aclr" in h or "acbn" in h or "acbs" in h:
            return "Espressif"
        if "doorbell" in h:
            return "Xiaomi"
        return "WiFi Client"

    def _refresh(self, force: bool = False):
        now = time.time()
        if not force and (now - self._cache_ts) < 1.0:
            return
        try:
            ov = self._rpc_get("overview")
        except Exception as e:
            print(f"[LiveGoBackend] overview fetch failed: {e}", flush=True)
            return
        self._cache_ts = now
        self._lan_ip = ov.get("lan_ip") or self._lan_ip

        raw_wlans = ov.get("wlans") or []
        raw_clients = ov.get("clients") or []
        raw_devices = ov.get("devices") or []

        wlans = []
        for idx, w in enumerate(raw_wlans):
            band = w.get("band", "both")
            wlan_bands = ["2g", "5g"] if band == "both" else ([band] if band in ("2g", "5g") else ["2g", "5g"])
            wlans.append({
                "_id": f"67000000000000000000000{w.get('id', idx + 1)}",
                "site_id": self.site_id,
                "name": w.get("ssid", f"WLAN-{idx+1}"),
                "enabled": bool(w.get("enabled", True)),
                "security": "wpapsk",
                "wpa_mode": "wpa2",
                "wpa_enc": "ccmp",
                "wpa3_support": bool(w.get("wpa3", False)),
                "wpa3_transition": bool(w.get("wpa3", False)),
                "hide_ssid": bool(w.get("hidden", False)),
                "is_guest": False,
                "wlan_band": band,
                "wlan_bands": wlan_bands,
            })

        clients = []
        ap_client_counts = {}
        ap_radio_counts = {}
        for idx, c in enumerate(raw_clients):
            mac = str(c.get("mac", "")).lower()
            ap_mac = str(c.get("ap_mac", "")).lower()
            band = str(c.get("band", "2.4 GHz"))
            radio = "na" if "5" in band else "ng"
            proto_raw = str(c.get("proto", ""))
            proto = "ax" if "6" in proto_raw else ("ac" if "5" in proto_raw else "ng")
            sig = int(c.get("signal") or -55)
            host = c.get("hostname") or ""
            alias = c.get("alias") or ""
            display = alias or host or mac
            oui = self._guess_oui(mac, display)
            tx_b = int(c.get("tx_bytes") or 0)
            rx_b = int(c.get("rx_bytes") or 0)
            tx_kbps = int(float(c.get("tx_rate_mbps") or 0) * 1000)
            rx_kbps = int(float(c.get("rx_rate_mbps") or 0) * 1000)
            ch = int(c.get("channel") or (36 if radio == "na" else 6))
            essid = c.get("essid") or ""
            ap_name = c.get("ap_name") or ap_mac

            ap_client_counts[ap_mac] = ap_client_counts.get(ap_mac, 0) + 1
            ap_radio_counts[(ap_mac, radio)] = ap_radio_counts.get((ap_mac, radio), 0) + 1

            clients.append({
                "_id": f"6900000000000000000000{idx:02x}",
                "id": f"6900000000000000000000{idx:02x}",
                "user_id": f"6900000000000000000000{idx:02x}",
                "site_id": self.site_id,
                "mac": mac,
                "ip": c.get("ip") or "",
                "hostname": host,
                "name": display,
                "display_name": display,
                "oui": oui,
                "vendor": oui,
                "status": "online",
                "type": "WIRELESS",
                "is_wired": False,
                "is_guest": False,
                "ap_mac": ap_mac,
                "uplink_mac": ap_mac,
                "uplink_device_name": ap_name,
                "uplink": {"mac": ap_mac, "name": ap_name},
                "essid": essid,
                "radio": radio,
                "radio_name": "wifi1" if radio == "na" else "wifi0",
                "radio_proto": proto,
                "channel": ch,
                "signal": sig,
                "rssi": max(0, sig + 95),
                "noise": -95,
                "satisfaction": 99 if sig > -60 else (92 if sig > -72 else 82),
                "wifi_experience_score": 99 if sig > -60 else (92 if sig > -72 else 82),
                "wifi_tx_retries_percentage": 1.8,
                "tx_rate": tx_kbps,
                "rx_rate": rx_kbps,
                "tx_bytes": tx_b,
                "rx_bytes": rx_b,
                "usage_bytes": tx_b + rx_b,
                "tx_bytes-r": max(1024, tx_kbps * 12),
                "rx_bytes-r": max(1024, rx_kbps * 12),
                "uptime": int(c.get("uptime") or 0),
                "last_seen": int(now),
                "first_seen": int(now) - int(c.get("uptime") or 0),
                "network": "Default",
                "network_name": "Default",
                "network_id": self.site_id,
                "network_members_group_ids": [],
                "fingerprint": {
                    "computed_dev_id": 4970,
                    "dev_id": 4970,
                    "dev_id_override": 0,
                    "has_override": False,
                },
            })

        devices = []
        for idx, d in enumerate(raw_devices):
            mac = str(d.get("mac", "")).lower()
            adopted = bool(d.get("adopted", False))
            online = bool(d.get("online", False))
            state = 1 if (adopted and online) else (2 if not adopted else 0)
            family = d.get("family") or "uap"
            dev_type = "usw" if family == "usw" else "uap"
            ch2, ch5 = self._parse_channels(d.get("channels"))
            sysid_hex = str(d.get("sysid_hex") or "0xa651")
            try:
                sysid = int(sysid_hex, 16)
            except Exception:
                sysid = 0xa651
            n_sta = ap_client_counts.get(mac, int(d.get("client_count") or 0))
            n_ng = ap_radio_counts.get((mac, "ng"), 0)
            n_na = ap_radio_counts.get((mac, "na"), 0)
            cpu = str(d.get("cpu") or "0.0")
            mem = str(d.get("mem") or "0.0")
            uptime = int(d.get("uptime") or 0)
            tx_total = sum(c["tx_bytes"] for c in clients if c["ap_mac"] == mac)
            rx_total = sum(c["rx_bytes"] for c in clients if c["ap_mac"] == mac)

            vap_table = []
            for w in wlans:
                if not w["enabled"]:
                    continue
                if "2g" in w["wlan_bands"]:
                    vap_table.append({
                        "essid": w["name"],
                        "radio": "ng",
                        "radio_name": "wifi0",
                        "channel": ch2,
                        "up": state == 1,
                        "is_guest": False,
                        "num_sta": sum(1 for c in clients if c["ap_mac"] == mac and c["essid"] == w["name"] and c["radio"] == "ng"),
                    })
                if "5g" in w["wlan_bands"]:
                    vap_table.append({
                        "essid": w["name"],
                        "radio": "na",
                        "radio_name": "wifi1",
                        "channel": ch5,
                        "up": state == 1,
                        "is_guest": False,
                        "num_sta": sum(1 for c in clients if c["ap_mac"] == mac and c["essid"] == w["name"] and c["radio"] == "na"),
                    })

            dev_obj = {
                "_id": f"6800000000000000000000{idx:02x}",
                "site_id": self.site_id,
                "mac": mac,
                "name": d.get("name") or d.get("model_display") or mac,
                "model": d.get("model") or "U6M",
                "type": dev_type,
                "device_type": dev_type,
                "product_line": "NETWORK",
                "is_access_point": dev_type == "uap",
                "sysid": sysid,
                "ip": d.get("ip") or "",
                "version": d.get("version") or "",
                "adopted": adopted,
                "state": state,
                "default": not adopted,
                "uptime": uptime,
                "last_seen": int(d.get("last_seen") or now),
                "cfgversion": d.get("cfgversion") or "",
                "locating": bool(d.get("locating", False)),
                "led_override": "on" if d.get("led_enabled") else "off",
                "led_override_color": d.get("led_color") or "#0069d6",
                "led_override_color_brightness": int(d.get("led_brightness") or 80),
                "satisfaction": 99 if state == 1 else -1,
                "system-stats": {"cpu": cpu, "mem": mem, "uptime": str(uptime)},
                "num_sta": n_sta,
                "user-num_sta": n_sta,
                "guest-num_sta": 0,
                "tx_bytes": tx_total,
                "rx_bytes": rx_total,
                "tx_bytes-r": sum(c["tx_bytes-r"] for c in clients if c["ap_mac"] == mac),
                "rx_bytes-r": sum(c["rx_bytes-r"] for c in clients if c["ap_mac"] == mac),
                "uplink": {
                    "type": "wire",
                    "up": state == 1,
                    "speed": 1000,
                    "full_duplex": True,
                    "uplink_mac": "",
                    "uplink_device_name": "OpenWrt",
                    "uplink_remote_port": 1,
                },
            }
            if dev_type == "uap":
                dev_obj["radio_table"] = [
                    {"radio": "ng", "name": "wifi0", "channel": ch2, "ht": 20, "tx_power_mode": "auto", "tx_power": 17, "max_txpower": 22, "min_txpower": 6, "nss": 2, "radio_caps": 16, "is_11ac": False, "has_dfs": False, "current_antenna_gain": 3},
                    {"radio": "na", "name": "wifi1", "channel": ch5, "ht": 80, "tx_power_mode": "auto", "tx_power": 23, "max_txpower": 26, "min_txpower": 6, "nss": 4, "radio_caps": 67108864, "is_11ac": True, "has_dfs": True, "current_antenna_gain": 5},
                ]
                dev_obj["radio_table_stats"] = [
                    {"radio": "ng", "name": "wifi0", "state": "RUN", "channel": ch2, "bw": 20, "cu_total": 18, "cu_self_rx": 4, "cu_self_tx": 6, "tx_retries": 2, "tx_power": 17, "num_sta": n_ng, "user-num_sta": n_ng, "guest-num_sta": 0, "satisfaction": 98},
                    {"radio": "na", "name": "wifi1", "state": "RUN", "channel": ch5, "bw": 80, "cu_total": 8,  "cu_self_rx": 1, "cu_self_tx": 2, "tx_retries": 1, "tx_power": 23, "num_sta": n_na, "user-num_sta": n_na, "guest-num_sta": 0, "satisfaction": 99},
                ]
                dev_obj["vap_table"] = vap_table
            else:
                dev_obj["port_table"] = d.get("ports") or []
            devices.append(dev_obj)

        self._devices = devices
        self._clients = clients
        self._wlans = wlans

    @property
    def devices(self):
        self._refresh()
        return self._devices

    @property
    def clients(self):
        self._refresh()
        return self._clients

    @property
    def wlans(self):
        self._refresh()
        return self._wlans

    def health(self):
        devs = self.devices
        clis = self.clients
        aps = [d for d in devs if d["type"] == "uap"]
        sws = [d for d in devs if d["type"] == "usw"]
        return [
            {
                "subsystem": "wlan",
                "status": "ok",
                "num_user": len(clis),
                "num_guest": 0,
                "num_iot": sum(1 for c in clis if "iot" in (c.get("essid") or "").lower()),
                "tx_bytes-r": sum(c.get("tx_bytes-r", 0) for c in clis),
                "rx_bytes-r": sum(c.get("rx_bytes-r", 0) for c in clis),
                "num_ap": len(aps),
                "num_adopted": sum(1 for d in aps if d["adopted"]),
                "num_disabled": 0,
                "num_disconnected": sum(1 for d in aps if d["state"] == 0),
                "num_pending": sum(1 for d in aps if not d["adopted"]),
            },
            {
                "subsystem": "lan",
                "status": "ok",
                "lan_ip": self._lan_ip,
                "num_user": 0,
                "num_guest": 0,
                "num_sw": len(sws),
                "num_adopted": sum(1 for d in sws if d["adopted"]),
                "num_disconnected": sum(1 for d in sws if d["state"] == 0),
                "num_pending": sum(1 for d in sws if not d["adopted"]),
                "tx_bytes-r": 0,
                "rx_bytes-r": 0,
            },
            {"subsystem": "wan", "status": "ok", "num_gw": 0, "num_adopted": 0, "num_disconnected": 0, "num_pending": 0},
            {"subsystem": "www", "status": "ok"},
            {"subsystem": "vpn", "status": "unknown"},
        ]

    def hourly_report(self):
        now_ms = int(time.time()) * 1000
        n = len(self.clients)
        return [
            {
                "time": now_ms - (23 - h) * 3600 * 1000,
                "num_sta": n,
                "wlan_bytes": sum(c["usage_bytes"] for c in self.clients) // 24,
                "lan-tx_bytes": 0,
                "lan-rx_bytes": 0,
                "tx_retries": 2,
                "wlan-num_sta": n,
                "lan-num_sta": 0,
            }
            for h in range(24)
        ]

    def handle_cmd(self, mgr: str, body: dict):
        cmd = body.get("cmd", "")
        mac = str(body.get("mac", "")).lower()
        try:
            if mgr == "devmgr":
                if cmd == "set-locate":
                    self._rpc_post("device_command", {"mac": mac, "cmd": "locate"})
                elif cmd == "unset-locate":
                    self._rpc_post("device_command", {"mac": mac, "cmd": "unlocate"})
                elif cmd == "restart":
                    self._rpc_post("device_command", {"mac": mac, "cmd": "reboot"})
                elif cmd == "adopt":
                    self._rpc_post("adopt_device", {"mac": mac})
            elif mgr == "stamgr" and cmd == "kick-sta":
                ap_mac = next((c["ap_mac"] for c in self.clients if c["mac"] == mac), "")
                if ap_mac:
                    self._rpc_post("device_command", {"mac": ap_mac, "cmd": "kick-sta", "sta_mac": mac})
            self._refresh(force=True)
        except Exception as e:
            print(f"[LiveGoBackend] cmd {mgr}/{cmd} failed: {e}", flush=True)
        return {"meta": {"rc": "ok"}, "data": []}


BACKEND = DemoBackend()
FIX_SYSTEM = load_fixture("api_system.json", {})
FIX_WS_SYSTEM = load_fixture("ws_system.json", None)
for grp in ("apps", "controllers"):
    for item in FIX_SYSTEM.get("apps", {}).get(grp, []):
        if "uiCdn" in item:
            item["uiCdn"] = ""
FIX_USER = load_fixture("api_users_self.json", {"unique_id": "admin", "username": "admin", "full_name": "admin"})
FIX_NET_SELF = load_fixture("net_self.json", {"meta": {"rc": "ok"}, "data": []})
FIX_SITES = load_fixture("net_sites.json", {"meta": {"rc": "ok"}, "data": []})
FIX_SYSINFO = load_fixture("net_sysinfo.json", {"meta": {"rc": "ok"}, "data": []})
FIX_SETTING = load_fixture("net_setting.json", {"meta": {"rc": "ok"}, "data": []})
FIX_NETCONF = load_fixture("net_networkconf.json", {"meta": {"rc": "ok"}, "data": []})
FIX_USERGRP = load_fixture("net_usergroup.json", {"meta": {"rc": "ok"}, "data": []})
FIX_APGRPS = load_fixture("net_apgroups.json", [])
FIX_WLANGRP = load_fixture("net_wlangroup.json", {"meta": {"rc": "ok"}, "data": []})
FIX_NET_V2_INFO = load_fixture("net_v2_info.json", {})
FIX_USERS_SELF = load_fixture("users_v2_self.json", {})
FIX_USERS_INFO = load_fixture("users_v2_info.json", {})
FIX_USERS_ADMINS = load_fixture("users_v2_admins.json", {})
FIX_FW_UPDATE = load_fixture("api_firmware_update.json", {})
FIX_V2_AGG_DASH = load_fixture("net_v2_agg_dash.json", {})
FIX_V2_FEATURES = load_fixture("net_v2_features.json", {})
FIX_GET_SETTING = load_fixture("net_get_setting.json", {"meta": {"rc": "ok"}, "data": []})
FIX_V2_SETUP_EVT = load_fixture("net_v2_setup_evt.json", {})
FIX_V2_FP0 = load_fixture("net_v2_fp0.json", {})
FIX_V2_FP1 = load_fixture("net_v2_fp1.json", {})
FIX_CURRENT_CHANNEL = load_fixture("net_current_channel.json", {"meta": {"rc": "ok"}, "data": []})
FIX_MODEL_U6M = load_fixture("net_v2_model_U6M.json", {})

# Populate Dashboard counts with our 5 Switches, 20 APs, 15 Clients (supports both 10.6 and 11.1 schemas).
if isinstance(FIX_V2_AGG_DASH, dict):
    aps = [d for d in BACKEND.devices if d["type"] == "uap"]
    sws = [d for d in BACKEND.devices if d["type"] == "usw"]
    if isinstance(FIX_V2_AGG_DASH.get("device_client_count"), dict):
        FIX_V2_AGG_DASH["device_client_count"]["ap_count"] = len(aps)
        FIX_V2_AGG_DASH["device_client_count"]["switch_count"] = len(sws)
        FIX_V2_AGG_DASH["device_client_count"]["client_count"] = len(BACKEND.clients)
        FIX_V2_AGG_DASH["device_client_count"]["gateway_count"] = 0
    ct = FIX_V2_AGG_DASH.get("connectivity_status", {}).get("connection_types", [])
    for item in ct:
        if item.get("type") == "wired":
            item["total_count"] = len(sws)
        elif item.get("type") == "wireless":
            item["total_count"] = len(aps)
        elif item.get("type") == "client":
            item["total_count"] = len(BACKEND.clients)
    FIX_V2_AGG_DASH["wifi_connectivity"] = {
        "association_failures": 0,
        "authentication_failures": 0,
        "dhcp_failures": 0,
        "dns_failures": 0,
        "success_percentage": 99.4,
        "total_attempts": 1840,
        "total_failures": 11,
    }

STREAMLINE_SNIPPET = r"""<style id="su-streamline-css">
  /* 1. Remove Admins and Integrations (keep AirView!) and collapse their <li> wrappers so zero placeholder gap remains */
  [data-testid="navigation-admins"],
  [data-testid="navigation-integrations"],
  a[href*="/admins"],
  a[href*="/integrations"],
  li:has(> [data-testid="navigation-admins"]),
  li:has(> [data-testid="navigation-integrations"]),
  li:has(> a[href*="/admins"]),
  li:has(> a[href*="/integrations"]),
  /* 2. Remove Internet, VPN, CyberSecure from Settings sidebar */
  li[data-testid="internet"],
  li[data-testid="vpn"],
  li[data-testid="cybersecure"],
  /* 3. UniFi OS Server section: keep Control Plane only, remove Updates & Identity */
  li[data-testid="updates"],
  li[data-testid="identity"],
  /* 4. Remove Network & UniFi OS version labels and their wrapper <li> */
  [data-testid="network-version"],
  [data-testid="dashboard-network-version"],
  [data-testid="dashboard-unifi-os-version"],
  [data-testid="unifi-os-version"],
  [data-testid="uos-version"],
  li:has(> [data-testid="network-version"]),
  /* 5. Remove Dashboard UOS Server hero icon + title block */
  div:has(> button > img[alt="UOSSERVER"]),
  /* 6. Collapse any wrapper <li> whose child was hidden */
  li:has(> [data-su-hidden="1"]:only-child),
  [data-su-hidden="1"] {
    display: none !important;
  }
</style>
<script id="su-streamline-js">
(function() {
  const ORIGIN = window.location.origin;

  function isExternalHref(href) {
    if (!href) return false;
    const h = href.trim();
    if (!h || h.startsWith('#') || h.startsWith('javascript:') || h.startsWith('/')) return false;
    try {
      const u = new URL(h, ORIGIN);
      return (u.protocol === 'http:' || u.protocol === 'https:' || u.protocol === 'mailto:') && u.origin !== ORIGIN;
    } catch (_) {
      return false;
    }
  }

  // Block any programmatic window.open() to external URLs
  const _origOpen = window.open;
  window.open = function(url, target, features) {
    if (url && isExternalHref(String(url))) {
      return null;
    }
    return _origOpen ? _origOpen.apply(this, arguments) : null;
  };

  // Block clicks on any external links in capture phase
  document.addEventListener('click', function(e) {
    const a = e.target && e.target.closest ? e.target.closest('a[href]') : null;
    if (a && isExternalHref(a.getAttribute('href'))) {
      e.preventDefault();
      e.stopImmediatePropagation();
    }
  }, true);

  const BLOCKED_ROUTES = [
    { prefix: '/network/default/admins', to: '/network/default/dashboard' },
    { prefix: '/network/default/integrations', to: '/network/default/dashboard' },
    { prefix: '/network/default/settings/internet', to: '/network/default/settings/wifi' },
    { prefix: '/network/default/settings/vpn', to: '/network/default/settings/wifi' },
    { prefix: '/network/default/settings/cybersecure/cybersecure', to: '/network/default/settings/wifi' },
    { prefix: '/network/default/settings/updates', to: '/network/default/settings/control-plane' },
    { prefix: '/network/default/settings/identity', to: '/network/default/settings/control-plane' },
  ];

  function checkRoute() {
    const p = window.location.pathname;
    for (const r of BLOCKED_ROUTES) {
      if (p === r.prefix || p.startsWith(r.prefix + '/')) {
        window.history.replaceState({}, '', r.to);
        window.dispatchEvent(new PopStateEvent('popstate'));
        return;
      }
    }
  }

  function hide(el) {
    if (el && el.getAttribute('data-su-hidden') !== '1') {
      el.setAttribute('data-su-hidden', '1');
    }
  }

  function applyStreamline() {
    checkRoute();

    // 1. Hide all external links (and parent <li> if it only wraps that link)
    document.querySelectorAll('a[href]').forEach(function(a) {
      if (isExternalHref(a.getAttribute('href'))) {
        hide(a);
        const li = a.closest('li');
        if (li && li.querySelectorAll('a:not([data-su-hidden="1"])').length === 0 && (li.innerText || '').trim() === (a.innerText || '').trim()) {
          hide(li);
        }
      }
    });

    // 2. Hide all Support Ticket links/buttons & Adoption Instructions (and stray adjacent vertical divider)
    document.querySelectorAll('button, a, li').forEach(function(el) {
      if (el.getAttribute('data-su-hidden') === '1') return;
      const t = (el.innerText || '').trim();
      if (/^(Submit Support Ticket|Support Ticket|Get Support|Adoption Instructions)$/i.test(t)) {
        hide(el);
        if (/^Adoption Instructions$/i.test(t) && el.nextElementSibling) {
          const sib = el.nextElementSibling;
          if (!(sib.innerText || '').trim() && sib.getBoundingClientRect().width <= 8) {
            hide(sib);
          }
        }
        const li = el.closest('li');
        if (li && /^(Submit Support Ticket|Support Ticket|Get Support)$/i.test((li.innerText || '').trim())) {
          hide(li);
        }
      }
    });

    // 2b. Hide Dashboard UOS Server hero block (icon + "UOS Server" title)
    const dash = document.querySelector('[data-testid="network-dashboard"]');
    if (dash) {
      dash.querySelectorAll('img[alt="UOSSERVER"]').forEach(function(img) {
        let box = img.parentElement;
        while (box && box !== dash && (box.innerText || '').trim() !== 'UOS Server') {
          box = box.parentElement;
        }
        hide(box && box !== dash ? box : img.parentElement);
      });
      dash.querySelectorAll('div, span').forEach(function(el) {
        if (el.getAttribute('data-su-hidden') === '1') return;
        if (el.children.length > 3) return;
        if ((el.innerText || '').trim() === 'UOS Server') {
          hide(el);
        }
      });
    }

    // 3. Hide Network & UniFi OS version strings everywhere (e.g. "Network 11.1.61", "UniFi OS 6.0.24")
    document.querySelectorAll('span, div, li, p').forEach(function(el) {
      if (el.getAttribute('data-su-hidden') === '1') return;
      if (el.children.length > 2) return;
      const t = (el.innerText || '').replace(/\u00a0/g, ' ').trim();
      if (/^(Network|UniFi\s+OS|UOS\s+Server)\s+v?\d+\.\d+(\.\d+)?$/i.test(t)) {
        hide(el);
      }
    });

    // 4. Inject SNMP nav item right after System in Settings sidebar
    const sysItem = document.querySelector('li[data-testid="system"]');
    if (sysItem && sysItem.parentElement && !document.querySelector('li[data-testid="su-snmp"]')) {
      const snmpItem = sysItem.cloneNode(true);
      snmpItem.setAttribute('data-testid', 'su-snmp');
      snmpItem.removeAttribute('data-su-hidden');
      const onSnmp = window.location.pathname.includes('/settings/cybersecure/traffic-logging');
      snmpItem.className = snmpItem.className.replace(/\bis-active__\S+/g, '').trim();
      if (onSnmp) {
        snmpItem.style.fontWeight = '600';
      }
      const walker = document.createTreeWalker(snmpItem, NodeFilter.SHOW_TEXT);
      let replaced = false;
      let node;
      while ((node = walker.nextNode())) {
        if (node.nodeValue && node.nodeValue.trim()) {
          node.nodeValue = replaced ? '' : 'SNMP';
          replaced = true;
        }
      }
      snmpItem.addEventListener('click', function(ev) {
        ev.preventDefault();
        ev.stopPropagation();
        const target = '/network/default/settings/cybersecure/traffic-logging';
        if (window.location.pathname !== target) {
          window.history.pushState({}, '', target);
          window.dispatchEvent(new PopStateEvent('popstate'));
        }
      });
      sysItem.parentElement.insertBefore(snmpItem, sysItem.nextSibling);
    }

    // 5. On the SNMP route (/settings/cybersecure/traffic-logging), hide CyberSecure Threat Management sub-tab
    if (window.location.pathname.includes('/settings/cybersecure/traffic-logging')) {
      document.querySelectorAll('a[href*="/settings/cybersecure/cybersecure"]').forEach(function(a) {
        hide(a);
        const parent = a.parentElement;
        if (parent && parent.querySelector('a[href*="/settings/cybersecure/traffic-logging"]')) {
          hide(parent);
        }
      });
    }
  }

  let scheduled = false;
  function scheduleApply() {
    if (scheduled) return;
    scheduled = true;
    setTimeout(function() {
      scheduled = false;
      try { applyStreamline(); } catch (_) {}
    }, 40);
  }

  const mo = new MutationObserver(scheduleApply);
  function startObserve() {
    if (document.documentElement) {
      mo.observe(document.documentElement, { childList: true, subtree: true });
    }
    scheduleApply();
  }
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', startObserve);
  } else {
    startObserve();
  }
  setInterval(scheduleApply, 1000);
  window.addEventListener('popstate', scheduleApply);
  const _push = history.pushState;
  history.pushState = function() {
    const r = _push.apply(this, arguments);
    scheduleApply();
    return r;
  };
  const _replace = history.replaceState;
  history.replaceState = function() {
    const r = _replace.apply(this, arguments);
    scheduleApply();
    return r;
  };
})();
</script>"""

# Update site device count in fixture
if isinstance(FIX_SITES, dict) and FIX_SITES.get("data"):
    FIX_SITES["data"][0]["device_count"] = len(BACKEND.devices)


class FactoryHandler(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        p = urlparse(self.path).path
        code = str(args[1]) if len(args) > 1 else "?"
        if not p.endswith((".png", ".svg", ".woff2", ".ico")) or not code.startswith("2"):
            print(f"[{self.command}] {code} {self.path}", flush=True)

    def _send_json(self, obj, code=200):
        raw = json.dumps(obj).encode("utf-8")
        self.send_response(code)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(raw)))
        self.send_header("Cache-Control", "no-cache")
        self.send_header("X-Csrf-Token", "local-offline-demo-token")
        self.end_headers()
        self.wfile.write(raw)

    def _send_file(self, path: Path, inject_manifest=False):
        if not path.is_file():
            self.send_error(404)
            return
        data = path.read_bytes()
        if inject_manifest:
            text = data.decode("utf-8", errors="replace").replace(
                "<script defer", MANIFEST_SCRIPT + STREAMLINE_SNIPPET + "<script defer", 1
            )
            data = text.encode("utf-8")
        ctype, _ = mimetypes.guess_type(str(path))
        if path.suffix == ".woff2":
            ctype = "font/woff2"
        elif path.suffix == ".svg":
            ctype = "image/svg+xml"
        elif not ctype:
            ctype = "application/octet-stream"
        self.send_response(200)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def _read_json_body(self):
        try:
            ln = int(self.headers.get("Content-Length", "0"))
            if ln > 0:
                return json.loads(self.rfile.read(ln).decode("utf-8"))
        except Exception:
            pass
        return {}

    def _send_ws_text(self, text: str):
        payload = text.encode("utf-8")
        n = len(payload)
        if n < 126:
            hdr = bytes([0x81, n])
        elif n < 65536:
            hdr = struct.pack("!BBH", 0x81, 126, n)
        else:
            hdr = struct.pack("!BBQ", 0x81, 127, n)
        self.connection.sendall(hdr + payload)

    def _handle_websocket(self, path: str):
        key = self.headers.get("Sec-WebSocket-Key")
        if not key:
            self.send_response(400)
            self.end_headers()
            return
        accept = base64.b64encode(
            hashlib.sha1((key.strip() + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11").encode("ascii")).digest()
        ).decode("ascii")
        self.send_response(101, "Switching Protocols")
        self.send_header("Upgrade", "websocket")
        self.send_header("Connection", "Upgrade")
        self.send_header("Sec-WebSocket-Accept", accept)
        self.end_headers()
        if path == "/api/ws/system" and FIX_WS_SYSTEM is not None:
            try:
                self._send_ws_text(json.dumps(FIX_WS_SYSTEM))
            except Exception:
                return
        # Keep connection open quietly until client disconnects.
        try:
            self.connection.settimeout(60.0)
            while True:
                chunk = self.connection.recv(1024)
                if not chunk:
                    break
        except Exception:
            pass

    def do_GET(self):
        path = urlparse(self.path).path
        if str(self.headers.get("Upgrade", "")).lower() == "websocket":
            self._handle_websocket(path)
            return

        if path == "/offline-blocked":
            self._send_json({})
            return
        if path == "/fingerprint/ui/public.json":
            self._send_json({"devices": []})
            return
        if path.startswith("/fingerprint/"):
            self._send_json({})
            return

        # Console icon images
        if path in ("/assets/images/1024.png", "/assets/images/64.png", "/assets/images/48.png"):
            self._send_file(UOS_ICON)
            return

        # UniFi OS Core APIs + direct Network /api/ aliases
        if path == "/api/system":
            self._send_json(FIX_SYSTEM)
            return
        if path == "/api/users/self":
            self._send_json(FIX_USER)
            return
        if path in ("/api/auth/status", "/api/auth/verify"):
            self._send_json(FIX_USER)
            return
        if path == "/api/firmware/update":
            self._send_json(FIX_FW_UPDATE)
            return
        if path == "/proxy/users/api/v2/user/self":
            self._send_json(FIX_USERS_SELF)
            return
        if path == "/proxy/users/api/v2/info":
            self._send_json(FIX_USERS_INFO)
            return
        if path.startswith("/proxy/users/api/v2/users/admin"):
            self._send_json(FIX_USERS_ADMINS)
            return
        if path == "/proxy/network/v2/api/info":
            self._send_json(FIX_NET_V2_INFO)
            return
        if path.startswith("/api/s/") or path in ("/api/self", "/api/self/sites"):
            path = "/proxy/network" + path
        elif path.startswith("/v2/api/"):
            path = "/proxy/network" + path
        elif path.startswith("/api/"):
            self._send_json({})
            return

        # UniFi Network static app-unifi assets
        if path.startswith("/app-assets/network/"):
            rel = path[len("/app-assets/network/"):]
            self._send_file(NETWORK_DIR / rel)
            return
        if path.startswith("/proxy/network/app-unifi/"):
            rel = path[len("/proxy/network/app-unifi/"):]
            self._send_file(NETWORK_DIR / rel)
            return
        if path.startswith("/app-unifi/"):
            rel = path[len("/app-unifi/"):]
            self._send_file(NETWORK_DIR / rel)
            return
        if path.startswith("/manage/"):
            rel = path[len("/manage/"):]
            p = NETWORK_DIR / rel
            if p.is_file():
                self._send_file(p)
                return
            self._send_file(NETWORK_DIR / "index.html")
            return

        # UniFi Network APIs
        if path == "/proxy/network/api/self":
            self._send_json(FIX_NET_SELF)
            return
        if path == "/proxy/network/api/self/sites":
            self._send_json(FIX_SITES)
            return
        if path == "/proxy/network/api/s/default/stat/sysinfo":
            self._send_json(FIX_SYSINFO)
            return
        if path == "/proxy/network/api/s/default/stat/health":
            self._send_json({"meta": {"rc": "ok"}, "data": BACKEND.health()})
            return
        if path in ("/proxy/network/api/s/default/stat/device", "/proxy/network/api/s/default/stat/device-basic"):
            self._send_json({"meta": {"rc": "ok"}, "data": BACKEND.devices})
            return
        if path == "/proxy/network/v2/api/site/default/device":
            self._send_json({"network_devices": BACKEND.devices, "unmanaged_devices": []})
            return
        if path == "/proxy/network/api/s/default/stat/sta":
            self._send_json({"meta": {"rc": "ok"}, "data": BACKEND.clients})
            return
        if path == "/proxy/network/v2/api/site/default/clients/active":
            self._send_json(BACKEND.clients)
            return
        if path == "/proxy/network/api/s/default/rest/wlanconf":
            self._send_json({"meta": {"rc": "ok"}, "data": BACKEND.wlans})
            return
        if path in ("/proxy/network/api/s/default/rest/setting", "/proxy/network/api/s/default/get/setting"):
            self._send_json(FIX_GET_SETTING if FIX_GET_SETTING.get("data") else FIX_SETTING)
            return
        if path == "/proxy/network/v2/api/fingerprint_devices/0":
            self._send_json(FIX_V2_FP0)
            return
        if path == "/proxy/network/v2/api/fingerprint_devices/1":
            self._send_json(FIX_V2_FP1)
            return
        if path == "/proxy/network/v2/api/site/default/wlan/enriched-configuration":
            enriched = [
                {
                    "configuration": w,
                    "details": {
                        "broadcasting_aps_count": sum(1 for d in BACKEND.devices if d["type"] == "uap" and d["state"] == 1),
                        "clients_count": sum(1 for c in BACKEND.clients if c["essid"] == w["name"]),
                        "creation_timestamp": int(time.time()) - 86400 * 30,
                    },
                    "statistics": {
                        "current_client_count": sum(1 for c in BACKEND.clients if c["essid"] == w["name"]),
                    },
                }
                for w in BACKEND.wlans
            ]
            self._send_json(enriched)
            return
        if path == "/proxy/network/api/s/default/stat/current-channel":
            self._send_json(FIX_CURRENT_CHANNEL)
            return
        if path == "/proxy/network/v2/api/site/default/models":
            self._send_json({"model_list": [FIX_MODEL_U6M] if FIX_MODEL_U6M else []})
            return
        if path.startswith("/proxy/network/v2/api/site/default/models/"):
            self._send_json(FIX_MODEL_U6M if FIX_MODEL_U6M else {})
            return
        if path == "/proxy/network/v2/api/site/default/wifi-stats/radios":
            stats = {}
            clis = BACKEND.clients
            for d in BACKEND.devices:
                if d.get("type") != "uap":
                    continue
                mac = d["mac"]
                d_stats = {}
                for rs in d.get("radio_table_stats") or []:
                    rname = rs["name"]
                    rc = [c for c in clis if c["ap_mac"] == mac and c.get("radio_name") == rname]
                    avg_sig = int(sum(c["signal"] for c in rc) / len(rc)) if rc else -65
                    d_stats[rname] = {
                        "bytes": sum(c.get("usage_bytes", 0) for c in rc),
                        "tx_retries_percentage": 1.8 if rc else 0.0,
                        "client_signal_avg": avg_sig,
                        "interference_avg": rs.get("cu_total", 10),
                    }
                stats[mac] = d_stats
            self._send_json(stats)
            return
        if path == "/proxy/network/v2/api/site/default/topology/snapshot/live":
            vertices = []
            edges = []
            for d in BACKEND.devices:
                vertices.append({
                    "mac": d["mac"],
                    "name": d["name"],
                    "model": d["model"],
                    "type": "DEVICE",
                    "device_type": d["type"],
                    "state": d["state"],
                    "adopted": d["adopted"],
                    "ip": d["ip"],
                    "version": d["version"],
                })
                up = d.get("uplink") or {}
                if up.get("uplink_mac") and any(x["mac"] == up["uplink_mac"] for x in BACKEND.devices):
                    edges.append({
                        "uplink_mac": up["uplink_mac"],
                        "downlink_mac": d["mac"],
                        "uplink_port_number": up.get("uplink_remote_port", 1),
                        "downlink_port_number": 1,
                        "type": "WIRED",
                        "speed_mbps": up.get("speed", 1000),
                        "full_duplex": True,
                    })
            for c in BACKEND.clients:
                vertices.append({
                    "mac": c["mac"],
                    "name": c["name"],
                    "type": "CLIENT",
                    "client_type": "WIRELESS",
                    "ip": c["ip"],
                    "oui": c["oui"],
                    "essid": c["essid"],
                    "channel": c["channel"],
                    "signal": c["signal"],
                })
                edges.append({
                    "uplink_mac": c["ap_mac"],
                    "downlink_mac": c["mac"],
                    "type": "WIRELESS",
                    "essid": c["essid"],
                    "channel": c["channel"],
                    "signal": c["signal"],
                })
            self._send_json({
                "default_lan_network_id": BACKEND.site_id,
                "vertices": vertices,
                "edges": edges,
                "isp_data": {"assigned_wans": [], "has_isp": False},
                "mclag_data": [],
                "site_settings": {"stp_version": "rstp", "switch_exclusions": []},
                "usw_wan_devices": [],
            })
            return
        if path == "/proxy/network/v2/api/site/default/aggregated-dashboard":
            dash = json.loads(json.dumps(FIX_V2_AGG_DASH)) if isinstance(FIX_V2_AGG_DASH, dict) else {}
            devs = BACKEND.devices
            clis = BACKEND.clients
            aps = [d for d in devs if d["type"] == "uap"]
            sws = [d for d in devs if d["type"] == "usw"]
            now_ms = int(time.time()) * 1000
            if isinstance(dash.get("dashboard_meta"), dict):
                dash["dashboard_meta"]["end_timestamp"] = now_ms
                dash["dashboard_meta"]["start_timestamp"] = now_ms - 86400 * 1000
            dash["device_client_count"] = {
                "ap_count": len(aps),
                "switch_count": len(sws),
                "client_count": len(clis),
                "gateway_count": 0,
            }
            if hasattr(BACKEND, "_lan_ip"):
                dash["server_ip"] = BACKEND._lan_ip
            # Populate wifi_activity, most_active_aps_clients, wifi_tx_retries, wifi_connectivity with 11.1.61 schemas
            if aps:
                total_tx = sum(c.get("tx_bytes", 0) for c in clis)
                total_rx = sum(c.get("rx_bytes", 0) for c in clis)
                base_rx_r = max(12_000, sum(c.get("rx_bytes-r", 0) for c in clis))
                base_tx_r = max(18_000, sum(c.get("tx_bytes-r", 0) for c in clis))
                history = []
                for h in range(24):
                    ts = now_ms - (23 - h) * 3600 * 1000
                    wave = 0.65 + 0.35 * ((h * 5) % 7) / 6.0
                    history.append({
                        "timestamp": ts,
                        "tx_byte-r": int(base_tx_r * wave),
                        "rx_byte-r": int(base_rx_r * wave),
                        "num_sta": len(clis),
                        "tx_retry_percentage": round(1.2 + (h % 4) * 0.4, 1),
                    })
                dash["wifi_activity"] = {
                    "rx_bytes": total_rx,
                    "tx_bytes": total_tx,
                    "history": history,
                    "by_radio_band": {
                        "ng": {"rx_bytes": total_rx, "tx_bytes": total_tx, "history": history},
                        "na": {"rx_bytes": 0, "tx_bytes": 0, "history": []},
                    },
                }
                dash["radio_activity"] = {
                    "history": history,
                }
                sorted_aps = sorted(aps, key=lambda d: d.get("tx_bytes", 0) + d.get("rx_bytes", 0), reverse=True)
                sorted_clis = sorted(clis, key=lambda c: c.get("usage_bytes", 0), reverse=True)
                usage_by = []
                for d in sorted_aps[:5]:
                    usage_by.append({
                        "type": "ap",
                        "mac": d["mac"],
                        "ap_details": {"model": d["model"], "name": d["name"], "type": "uap"},
                        "total_bytes": max(1024, d.get("tx_bytes", 0) + d.get("rx_bytes", 0)),
                        "received_bytes": d.get("rx_bytes", 0),
                        "transmitted_bytes": d.get("tx_bytes", 0),
                        "satisfaction": 99,
                    })
                for c in sorted_clis[:5]:
                    usage_by.append({
                        "type": "client",
                        "mac": c["mac"],
                        "display_name": c["display_name"],
                        "fingerprint": c.get("fingerprint") or {},
                        "total_bytes": max(1024, c.get("usage_bytes", 0)),
                        "received_bytes": c.get("rx_bytes", 0),
                        "transmitted_bytes": c.get("tx_bytes", 0),
                        "satisfaction": c.get("satisfaction", 98),
                    })
                dash["most_active_aps_clients"] = {"usage_by": usage_by}
                dash["most_active_aps"] = {
                    "total_bytes": sum(d.get("tx_bytes", 0) + d.get("rx_bytes", 0) for d in sorted_aps),
                    "usage_by": [x for x in usage_by if x["type"] == "ap"],
                }
                dash["most_active_clients"] = {
                    "total_bytes": sum(c.get("usage_bytes", 0) for c in sorted_clis),
                    "usage_by": [x for x in usage_by if x["type"] == "client"],
                }
                dash["wifi_tx_retries"] = {
                    "total_ap_count": len(aps),
                    "categories": [
                        {"category_id": 25, "band_count": 0, "wifi_tx_retry_stats": []},
                        {"category_id": 20, "band_count": 0, "wifi_tx_retry_stats": []},
                        {"category_id": 15, "band_count": 0, "wifi_tx_retry_stats": []},
                        {"category_id": 10, "band_count": 0, "wifi_tx_retry_stats": []},
                        {"category_id": 5,  "band_count": 0, "wifi_tx_retry_stats": []},
                        {
                            "category_id": 0,
                            "band_count": len(aps) * 2,
                            "wifi_tx_retry_stats": [
                                {"radio": "ng", "ap_count": len(aps), "avg_tx_retry_percent": 1.8},
                                {"radio": "na", "ap_count": len(aps), "avg_tx_retry_percent": 0.4},
                            ],
                        },
                    ],
                }
                dash["wifi_connectivity"] = {
                    "radio_connectivity": [
                        {
                            "radio_filter": rf,
                            "attempts": {
                                "total_attempts": max(100, len(clis) * 24),
                                "failed_client_connections": 1,
                                "association_ratio": 100.0,
                                "authentication_ratio": 100.0,
                                "dhcp_ratio": 99.6,
                                "dns_ratio": 99.8,
                                "success_ratio": 99.6,
                            },
                        }
                        for rf in ("ALL", "all", "ng", "na")
                    ],
                }
            self._send_json(dash)
            return
        if path == "/proxy/network/v2/api/site/default/described-features":
            self._send_json(FIX_V2_FEATURES)
            return
        if path == "/proxy/network/v2/api/system/event/SETUP_COMPLETED/first":
            self._send_json(FIX_V2_SETUP_EVT)
            return
        if path == "/proxy/network/v2/api/stats/source":
            self._send_json("DEFAULT")
            return
        if path == "/proxy/network/api/s/default/rest/networkconf":
            self._send_json(FIX_NETCONF)
            return
        if path == "/proxy/network/api/s/default/rest/usergroup":
            self._send_json(FIX_USERGRP)
            return
        if path == "/proxy/network/api/s/default/rest/wlangroup":
            self._send_json(FIX_WLANGRP)
            return
        if path == "/proxy/network/v2/api/site/default/apgroups":
            self._send_json(FIX_APGRPS)
            return
        if path.startswith("/proxy/network/api/"):
            self._send_json({"meta": {"rc": "ok"}, "data": []})
            return
        if path.startswith("/proxy/network/v2/api/"):
            self._send_json([])
            return

        # Portal static files & SPA fallback
        if path == "/" or path == "/index.html":
            self._send_file(PORTAL_DIR / "index.html", inject_manifest=True)
            return
        p = PORTAL_DIR / path.lstrip("/")
        if p.is_file():
            self._send_file(p)
            return
        # SPA route fallback (e.g. /network/default/dashboard, /network/default/devices, /network/default/topology)
        self._send_file(PORTAL_DIR / "index.html", inject_manifest=True)

    def do_POST(self):
        path = urlparse(self.path).path
        body = self._read_json_body()

        if path.startswith("/api/s/"):
            path = "/proxy/network" + path
        elif path.startswith("/v2/api/"):
            path = "/proxy/network" + path

        if path == "/api/auth/login":
            self._send_json(FIX_USER)
            return
        if path == "/proxy/network/api/s/default/cmd/devmgr":
            self._send_json(BACKEND.handle_cmd("devmgr", body))
            return
        if path == "/proxy/network/api/s/default/cmd/stamgr":
            self._send_json(BACKEND.handle_cmd("stamgr", body))
            return
        if path.startswith("/proxy/network/api/s/default/stat/report/"):
            self._send_json({"meta": {"rc": "ok"}, "data": BACKEND.hourly_report()})
            return
        if path.startswith("/proxy/network/api/"):
            self._send_json({"meta": {"rc": "ok"}, "data": []})
            return
        if path.startswith("/proxy/network/v2/api/"):
            self._send_json({})
            return
        self._send_json({"ok": True})

    def do_PUT(self):
        self._send_json({"meta": {"rc": "ok"}, "data": []})

    def do_DELETE(self):
        self._send_json({"meta": {"rc": "ok"}, "data": []})


def main():
    global BACKEND
    ap = argparse.ArgumentParser()
    ap.add_argument("--bind", default="127.0.0.1")
    ap.add_argument("--port", type=int, default=18082)
    ap.add_argument("--rpc-url", default="", help="Live SimpleUbiquiti Go backend RPC base URL (e.g. http://127.0.0.1:18081)")
    args = ap.parse_args()
    if args.rpc_url:
        BACKEND = LiveGoBackend(args.rpc_url)
        mode = f"LIVE Go backend ({args.rpc_url})"
    else:
        mode = "DEMO data (20 APs / 5 Switches / 15 Clients)"
    srv = ThreadingHTTPServer((args.bind, args.port), FactoryHandler)
    print(f"Serving streamlined factory UniFi OS 6.0.24 / Network 11.1.61 Web UI [{mode}] on http://{args.bind}:{args.port}/network/default/dashboard")
    srv.serve_forever()


if __name__ == "__main__":
    main()
