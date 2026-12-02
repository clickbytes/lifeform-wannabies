import hashlib
import json
import re
import unittest

from tools.inventory import ROOT, blob, coverage, later_releases, lines_of, question_blocks


class InventoryTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        def read(name):
            return json.loads((ROOT / "migration" / name).read_text(encoding="utf-8"))

        cls.snapshot = read("baseline.json")
        cls.expected = read("coverage.json")
        cls.later = read("later-releases.json")
        ledger = read("id-map.json")["records"]
        cls.records = {row["id"]: row["path"] for row in ledger}
        cls.units = cls.expected["units"]

    def test_pinned_outputs_reproduce(self):
        self.assertEqual(self.expected, coverage(self.snapshot, self.records))
        self.assertEqual(self.later, later_releases(self.snapshot["commit"]))
        self.assertEqual(len(self.records), len(set(self.records.values())))
        self.assertEqual([u["id"] for u in self.units],
                         [f"U-{i:04d}" for i in range(1, len(self.units) + 1)])
        self.assertTrue(all(u["destinations"] for u in self.units))

    def test_every_nonblank_source_line_is_covered_once(self):
        for path in ("life.md", "references.bib", "iterations/plan-v0.3.0.md",
                     "iterations/plan-v0.5.0.md"):
            with self.subTest(path=path):
                lines = lines_of(blob(self.snapshot["commit"], path))
                covered = set()
                for unit in (u for u in self.units if u["source_path"] == path):
                    start, end = re.match(r"L(\d+)(?:-L(\d+))?", unit["locator"]).groups()
                    start, end = int(start) - 1, int(end or start)
                    span = set(range(start, end))
                    self.assertFalse(covered & span)
                    covered.update(span)
                    digest = hashlib.sha256("".join(lines[start:end]).encode()).hexdigest()
                    self.assertEqual(unit["content_sha256"], digest)
                self.assertFalse({i for i, line in enumerate(lines) if line.strip()} - covered)

    def test_full_question_item_retains_continuations(self):
        source = b"1. **Prompt?**\r\n\r\n   More detail. [@source]\r\n2. **Next?**\r\n\r\n## End\r\n"
        lines = lines_of(source)
        self.assertEqual(list(question_blocks(lines)), [(1, 0, 3), (2, 3, 4)])
        self.assertEqual("".join(lines[:3]), "1. **Prompt?**\n\n   More detail. [@source]\n")
