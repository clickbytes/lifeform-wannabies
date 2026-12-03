import json
import subprocess
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SIM = ROOT / "simulations"
STAGES = {"formation", "maintenance", "heredity", "lineage"}


def register():
    return json.loads((SIM / "questions.json").read_text(encoding="utf-8"))


class CoverageRegister(unittest.TestCase):
    def test_models_match_directories(self):
        directories = {p.parent.name for p in SIM.glob("*/model.py")}
        self.assertEqual(directories, set(register()["models"]))

    def test_fields(self):
        for name, model in register()["models"].items():
            with self.subTest(model=name):
                self.assertIn(model["stage"], STAGES)
                self.assertEqual(len(model["histories"]), 2)
                self.assertTrue(all(isinstance(h, str) and h.strip() for h in model["histories"]))
                self.assertTrue(model["settles"].strip())
                checked = model["checked_on"]
                self.assertTrue(checked == "none" or (ROOT / checked).is_file(), checked)

    def test_question_models_exist(self):
        models = register()["models"]
        for question in register()["questions"]:
            for name in question["models"]:
                with self.subTest(question=question["id"], model=name):
                    self.assertIn(name, models)
                    self.assertTrue((SIM / name).is_dir())

    def test_saved_table_is_current(self):
        result = subprocess.run([sys.executable, "-B", str(SIM / "catalog.py"), "--coverage"],
                                cwd=ROOT, capture_output=True, check=True)
        self.assertEqual(result.stdout, (SIM / "COVERAGE.md").read_bytes())


if __name__ == "__main__":
    unittest.main()
