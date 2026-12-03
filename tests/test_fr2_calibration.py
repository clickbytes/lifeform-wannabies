import json
import sys
import unittest
from pathlib import Path

try:
    import numpy as np
except ImportError as exc:
    raise unittest.SkipTest("FR2 calibration tests require NumPy") from exc

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "analyses"))
import fr2_calibration as calibration  # noqa: E402
from model import plates, simulate  # noqa: E402  (put on sys.path by fr2_calibration)

TRUTH = {"retention": 0.6, "founder_sd": 0.08, "innovation_sd": 0.05, "error_sd": 0.03}


class EstimatorRecoveryTests(unittest.TestCase):
    def test_moment_estimators_recover_known_parameters_on_the_real_genealogies(self):
        # 200 plates drawn by the model's own generative process (the loop of simulate, run
        # to generation 9) on each arm's real FR2 genealogy, 96 wells per generation.
        # Tolerance: the mean of the 200 estimates must lie within 4 standard errors of the
        # truth (standard error = across-plate SD / sqrt(200)). The estimators are consistent
        # under the model, so only sampling error and the small bias of taking a square root
        # of an unbiased variance remain; 4 SE leaves room for both while still failing for
        # any systematic error larger than about a tenth of a single plate's spread. As a
        # second, absolute guard each mean must also be within 5 per cent of the truth.
        plates_per_arm = 200
        for arm in calibration.ARMS:
            parents, _, _ = plates(arm)
            estimates, truncated = [], 0
            for rep in range(plates_per_arm):
                end, pm = calibration.history(parents, 7, 0, **TRUTH, seed=7, rep=rep)
                params, flags, _ = calibration.estimate(calibration.moments(parents, end, pm))
                truncated += any(flags.values())
                estimates.append([params[name] for name in calibration.PARAMETERS])
            estimates = np.array(estimates)
            mean = estimates.mean(axis=0)
            se = estimates.std(axis=0, ddof=1) / np.sqrt(plates_per_arm)
            for index, name in enumerate(calibration.PARAMETERS):
                with self.subTest(arm=arm, parameter=name):
                    self.assertLess(abs(mean[index] - TRUTH[name]), 4 * se[index])
                    self.assertLess(abs(mean[index] - TRUTH[name]), 0.05 * TRUTH[name])
            self.assertEqual(truncated, 0)


class EquivalenceTests(unittest.TestCase):
    def test_null_gains_reproduces_simulate_exactly(self):
        cases = [(0, 5, 0.5, 0.07, 0.04, 0.02, 40, 20261202),
                 (1, 2, 0.8, 0.01, 0.06, 0.09, 30, 20261203),
                 (1, 7, 0.0, 0.0, 0.11, 0.08, 25, 5),
                 (0, 0, 1.0, 0.03, 0.0, 0.05, 20, 20261203)]
        for case in cases:
            with self.subTest(case=case):
                expected = simulate(*case)
                gain, gains = calibration.null_gains(*case)
                self.assertEqual(len(gains), case[6])
                ours = calibration.summarise_gains(gain, gains)
                self.assertEqual(set(ours), set(expected))
                for key in expected:
                    self.assertEqual(ours[key], expected[key], key)   # exact float equality
                setting = calibration.run_setting((calibration.ARMS[case[0]], case[1], "x",
                                                   dict(zip(calibration.PARAMETERS, case[2:6])),
                                                   case[6], case[7]))
                for key in expected:
                    self.assertEqual(setting[key], expected[key], key)

    def test_order_statistic_interval(self):
        lower, upper, coverage = calibration.order_ranks(2000)
        self.assertEqual((lower, upper), (1881, 1920))
        self.assertGreaterEqual(coverage, 0.95)
        lower, upper, coverage = calibration.order_ranks(20)
        self.assertIsNone(upper)    # with 20 draws no rank bounds the 95th percentile above


class TruncationTests(unittest.TestCase):
    def test_each_truncation_is_flagged_and_counted(self):
        moments = {"var_x": 0.01, "var_y": 0.01, "var_z": 0.02, "cov_xy": 0.012,
                   "cov_xz": 0.03, "cov_yz": 0.03, "var_founder": -0.001}
        params, flags, extra = calibration.estimate(moments)
        self.assertTrue(flags["error_variance"])       # var_y - cov_xy < 0
        self.assertTrue(flags["retention"])            # 0.06 / 0.04 > 1
        self.assertTrue(flags["founder_variance"])
        self.assertEqual(params["error_sd"], 0.0)
        self.assertEqual(params["retention"], 1.0)
        self.assertEqual(params["founder_sd"], 0.0)
        self.assertLess(extra["untruncated"]["error_variance"], 0)
        # a non-positive latent variance is flagged and takes retention to an edge, never hidden
        params, flags, _ = calibration.estimate({**moments, "var_y": 0.03, "var_z": 0.001})
        self.assertTrue(flags["latent_variance"] and flags["retention"])
        self.assertEqual(params["retention"], 1.0)

    def test_truncations_reach_the_report_and_the_decision(self):
        arm, boots = calibration.calibrate_arm("D", 20)
        counts = arm["truncation"]["bootstrap_counts"]
        self.assertEqual(sum(1 for b in boots for k in b[2] if b[2][k]), sum(counts.values()))
        for name in calibration.PARAMETERS:
            entry = arm["truncation"]["per_parameter"][name]
            self.assertEqual(entry["bootstrap_fraction"], entry["bootstrap_truncated"] / 20)
        fake = {a: {"truncation": {"resamples": 1000, "per_parameter": {
            name: {"point_truncated": False, "bootstrap_truncated": 0, "bootstrap_fraction": 0.0}
            for name in calibration.PARAMETERS}}} for a in calibration.ARMS}
        fake["S"]["truncation"]["per_parameter"]["error_sd"].update(bootstrap_truncated=51,
                                                                     bootstrap_fraction=0.051)
        verdict, reason = calibration.decide(fake, {})
        self.assertEqual(verdict, "no_record")
        self.assertIn("error_sd", reason)


class DeterminismTests(unittest.TestCase):
    def test_reduced_run_is_byte_identical(self):
        kwargs = dict(replicates=8, resamples=12, supplementary_vectors=2, supplementary_replicates=4,
                      windows=[("D", 5), ("S", 2), ("S", 7)], workers=1)
        first = calibration.dumps(calibration.run(**kwargs))
        second = calibration.dumps(calibration.run(**kwargs))
        self.assertEqual(first, second)
        report = json.loads(first)
        self.assertEqual(len(report["windows"]["S 7"]["settings"]), 18)
        self.assertIn(report["verdict"], ("no_record", "distinguishes", "does_not_distinguish"))


if __name__ == "__main__":
    unittest.main()
