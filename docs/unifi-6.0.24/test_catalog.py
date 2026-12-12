"""Offline consistency and conservative identification checks for this release."""
import csv
import json
import tempfile
import unittest
from collections import Counter
from pathlib import Path

from catalog import HERE, compiled, render
from identify import lookup, system_id


class CatalogTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.data = json.loads((HERE / "catalog.json").read_text())
        cls.devices = cls.data["devices"]
        cls.models = compiled()

    def match(self, **kwargs):
        return lookup(self.devices, self.models, **kwargs)

    def test_coverage(self):
        self.assertEqual(len(self.devices), 701)
        self.assertEqual(len({d["id"][:8] for d in self.devices}), 701)
        self.assertEqual(Counter(s for d in self.devices for s in d["sources"]),
                         {"network": 698, "core": 701})
        self.assertEqual(len(self.data["bundles"]), 161)
        counts = Counter(d["family"] for d in self.devices)
        self.assertEqual((counts["uap"], counts["usw"]), (74, 95))
        self.assertEqual(sum(d["family"] == "uap" and d["kind"] == "access-point"
                             for d in self.devices), 67)
        self.assertEqual(sum(d["family"] == "usw" and d["kind"] == "switch"
                             for d in self.devices), 87)
        with (HERE / "devices.csv").open() as f:
            rows = list(csv.DictReader(f))
        self.assertCountEqual((d["id"] for d in self.devices), (r["uidb_id"] for r in rows))
        text = (HERE / "DEVICES.md").read_text()
        for d in self.devices:
            self.assertEqual(text.count("| " + d["id"][:8] + " |"), 1)

    def test_compiled_models(self):
        statuses = Counter()
        for code, info in self.models.items():
            sid = system_id(info["sysid_hex"])
            status, rows, hw = self.match(model=code.lower(), sysid=sid)
            self.assertEqual(hw, info)
            statuses[status] += 1
            for d in rows:
                self.assertIn(sid, d["sysids"])
                self.assertEqual(info["family"], d["family"])
        self.assertEqual(statuses, {"candidate": 224, "compiled-only": 23})

    def test_every_system_id(self):
        index = {}
        for d in self.devices:
            for sid in d["sysids"]:
                index.setdefault(sid, set()).add(d["id"])
        self.assertEqual(len(index), 626)
        for sid, ids in index.items():
            status, rows, _ = self.match(sysid=sid)
            self.assertEqual({d["id"] for d in rows}, ids)
            self.assertEqual(status, "candidate" if len(ids) == 1 else "ambiguous")

    def test_variants(self):
        for label, expected in [("U6-Mesh", {"U6M", "UAM6"}),
                                ("USW-Flex-Mini", {"USMINI", "USMINI2"})]:
            status, rows, _ = self.match(label=label)
            self.assertEqual(status, "ambiguous")
            self.assertEqual({d["model"] for d in rows}, expected)
        self.assertEqual(self.match(model="USMINI", sysid="ed31")[0], "conflict")
        self.assertEqual(self.match(model="USMINI2", label="U6-Mesh")[0], "conflict")
        self.assertEqual(self.match(model="U6M", sysid=system_id("42577"))[0], "candidate")
        self.assertEqual(self.match(model="U7PRO", sysid="a682")[0], "candidate")
        self.assertEqual(self.match(model="unknown-board")[0], "unknown")
        self.assertEqual(self.match(label="UVC-G4-Bullet")[1][0]["kind"], "camera")
        self.assertEqual(self.match(model="USWDA26")[1][0]["kind"], "power-supply")

    def test_rebuild(self):
        with tempfile.TemporaryDirectory() as folder:
            target = Path(folder)
            render(self.data, target)
            for name in ("DEVICES.md", "devices.csv", "aps.csv", "switches.csv"):
                self.assertEqual((target / name).read_bytes(), (HERE / name).read_bytes())


if __name__ == "__main__":
    unittest.main()
