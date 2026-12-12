"""Look up known identifiers locally. Never communicates with devices."""
import argparse
import json
from pathlib import Path

from catalog import compiled

HERE = Path(__file__).resolve().parent


def lookup(data, models, *, model=None, sysid=None, label=None, guid=None):
    """Return every compatible UIDB candidate, preserving contradictory evidence."""
    available = {}
    code = (model or "").strip().upper()
    if model is not None:
        available["model"] = {d["id"] for d in data if code and d["model"].upper() == code}
    if sysid is not None:
        available["sysid"] = {d["id"] for d in data if sysid in d["sysids"]}
    if label is not None:
        available["label"] = {
            d["id"] for d in data if label.casefold() in
            {s.casefold() for s in [d["sku"], d["name"], d["abbrev"], *d["aliases"]]}
        }
    if guid is not None:
        available["guid"] = {d["id"] for d in data if guid.lower() in d["guids"]}
    if not available:
        raise ValueError("Supply an identifier")
    by_sysid = {m["sysid_hex"][2:]: m for m in models.values()}
    hardware = models.get(code) if code else by_sysid.get(sysid)
    if hardware and code:
        # Earlier revisions can share a UIDB record with a newer primary model.
        known = hardware["sysid_hex"][2:]
        ids = {d["id"] for d in data if known in d["sysids"]}
        if not available["model"]:
            available["model"] = ids
        if sysid is not None and known != sysid:
            return "conflict", [], None
    hits = set.intersection(*available.values())
    if not hits:
        if hardware and not any(available.values()) and label is None and guid is None:
            return "compiled-only", [], hardware
        return ("conflict" if any(available.values()) else "unknown"), [], None
    rows = [d for d in data if d["id"] in hits]
    return ("candidate" if len(rows) == 1 else "ambiguous"), rows, hardware


def system_id(text):
    try:
        n = int(text, 16) if text.lower().startswith("0x") else int(text, 10)
    except ValueError:
        raise argparse.ArgumentTypeError("Use decimal or a hex value starting with 0x") from None
    if not 0 < n <= 65535:
        raise argparse.ArgumentTypeError("Expected a nonzero 16-bit system ID")
    return f"{n:04x}"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--model", help="Network model code")
    parser.add_argument("--sysid", type=system_id, help="decimal or 0x-prefixed hexadecimal")
    parser.add_argument("--label", help="exact SKU, name or alias")
    parser.add_argument("--guid", help="catalog GUID")
    args = parser.parse_args()
    if not any(vars(args).values()):
        parser.error("Supply an identifier")
    devices = json.loads((HERE / "catalog.json").read_text())["devices"]
    status, rows, controller = lookup(devices, compiled(), **vars(args))
    print(status, "· identification only")
    if controller:
        print("Controller", *controller.values())
    for row in rows:
        print(row["sku"], row["kind"], row["family"] or "–", row["model"] or "–",
              ",".join("0x" + s for s in row["sysids"]) or "–", row["id"])
