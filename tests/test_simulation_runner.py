import copy
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

from simulations.run import ROOT, load_coverage, run_scenario


class SimulationRunnerTests(unittest.TestCase):
    def setUp(self):
        _, self.goals, self.available = load_coverage(ROOT)
        self.scenario = json.loads((ROOT / "arrival-example.json").read_bytes())

    def run_config(self, scenario):
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "scenario.json"
            path.write_text(json.dumps(scenario), encoding="utf-8")
            return run_scenario(path, self.goals, self.available)

    def test_chain_reverse_order_provenance_and_empirical_state(self):
        self.scenario["models"] = dict(reversed(self.scenario["models"].items()))
        report = self.run_config(self.scenario)
        upstream = report["models"]["path-transit"]
        downstream = report["models"]["frame-capture"]
        self.assertEqual(upstream["inputs"]["path_length"]["basis"], "assumed")
        self.assertEqual(downstream["inputs"]["duration"], {
            "from": "path-transit.duration", "quantity": "visible_transit_time", "unit": "s", "value": 1800})
        self.assertEqual(downstream["outputs"]["one_frame"]["value"], 1)
        self.assertEqual(report["criterion"]["actual"], 0.5)
        self.assertFalse(report["criterion"]["met_in_model"])
        self.scenario["models"]["frame-capture"]["interval"]["value"] = 600
        denser = self.run_config(self.scenario)
        self.assertEqual(denser["criterion"]["actual"], 1)
        self.assertTrue(denser["criterion"]["met_in_model"])
        self.assertEqual(report["goal"]["field"], denser["goal"]["field"])
        self.assertNotEqual(report["scenario_sha256"], denser["scenario_sha256"])

    def test_exact_bounds_and_zero_duration(self):
        self.scenario["target"].pop("at_least")
        self.scenario["target"]["at_most"] = 0.5
        self.assertTrue(self.run_config(self.scenario)["criterion"]["met_in_model"])
        self.scenario["models"]["path-transit"]["path_length"]["value"] = 0
        outputs = self.run_config(self.scenario)["models"]["frame-capture"]["outputs"]
        self.assertEqual([o["value"] for o in outputs.values()], [0, 0])

    def test_invalid_wiring_and_input_values(self):
        for model, key, change, error in [
            ("path-transit", "speed", {"value": 0}, "positive"),
            ("path-transit", "speed", {"value": float("nan")}, "finite"),
            ("path-transit", "speed", {"unit": "cm/s"}, "um/s"),
            ("path-transit", "speed", {"basis": "unknown"}, "basis"),
            ("frame-capture", "duration", {"from": "missing.duration"}, "upstream model missing"),
            ("frame-capture", "duration", {"from": "frame-capture.one_frame"}, "cycle"),
        ]:
            with self.subTest(change=change):
                scenario = copy.deepcopy(self.scenario)
                scenario["models"][model][key].update(change)
                with self.assertRaisesRegex(ValueError, error):
                    self.run_config(scenario)
        self.scenario["models"]["frame-capture"]["interval"] = {"from": "path-transit.duration"}
        with self.assertRaisesRegex(ValueError, "incompatible"):
            self.run_config(self.scenario)

    def test_coverage_reports_planned_and_implemented_and_accepts_observation_only(self):
        records = json.loads((ROOT / "questions.json").read_bytes())
        expected_assessment = records["assessment"].copy()
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder) / "simulations"
            root.mkdir()
            (root.parent / "source.md").touch()
            for entry in records["questions"]:
                entry["source"] = "source.md"
            records["assessment"]["source"] = "source.md"
            records["questions"][0]["models"] = []
            (root / "questions.json").write_text(json.dumps(records), encoding="utf-8")
            load_coverage(root)
            (root / "unmapped").mkdir()
            (root / "unmapped" / "model.py").touch()
            with self.assertRaisesRegex(ValueError, "without a research question"):
                load_coverage(root)
        args = [sys.executable, str(ROOT / "run.py"), "--coverage", "--json"]
        report = json.loads(subprocess.check_output(args))
        questions = {q["id"]: q for q in report["questions"]}
        self.assertEqual(questions["arrival"]["implemented"], ["path-transit", "frame-capture"])
        for item in questions.values():
            self.assertEqual(set(item["implemented"]) | set(item["planned"]), set(item["models"]))
            self.assertFalse(set(item["implemented"]) & set(item["planned"]))
            self.assertEqual(set(item["implemented"]), self.available.intersection(item["models"]))
        self.assertEqual(report["assessment"], expected_assessment)

    def test_polish_report_names_the_model_threshold_and_field_gap(self):
        args = [sys.executable, str(ROOT / "run.py"), "--lang", "pl"]
        output = subprocess.check_output(args).decode("utf-8")
        self.assertIn("50.00%", output)
        self.assertIn("NIEOSIĄGNIĘTY", output)
        self.assertIn("Dowody w badaniu", output)

    def test_published_polish_status_matches_current_checkout(self):
        args = [sys.executable, str(ROOT / "run.py"), "--coverage", "--lang", "pl"]
        report = subprocess.check_output(args, encoding="utf-8")
        self.assertEqual(report, (ROOT / "STATUS.pl.md").read_text(encoding="utf-8"))
