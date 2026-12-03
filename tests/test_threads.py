import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "tools"))
import threads  # noqa: E402


class FirstSentence(unittest.TestCase):
    def test_an_initial_is_not_a_full_stop(self):
        self.assertEqual(threads.first_sentence("Write to Matthew J. Rau, using the draft. Then wait."),
                         "Write to Matthew J. Rau, using the draft.")

    def test_long_text_is_cut_with_an_ellipsis(self):
        self.assertTrue(threads.first_sentence("word " * 100, 40).endswith("…"))


class Section(unittest.TestCase):
    def test_readme_section_is_current(self):
        # The same drift the --check flag reports, so a stale README fails the suite.
        self.assertEqual(threads.main(["--check"]), 0)

    def test_every_open_owner_item_is_listed(self):
        body = threads.render()
        for wid, _, rating in threads.waiting(ROOT):
            self.assertIn(f"- {wid} ({rating}):", body)

    def test_an_owner_item_without_a_rating_is_reported_with_its_line(self):
        with tempfile.TemporaryDirectory() as folder:
            text = "## Open\n\n| Id | What is asked | Rating |\n| --- | --- | --- |\n| W-01 | Ask. | soon |\n"
            (Path(folder) / "WAITING.md").write_text(text, encoding="utf-8")
            with self.assertRaisesRegex(SystemExit, r"WAITING.md:5: RATING: W-01"):
                threads.waiting(Path(folder))

    def test_owner_items_are_ordered_by_decidability_then_leverage(self):
        with tempfile.TemporaryDirectory() as folder:
            rows = ["| W-01 | A. | F3 D2 L2 |", "| W-02 | B. | F3 D3 L0 |", "| W-03 | C. | F1 D3 L1 |"]
            text = "## Open\n\n| Id | Ask | Rating |\n| --- | --- | --- |\n" + "\n".join(rows) + "\n"
            (Path(folder) / "WAITING.md").write_text(text, encoding="utf-8")
            self.assertEqual([row[0] for row in threads.waiting(Path(folder))], ["W-03", "W-02", "W-01"])

    def test_every_unresolved_card_is_listed(self):
        body = threads.render()
        for name, card in threads.cards(ROOT):
            outcome = (card.get("result") or {}).get("outcome")
            if card["status"] != "complete" or outcome in threads.UNRESOLVED:
                self.assertIn(card["id"], body)

    def test_splice_replaces_only_between_the_markers(self):
        text = f"before\n{threads.BEGIN}\nold\n{threads.END}\nafter\n"
        out = threads.splice(text, "new\n")
        self.assertEqual(out, f"before\n{threads.BEGIN}\nnew\n{threads.END}\nafter\n")

    def test_missing_markers_are_an_error(self):
        with self.assertRaises(SystemExit):
            threads.splice("no markers here\n", "x\n")


if __name__ == "__main__":
    unittest.main()
