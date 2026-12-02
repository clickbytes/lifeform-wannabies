import csv
import json
import math
import runpy
import subprocess
import sys
import unittest

from simulations.run import ROOT, load_coverage, run_examples


def model(name):
    return runpy.run_path(str(ROOT / name / "model.py"))["simulate"]


class SimulationSuiteTests(unittest.TestCase):
    def test_tracking_partitions_known_events_and_handles_censoring(self):
        classify = model("tracking-recovery")
        for args in [(0, 1, 1), (1, 1, 1), (1, 1, 0), (0.5, 0.8, 0.9)]:
            result = classify(*args)
            self.assertAlmostEqual(sum(result.values()), 1)
        self.assertEqual(classify(0, 1, 1)["unscorable"], 1)
        self.assertEqual(classify(1, 1, 0)["mistaken"], 1)
        with self.assertRaises(ValueError):
            classify(0.5, 1.01, 1)

    def test_exposure_limit_and_zero_efficiency(self):
        exposure = model("effective-exposure")
        self.assertEqual(exposure(100, 100, 1, 0, 1)["power"], 0)
        result = exposure(1, 1, 1, 1, -math.log(0.05))
        self.assertAlmostEqual(result["power"], 0.95)
        self.assertGreater(exposure(1, 1, 1, 1, 1e-20)["power"], 0)
        with self.assertRaises(ValueError):
            exposure(1, -1, 1, 1, 1)

    def test_old_core_bounds_and_nonlinear_sensitivity(self):
        core = model("residual-core")
        self.assertEqual(core(0, 1, 9, 1, 8)["core_upper"], 0)
        self.assertAlmostEqual(core(1, 0.25, 9, 1, 8)["core_upper"], 9)
        self.assertAlmostEqual(core(0.2, 0.25, 9, 1, 8)["excess"], 2)
        self.assertLess(core(0.2, 0.01, 9, 1, 8)["excess"], 0)
        with self.assertRaises(ValueError):
            core(0.2, 0, 1, 1, 1)

    def test_site_interaction_and_descendant_bottleneck(self):
        crossed = model("site-memory")(5, 1, 1, 5, 0.25)
        self.assertEqual(crossed["site"], 0)
        self.assertEqual(crossed["interaction"], 8)
        self.assertEqual(crossed["site_upper"], 4.5)
        descendants = model("descendant-trait")
        self.assertEqual(descendants(5, 1.5, 0.5, 9, 4)["joint_margin"], 0)
        self.assertEqual(descendants(5, 1.5, 0.5, 9, 6)["joint_margin"], 2)
        self.assertLess(descendants(0, 0, 1, 2, -1)["joint_margin"], 0)
        with self.assertRaises(ValueError):
            descendants(1, 1, 1.1, 2, 3)

    def test_attribution_priors_and_impossible_evidence(self):
        classify = model("source-attribution")
        posterior = classify(0.3, 0.4, 0.5, 0.5, 0.5)
        self.assertAlmostEqual(posterior["local"], 0.3)
        self.assertAlmostEqual(sum(posterior.values()), 1)
        self.assertEqual(classify(0.3, 0.4, 1, 0, 0)["local"], 1)
        for args in [(0.8, 0.3, 1, 1, 1), (0.3, 0.4, 0, 0, 0)]:
            with self.assertRaises(ValueError):
                classify(*args)

    def test_onset_normalizes_jointly_and_preserves_nonlocal_route(self):
        onset = model("onset-history")
        result = onset(0.5, 0.5, 1, 20)
        self.assertAlmostEqual(result["recent_local"], 1/3)
        self.assertAlmostEqual(result["other_source"], 2/3)
        self.assertEqual(result["earlier_local"], 0)
        self.assertEqual(onset(0.5, 0.5, 0, 20)["recent_local"], 0.25)
        self.assertEqual(onset(0, 1, 1, 20)["recent_local"], 0)
        with self.assertRaises(ValueError):
            onset(1, 1, 1, 20)

    def test_preservation_counts_true_positives_alongside_false_positives(self):
        paired = model("preservation-null")
        adjacent = paired(0, 4, 2, 1, 0.1, 0.9)
        self.assertEqual(adjacent["true_positive"], 0.9)
        spaced = paired(8, 4, 2, 1, 0.1, 0.9)
        self.assertEqual(spaced["false_positive"], 0)
        self.assertEqual(spaced["true_positive"], 0)
        with self.assertRaises(ValueError):
            paired(-1, 2, 2, 1, 0.1, 0.9)

    def test_observed_fr2_windows_and_seeded_null(self):
        folder = ROOT / "well-carryover"
        with (folder / "benchmark.tsv").open(encoding="utf-8", newline="") as file:
            rows = list(csv.DictReader(file, delimiter="\t"))
        self.assertEqual(len(rows), 18)
        eligible = [r for r in rows if r["status"] == "ok"]
        self.assertEqual(len(eligible), 16)
        self.assertTrue(all(r["last"] == "10" and r["pm_gain"] == "NA" for r in rows if r not in eligible))
        self.assertEqual(sum(float(r["pm_gain"]) > 0 for r in eligible), 6)
        params = json.loads((folder / "example.json").read_bytes())["models"]["well-carryover"]
        settings = {key: item["value"] for key, item in params.items()}
        simulate = model("well-carryover")
        row = next(r for r in rows if r["arm"] == "S" and r["first"] == "5")
        result = simulate(**settings)
        for key in ("null_p05", "null_median", "null_p95", "above_p95"):
            self.assertAlmostEqual(result[key], float(row[key]), places=8)
        self.assertAlmostEqual(result["observed_gain"], float(row["pm_gain"]), places=8)
        self.assertRaises(ValueError, simulate, **{**settings, "first": 8})
        self.assertRaises(ValueError, simulate, **{**settings, "founder_sd": 0, "innovation_sd": 0, "error_sd": 0})

    def test_all_examples_link_inputs_and_publish_current_results(self):
        _, goals, available = load_coverage(ROOT)
        runs = run_examples(goals, available)
        self.assertEqual({name for r in runs for name in r["models"]}, available)
        by_goal = {r["goal"]["id"]: r for r in runs}
        self.assertEqual(by_goal["frequency"]["models"]["effective-exposure"]["inputs"]["recovery"]["from"],
                         "tracking-recovery.recovered")
        by_file = {r["file"]: r for r in runs}
        self.assertEqual(by_file["descendant-trait/example.json"]["criterion"]["actual"], 0)
        self.assertEqual(by_file["microgel-chamber/example.json"]["goal"]["id"], "heredity")
        self.assertEqual(by_goal["carryover"]["models"]["well-carryover"]["dependency_sha256"].keys(),
                         {"simulations/well-carryover/fr2.csv", "analyses/family_prediction.py"})
        output = subprocess.check_output([sys.executable, str(ROOT / "run.py"), "--all", "--lang", "pl"],
                                         encoding="utf-8")
        self.assertEqual(output, (ROOT / "RESULTS.pl.md").read_text(encoding="utf-8"))
