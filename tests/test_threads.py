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
        for wid, _ in threads.waiting(ROOT):
            self.assertIn(f"- {wid}:", body)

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
