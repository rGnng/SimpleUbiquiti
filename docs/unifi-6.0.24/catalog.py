"""Build static references from local 6.0.24 metadata. No network access."""
import argparse
import csv
import hashlib
import json
from collections import Counter, defaultdict
from pathlib import Path

HERE = Path(__file__).resolve().parent
INPUTS = {
    "network": ("usr/lib/unifi/dl/uidb/uidb.json", "49b4f41c9c15d41c97418352383cc7f7888f4de31d255a07849d2a5c17bc9bce"),
    "core": ("usr/share/unifi-core/app/data/uidb.json", "c4f8d92f6d04b8e71c0f409fde63ec3b01836b6ad5e540e2841b31ae4af82e42"),
    "firmware": ("usr/lib/unifi/dl/firmware/bundles.json", "dd4b483e8c4bffe5c7883efb9da9a51ae2e55c30bc541c5f91fd09e610593962"),
}
FOCUS = {"uap": "AP family", "usw": "Switch family"}


def read_release(root):
    sources = {}
    for key, (path, digest) in INPUTS.items():
        raw = (root / path).read_bytes()
        if hashlib.sha256(raw).hexdigest() != digest:
            raise ValueError(f"Unexpected input for 6.0.24 at {path}")
        sources[key] = json.loads(raw)
    db = {}
    for source in ("network", "core"):
        db[source] = {d["id"]: d for d in sources[source]["devices"]}
        if len(db[source]) != len(sources[source]["devices"]):
            raise ValueError("Duplicate UIDB ID")
    rows = []
    for uid in sorted(db["network"].keys() | db["core"].keys()):
        old = db["network"].get(uid, {})
        d = db["core"].get(uid, old)
        n = d.get("unifi", {}).get("network", {})
        row = dict(id=uid, sku=d["sku"], name=d["product"]["name"],
                   abbrev=d["product"]["abbrev"], line=d["line"]["id"],
                   kind=d["deviceType"], kinds=d["deviceTypes"],
                   sources=[s for s in db if uid in db[s]],
                   sysids=d["sysids"], guids=d["guids"], triplets=d["triplets"],
                   aliases=sorted(set(d["shortnames"]) | set(old.get("shortnames", []))),
                   family=n.get("type", ""), model=n.get("model", ""))
        if d.get("sysid"):
            row["primary_sysid"] = d["sysid"]
        if "btle" in d:
            row["btle"] = d["btle"]
        if "minAdoptVersion" in d:
            row["min_app_version"] = d["minAdoptVersion"]
        if n:
            row["network"] = {k: n[k] for k in (
                "systemIdHexadecimal", "minimumFirmwareRequired", "numberOfPorts",
                "ports", "radios", "deviceCapabilities", "features", "chipset",
                "knownUnsupportedFeatures", "ethernetMaxSpeedMegabitsPerSecond",
                "power", "subtypes", "switchPorts", "bleServices") if k in n}
        if old and old.get("unifi", {}).get("network", {}) != n:
            earlier = old.get("unifi", {}).get("network", {})
            changes = {
                k: earlier.get(k) for k in row["network"] if earlier.get(k) != n[k]}
            if changes:
                row["network_uidb_differences"] = changes
        rows.append(row)
    return dict(release="6.0.24", network_version="10.6.109-36013-1",
                uidb_version={s: sources[s]["version"] for s in db},
                devices=sorted(rows, key=lambda r: (r["sku"].casefold(), r["id"])),
                bundles=sources["firmware"])


def compiled():
    with (HERE / "controller-models.csv").open() as f:
        entries = list(csv.DictReader(f))
    result = {r["model"]: r for r in entries}
    if len(result) != 247 or len({r["sysid_hex"] for r in entries}) != 247:
        raise ValueError("Unexpected controller model index")
    return result


def flat(d, codes):
    n = d.get("network", {})
    return {
        "sku": d["sku"], "product": d["name"], "kind": d["kind"], "line": d["line"],
        "family": d["family"], "model": d["model"],
        "sysids_hex": " ".join("0x" + x for x in d["sysids"]),
        "model_codes": " ".join(codes), "ports": n.get("numberOfPorts", ""),
        "radios": " ".join(n.get("radios", {})),
        "min_firmware": n.get("minimumFirmwareRequired", ""),
        "capabilities": " ".join(n.get("deviceCapabilities", [])),
        "uidb_id": d["id"], "sources": " ".join(d["sources"]),
        "aliases": " | ".join(d["aliases"]),
    }


def table(lines, headings, rows):
    def line(values):
        return "| " + " | ".join(str(i).replace("|", "\\|") if i != "" else "–" for i in values) + " |"
    lines.extend([line(headings), line(["---"] * len(headings))])
    lines.extend(line(values) for values in rows)
    lines.append("")


