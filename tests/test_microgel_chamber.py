import runpy
import unittest
from pathlib import Path


MODEL = runpy.run_path(str(Path(__file__).resolve().parents[1] / "simulations/microgel-chamber/model.py"))


def chamber(**changes):
    return MODEL["chamber"](**{**MODEL["DEFAULTS"], **changes}, record=True)


class MicrogelTests(unittest.TestCase):
    def test_paired_physics_tracer_and_ancestry(self):
        trial, control = chamber(), chamber(feedback=0)
        self.assertEqual(trial["events"], control["events"])
        self.assertEqual(trial["summary"]["eligible"], 1)
        self.assertEqual(control["summary"]["qualified_excess"], 0)
        self.assertGreater(trial["summary"]["qualified_excess"], .2)
        self.assertEqual(trial, chamber())
        ancestry = {}
        for frame, passive in zip(trial["frames"], control["frames"]):
            self.assertAlmostEqual(frame["free"] + sum(p["mass"] for p in frame["particles"]), 100)
            for p, q in zip(frame["particles"], passive["particles"]):
                self.assertEqual((p["id"], p["mass"], p["passive"]), (q["id"], q["mass"], q["packing"]))
                self.assertTrue(0 <= p["tracer"] <= p["mass"])
                self.assertTrue(0 <= p["packing"] <= 1)
                ancestry[p["id"]] = p["generation"]
                if p["parent"] is not None:
                    self.assertEqual(ancestry[p["parent"]] + 1, p["generation"])

    def test_missing_histories_and_new_nuclei(self):
        empty = chamber(ions=0)
        self.assertEqual(empty["events"], [])
        self.assertEqual(empty["frames"][-1]["excess"], None)
        self.assertEqual(chamber(shear=0)["summary"]["splits"], 0)
        washed = chamber(profile=1)
        self.assertEqual(washed["summary"]["eligible"], 0)
        self.assertTrue(any(p["family"] >= 2 for p in washed["frames"][-1]["particles"]))
        self.assertEqual(washed["frames"][84]["ions"], 0)
        self.assertEqual(washed["frames"][85]["ions"], MODEL["DEFAULTS"]["ions"])

    def test_common_bath_preparation_and_tied_founders(self):
        results = [chamber(founders=1, seed=s) for s in range(1, 13)]
        for result in results:
            a, b = result["founder_packing"]
            f = result["frames"][-1]
            if a == b:
                self.assertIsNone(f["excess"])
                self.assertEqual(result["summary"]["eligible"], 0)
            else:
                self.assertAlmostEqual(f["excess"], (1 if a > b else -1)*(f["contrast"]-f["passive"]))
        self.assertTrue(any(r["summary"]["eligible"] == 0 for r in results))
        self.assertTrue(any(r["summary"]["qualified_excess"] > .2 for r in results))
        with self.assertRaises(ValueError):
            chamber(ions=float("nan"))
