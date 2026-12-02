import runpy
import subprocess
import sys
import unittest
from pathlib import Path
from urllib.error import HTTPError
from urllib.request import urlopen


ROOT = Path(__file__).resolve().parents[1] / "simulations/microgel-chamber"
MODEL = runpy.run_path(str(ROOT / "model.py"))
OBS = runpy.run_path(str(ROOT / "observation.py"))


def run(**kwargs):
    return MODEL["chamber"](**{**MODEL["DEFAULTS"], **kwargs}, record=True)


class ObservationTests(unittest.TestCase):
    def test_api_returns_validation_message_for_invalid_optical_settings(self):
        proc = subprocess.Popen(
            [sys.executable, "-B", str(ROOT / "app.py"), "--no-browser"],
            stdout=subprocess.PIPE,
            stderr=subprocess.DEVNULL,
            text=True,
        )
        try:
            url = proc.stdout.readline().strip()
            with self.assertRaises(HTTPError) as caught:
                urlopen(url + "run?core_weight=nan", timeout=5)
            with caught.exception as response:
                self.assertEqual(response.code, 400)
                self.assertIn("core weight", response.read().decode("utf-8"))
        finally:
            proc.terminate()
            proc.wait(timeout=5)
            proc.stdout.close()

    def test_published_size_range_and_interpolation(self):
        size = OBS["reference_size"]
        self.assertEqual(len(OBS["size_table"]()), 32)
        self.assertEqual(size(30, 7.7), 2.8)
        self.assertEqual(size(40, 7.3), 0.8)
        self.assertAlmostEqual(size(31, 7.85), (2.8 + 6.5 + 1.8 + 2.9) / 4)
        for args in ((21, 8), (41, 8), (30, 7.29), (30, 8.01)):
            self.assertRaises(ValueError, size, *args)

    def test_spatial_exposure_and_cooperativity_leave_mechanics_paired(self):
        original = run(founders=1, seed=2)
        for profile in (3, 4):
            trial = run(founders=1, seed=2, profile=profile, cooperativity=1)
            self.assertEqual(original["events"], trial["events"])
            self.assertEqual(original["founder_packing"], trial["founder_packing"])
            self.assertEqual(
                [p["mass"] for p in original["frames"][-1]["particles"]],
                [p["mass"] for p in trial["frames"][-1]["particles"]],
            )
        water = MODEL["water_packing"]
        self.assertAlmostEqual(water(79, 0.25, 0.5, 4), 0.75)
        self.assertAlmostEqual(water(80, 0.25, 0.5, 4), 0.25)
        self.assertRaises(ValueError, run, cooperativity=0)

    def test_old_pool_mass_and_known_passive_counterexample(self):
        trial = run(founders=1, seed=26, feedback=0)
        old_by_family = {}
        for frame in trial["frames"]:
            totals = {}
            for p in frame["particles"]:
                old = p["core_mass"] + p["fast_founder"]
                self.assertTrue(0 <= p["core_mass"] <= old <= p["mass"] + 1e-10)
                self.assertTrue(0 <= p["fast_packing"] <= 1)
                self.assertAlmostEqual(p["incoming"], p["water"])
                totals[p["family"]] = totals.get(p["family"], 0) + old
            for family, total in totals.items():
                self.assertLessEqual(total, old_by_family.get(family, 8.0) + 1e-10)
            old_by_family = totals
        particles = trial["frames"][-1]["particles"]
        result = OBS["compare_worlds"](particles, trial["founder_packing"], 100)
        self.assertGreater(result["core"] - result["ordinary"], 0.20)
        self.assertAlmostEqual(result["fresh_excess"], 0)
        self.assertLess(OBS["compare_worlds"](particles, trial["founder_packing"], 10)["core"], 0.2)

    def test_camera_floor_overlap_edges_and_anonymous_exposures(self):
        def particle(pid, x, y=0.5):
            return dict(id=pid, x=x, y=y, mass=8.0)

        measure = OBS["resolved_spots"]
        self.assertEqual(len(measure([particle(1, 0.5)], 2, 2)), 1)
        self.assertEqual(measure([particle(1, 0.5)], 2, 2.1), [])
        self.assertEqual(measure([particle(1, 0.001)], 2, 1), [])
        self.assertEqual(measure([particle(1, 0.5), particle(2, 0.51)], 2, 1), [])
        trial = run(founders=1, seed=2)
        observe = OBS["observe"]
        a = observe(trial, **{**OBS["DEFAULTS"], "ph": 7.7})
        b = observe(trial, **{**OBS["DEFAULTS"], "ph": 7.7, "cadence": 1})
        self.assertEqual(a["splits"], 22)
        self.assertEqual((a["bracketed"], b["bracketed"]), (1, 3))
        self.assertEqual(a["frames"][1]["spots"], None)
        self.assertEqual(a["frames"][0]["spots"], [])
        for i in range(0, 161, 4):
            self.assertEqual(a["frames"][i], b["frames"][i])
            self.assertTrue(all(set(s) == {"x_um", "y_um", "diameter_um"} for s in a["frames"][i]["spots"]))
        self.assertEqual(a["frames"][-1]["readout"], b["frames"][-1]["readout"])