def render(catalog, out):
    devices = catalog["devices"]
    models = compiled()
    by_id = {m["sysid_hex"][2:]: code for code, m in models.items()}
    count = Counter(s for d in devices for s in d["sysids"])
    bundle_only = {k: b for k, b in catalog["bundles"].items() if k.upper() not in models}
    linked = set()
    groups = defaultdict(list)
    for d in devices:
        codes = [by_id[s] for s in d["sysids"] if s in by_id and
                 (count[s] == 1 or by_id[s] == d["model"].upper())]
        linked.update(codes)
        row = flat(d, codes)
        row["chipset"] = models.get(d["model"].upper(), {}).get("chipset", "")
        groups[d["family"] if d["family"] in FOCUS else d["kind"]].append(row)
    out.mkdir(exist_ok=True, parents=True)
    for name, rows in [("devices", [r for key in sorted(groups) for r in groups[key]]),
                       ("aps", groups["uap"]), ("switches", groups["usw"])]:
        with (out / (name + ".csv")).open("w", newline="") as f:
            writer = csv.DictWriter(f, fieldnames=rows[0].keys(), lineterminator="\n")
            writer.writeheader()
            writer.writerows(rows)
    lines = [
        "# UniFi OS Server 6.0.24 · Device identification", "",
        "[Protocol and offline design](README.md) · [All devices](devices.csv) · [APs](aps.csv) · [Switches](switches.csv) · [Controller models](controller-models.csv) · [Full identifiers](catalog.json)", "",
        "The two bundled UIDBs describe **701 records**. The Network application separately names **247 models**. These overlap. A model match identifies a candidate and never authorizes provisioning.", "",
        "Start with the model code and hexadecimal system ID. Use SKU and alias only to narrow the list. System IDs may repeat. A dash means the source supplied no value. The first eight characters of the UIDB UUID link each row to the full JSON record.", "",
        "| Section | Records |", "| --- | ---: |",
        "| [AP family](#ap-family) | 74 |", "| [Switch family](#switch-family) | 95 |",
        "| [Other records](#other-records) | 532 |",
        "| [Additional controller codes](#additional-controller-codes) | " + str(len(models) - len(linked)) + " |",
        "| [Additional firmware labels](#additional-firmware-labels) | " + str(len(bundle_only)) + " |", "",
        "## Reading the tables", "",
        "The first two tables use Core's Network family. The kind column shows the physical category, which can differ. Of 74 uap records, 67 are classified as access points. Of 95 usw records, 87 are switches. Power and LTE products need separate handling. Other physical switches and APs appear under their own headings below.", "",
        "Model is the UIDB spelling. Codes are compiled Network identifiers linked by system ID, with an exact model required for shared IDs. A code can describe a different hardware revision of the same product. Chipset refers to the primary model. See the controller CSV for each revision. The firmware column gives the catalog minimum, with no guarantee of support. Radio keys ng, na and 6e are catalog labels. Confirm actual radios and capabilities on the device.", "",
        "Core supplies the primary fields. Both files contribute aliases. USWED99 appears only in Core UIDB and the compiled list. USWED9B has Network metadata only in Core and no matching compiled entry. For ambiguous or contradictory matches, keep the device read-only.", "",
    ]
    for family, title in FOCUS.items():
        lines.extend(["## " + title, ""])
        cols = ["SKU", "Kind", "Model", "System IDs", "Codes", "Chipset", "Ports", "Min FW", "UIDB"]
        if family == "uap":
            cols.insert(7, "Radios")
        def cells(r):
            values = [r[k] for k in ("sku", "kind", "model", "sysids_hex", "model_codes", "chipset", "ports", "min_firmware")]
            if family == "uap":
                values.insert(7, r["radios"])
            return values + [r["uidb_id"][:8]]
        table(lines, cols, [cells(r) for r in groups[family]])
    lines.extend(["## Other records", "",
                  "These are identification records. Use the local CSV or JSON for aliases and full UUIDs. No control profiles are proposed for these groups.", ""])
    for key in sorted(groups.keys() - FOCUS.keys()):
        lines.extend(["### " + key.replace("-", " ").capitalize() + f" ({len(groups[key])})", ""])
        table(lines, ["SKU", "Name", "Line", "Family", "Model", "System IDs", "Codes", "UIDB"],
              [[r[k] for k in ("sku", "product", "line", "family", "model", "sysids_hex", "model_codes")] + [r["uidb_id"][:8]] for r in groups[key]])
    lines.extend(["## Additional controller codes", "",
                  "These compiled codes have no matching UIDB system ID. An alias or display name alone cannot establish a hardware mapping.", ""])
    table(lines, ["Code", "Family", "System ID", "Chipset", "Ports", "Firmware label"],
          [[code, m["family"], m["sysid_hex"], m["chipset"], m["ports"], catalog["bundles"].get(code, {}).get("display", "")]
           for code, m in models.items() if code not in linked])
    lines.extend(["## Additional firmware labels", "",
                  "These firmware keys have no compiled code after case normalization. All 161 bundle records are in the JSON. Never select firmware by a marketing name alone.", ""])
    table(lines, ["Key", "Label", "Base model"],
          [[k, v["display"], v["base_model"]] for k, v in bundle_only.items()])
    (out / "DEVICES.md").write_text("\n".join(lines), encoding="utf-8")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, help="directory containing the three pinned input files")
    parser.add_argument("--out", type=Path, default=HERE)
    args = parser.parse_args()
    if args.root:
        data = read_release(args.root)
        args.out.mkdir(exist_ok=True, parents=True)
        (args.out / "catalog.json").write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n")
    else:
        data = json.loads((HERE / "catalog.json").read_text())
    render(data, args.out)
