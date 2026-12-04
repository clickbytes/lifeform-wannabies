import json
import subprocess
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "tools"))
import findings  # noqa: E402

KEYS = ["schema", "title", "repository", "version", "state", "released", "hypothesis", "counts",
        "claims", "overturned", "last_iteration", "open_questions"]
CLAIM_KEYS = {"id", "path", "title", "type", "status", "novelty", "statement_check", "introduced", "statement"}


class Findings(unittest.TestCase):
    def setUp(self):
        self.report = findings.collect(ROOT)

    def test_shape_is_the_index_contract(self):
        self.assertEqual(list(self.report), KEYS)
        self.assertEqual(self.report["schema"], "clickbytes-findings/1")
        for claim in self.report["claims"]:
            self.assertEqual(set(claim), CLAIM_KEYS)
            self.assertLessEqual(len(claim["statement"]), findings.STATEMENT_LIMIT)
            self.assertTrue((ROOT / claim["path"]).is_file())

    def test_counts_agree_with_the_claims(self):
        by_status = self.report["counts"]["claims"]
        self.assertEqual(list(by_status), findings.STATUSES)
        self.assertEqual(sum(by_status.values()), len(self.report["claims"]))
        ids = [c["id"] for c in self.report["claims"]]
        self.assertEqual(len(ids), len(set(ids)))

    def test_every_card_gives_a_claim_and_a_closed_card_a_result(self):
        ids = {c["id"] for c in self.report["claims"]}
        for card in (ROOT / "cards").glob("OC-*.md"):
            self.assertIn(card.stem, ids)
            self.assertIn(card.stem + "-R", ids)  # all three cards are closed

    def test_a_card_that_did_not_separate_its_histories_is_open(self):
        status = {c["id"]: c["status"] for c in self.report["claims"]}
        for card in ("OC-0001", "OC-0002", "OC-0003"):
            self.assertEqual(status[card], "open")

    def test_command_prints_the_same_report_as_utf8(self):
        out = subprocess.check_output([sys.executable, "-B", str(ROOT / "tools" / "findings.py")])
        self.assertEqual(json.loads(out.decode("utf-8")), self.report)

    def test_runs_without_pyyaml(self):
        # The index runs the script on a bare clone, so it must not import the record loader.
        self.assertNotIn("yaml", Path(findings.__file__).read_text(encoding="utf-8").split('"""')[2])


if __name__ == "__main__":
    unittest.main()
