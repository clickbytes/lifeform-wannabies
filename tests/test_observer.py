import sys
import unittest
from fractions import Fraction
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))

from observer import Observation, caught_fraction, percent, reference_cases  # noqa: E402


def obs(*times, place="surface", duration=0):
    return [Observation(t, place, duration) for t in times]


class ReferenceCases(unittest.TestCase):
    def test_exact_values_and_rounding(self):
        (_, a), (_, b), (_, c) = reference_cases()
        self.assertEqual(a, Fraction(1, 6))
        self.assertEqual(b, Fraction(1, 15))
        self.assertEqual(c, Fraction(0))
        self.assertEqual([percent(x) for x in (a, b, c)], ["16.7", "6.7", "0.0"])

    def test_same_count_different_coverage(self):
        spread = caught_fraction(180, 10, obs(0, 60, 120), "surface")
        bunched = caught_fraction(180, 10, obs(0, 1, 2), "surface")
        self.assertGreater(spread, bunched)


class Behaviour(unittest.TestCase):
    def test_wrap_around(self):
        # Reading at 179 sees traces starting in (169, 179]; reading at 1 sees
        # (-9, 1], which wraps. Check the wrap with a single late reading.
        self.assertEqual(caught_fraction(180, 10, obs(1), "surface"), Fraction(1, 18))
        self.assertEqual(caught_fraction(180, 10, obs(179), "surface"), Fraction(1, 18))
        # Reading at 0 reaches back to start times 171..180.
        self.assertEqual(caught_fraction(10, 3, obs(0), "surface"), Fraction(3, 10))

    def test_trace_at_least_a_cycle(self):
        self.assertEqual(caught_fraction(180, 180, obs(5), "surface"), 1)
        self.assertEqual(caught_fraction(180, 500, obs(5), "surface"), 1)
        self.assertEqual(caught_fraction(180, 500, obs(5), "rock"), 0)

    def test_zero_duration_trace(self):
        self.assertEqual(caught_fraction(180, 0, obs(0, 60), "surface"), 0)
        # A point trace is seen by an exposure of positive length.
        self.assertEqual(caught_fraction(180, 0, obs(10, duration=9), "surface"), Fraction(1, 20))

    def test_overlap_counted_once(self):
        self.assertEqual(caught_fraction(180, 10, obs(5, 5), "surface"), Fraction(1, 18))
        self.assertEqual(caught_fraction(180, 10, obs(0, 5), "surface"), Fraction(15, 180))

    def test_exposure_widens_catch(self):
        self.assertEqual(caught_fraction(180, 10, obs(50, duration=20), "surface"), Fraction(30, 180))

    def test_exposure_covering_cycle(self):
        self.assertEqual(caught_fraction(60, 1, obs(0, duration=60), "surface"), 1)

    def test_no_observations(self):
        self.assertEqual(caught_fraction(180, 10, [], "surface"), 0)

    def test_places_are_labels(self):
        mixed = [Observation(0, "surface"), Observation(100, "rock")]
        self.assertEqual(caught_fraction(180, 10, mixed, "rock"), Fraction(1, 18))
        self.assertEqual(caught_fraction(180, 10, mixed, "deep"), 0)

    def test_tuples_and_floats_accepted(self):
        self.assertEqual(caught_fraction(180.0, 10.5, [(0.5, "x", 0)], "x"), Fraction(21, 360))


class BadInput(unittest.TestCase):
    def assertRejects(self, message, *args, **kw):
        with self.assertRaises(ValueError) as cm:
            caught_fraction(*args, **kw)
        self.assertIn(message, str(cm.exception))

    def test_negative_trace_duration(self):
        self.assertRejects("trace duration must not be negative", 180, -1, obs(0))

    def test_zero_cycle(self):
        self.assertRejects("cycle length must be positive", 0, 10, obs(0))

    def test_time_outside_cycle(self):
        self.assertRejects("outside the cycle", 180, 10, obs(180))
        self.assertRejects("outside the cycle", 180, 10, obs(-1))

    def test_negative_exposure(self):
        self.assertRejects("duration must not be negative", 180, 10, obs(0, duration=-2))

    def test_not_a_number(self):
        self.assertRejects("must be a number", 180, "ten", obs(0))


if __name__ == "__main__":
    unittest.main()
