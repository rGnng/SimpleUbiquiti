#!/usr/bin/env python3
"""
Extract the exact factory UniFi OS Portal + UniFi Network 10.6.109 web UI
from the local UniFi OS Server OCI archive (`uosserver.tar.zst`) into
`build/factory-webui/`, stripping external CDN/font/telemetry URLs and
omitting unneeded locales to keep the bundle local and offline-safe.
"""

import argparse
import json
import os
import re
import subprocess
import sys
import tarfile
from pathlib import Path

DEFAULT_ARCHIVE = "/Applications/UniFi OS Server.app/Contents/Resources/resources/uosserver.tar.zst"
DEFAULT_OUT = Path(__file__).resolve().parent.parent.parent / "build" / "factory-webui"

PORTAL_PREFIX = "usr/share/unifi-core/app/node_modules/@ubnt/unifi-portal/dist/local/"
NETWORK_PREFIX = "usr/lib/unifi/webapps/ROOT/app-unifi/"

KEEP_LOCALES = {"en", "en_US", "zh_CN", "zh"}

EXTERNAL_URL_RE = re.compile(
    r"https?://(?:fonts\.googleapis\.com|fonts\.gstatic\.com|static\.ui\.com|"
    r"trace\.svc\.ui\.com|sso\.ui\.com|account\.ui\.com|api\.mapbox\.com|"
    r"fw-update\.ubnt\.com|fw-download\.ubnt\.com|dl\.ui\.com|"
    r"cloud\.ui\.com|unifi\.ui\.com|images\.svc\.ui\.com|"
    r"help\.ui\.com|store\.ui\.com|community\.ui\.com|design\.ui\.com|www\.ui\.com)[^\s\"'<>`)]*"
)


def stream_manifest_layer(archive_path: str) -> str:
    p1 = subprocess.Popen(["zstdcat", archive_path], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
    p2 = subprocess.Popen(["tar", "-xOf", "-", "manifest.json"], stdin=p1.stdout, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
    p1.stdout.close()
    raw, _ = p2.communicate()
    p1.wait()
    if p2.returncode != 0 or not raw:
        raise RuntimeError("Failed to read manifest.json from OCI archive")
    return json.loads(raw.decode("utf-8"))[0]["Layers"][-1]


def should_skip(rel_path: str) -> bool:
    # Skip .map source maps, legacy .eot/.ttf fonts, and non-English/Chinese locale JSONs.
    if rel_path.endswith((".map", ".eot", ".ttf")):
        return True
    if "/data/locales/" in rel_path:
        parts = rel_path.split("/data/locales/", 1)[1].split("/")
        if parts and parts[0] not in KEEP_LOCALES:
            return True
    if rel_path.startswith("flags/"):
        return True
    return False


def sanitize_text_asset(data: bytes) -> tuple[bytes, int]:
    text = data.decode("utf-8", errors="replace")
    new_text, count = EXTERNAL_URL_RE.subn("https://offline.invalid", text)
    new_text, fp_count = re.subn(r"`\$\{[A-Za-z_$][\w$]*\}(/fingerprint/ui/[^`]*)`", r"`\1`", new_text)
    return new_text.encode("utf-8"), count + fp_count


def _extract_tar_stream(tf: tarfile.TarFile, portal_dir: Path, network_dir: Path) -> dict:
    count = 0
    total_bytes = 0
    redacted_urls = 0
    for member in tf:
        if not member.isfile():
            continue
        name = member.name.lstrip("./")
        dest = None
        if name.startswith(PORTAL_PREFIX):
            rel = name[len(PORTAL_PREFIX):]
            if not should_skip(rel):
                dest = portal_dir / rel
        elif name.startswith(NETWORK_PREFIX):
            rel = name[len(NETWORK_PREFIX):]
            if not should_skip(rel):
                dest = network_dir / rel

        if dest is None:
            continue

        fobj = tf.extractfile(member)
        if fobj is None:
            continue
        data = fobj.read()
        if dest.suffix in (".js", ".css", ".html", ".json"):
            data, n = sanitize_text_asset(data)
            redacted_urls += n
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_bytes(data)
        count += 1
        total_bytes += len(data)
    return {"files": count, "bytes": total_bytes, "redacted_urls": redacted_urls}


def extract_from_podman(out_dir: Path, container: str = "uosserver_21491830") -> dict:
    import glob
    import shutil

    podman = "/Applications/UniFi OS Server.app/Contents/Resources/resources/podman"
    socks = glob.glob("/var/folders/*/*/T/podman/uosserver-api.sock")
    if not socks:
        raise RuntimeError("Could not find uosserver-api.sock")
    sock = socks[0]

    portal_dir = out_dir / "portal"
    network_dir = out_dir / "network"
    if portal_dir.exists():
        shutil.rmtree(portal_dir)
    if network_dir.exists():
        shutil.rmtree(network_dir)
    portal_dir.mkdir(parents=True, exist_ok=True)
    network_dir.mkdir(parents=True, exist_ok=True)

    p = subprocess.Popen(
        [
            podman,
            "--url", f"unix://{sock}",
            "exec", container,
            "tar", "-cf", "-", "-C", "/",
            PORTAL_PREFIX.rstrip("/"),
            NETWORK_PREFIX.rstrip("/"),
        ],
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,
    )
    with tarfile.open(fileobj=p.stdout, mode="r|") as tf:
        res = _extract_tar_stream(tf, portal_dir, network_dir)
    p.wait()
    return res


def extract(archive_path: str, out_dir: Path) -> dict:
    layer = stream_manifest_layer(archive_path)
    portal_dir = out_dir / "portal"
    network_dir = out_dir / "network"
    portal_dir.mkdir(parents=True, exist_ok=True)
    network_dir.mkdir(parents=True, exist_ok=True)

    p1 = subprocess.Popen(["zstdcat", archive_path], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
    p2 = subprocess.Popen(["tar", "-xOf", "-", layer], stdin=p1.stdout, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
    p1.stdout.close()

    with tarfile.open(fileobj=p2.stdout, mode="r|gz") as tf:
        res = _extract_tar_stream(tf, portal_dir, network_dir)

    p2.wait()
    p1.wait()
    return res


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--archive", default=DEFAULT_ARCHIVE)
    ap.add_argument("--from-podman", action="store_true", help="Extract live upgraded UI from running UniFi OS Server podman container")
    ap.add_argument("--container", default="uosserver_21491830")
    ap.add_argument("--out", default=str(DEFAULT_OUT))
    args = ap.parse_args()
    if args.from_podman:
        res = extract_from_podman(Path(args.out), args.container)
    else:
        if not os.path.isfile(args.archive):
            print(f"Archive not found: {args.archive}", file=sys.stderr)
            return 1
        res = extract(args.archive, Path(args.out))
    print(f"Extracted {res['files']} factory web UI files ({res['bytes'] / 1048576:.2f} MB), stripped {res['redacted_urls']} external URLs -> {args.out}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
