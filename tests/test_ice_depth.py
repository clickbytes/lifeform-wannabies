import importlib.util
import unittest
from pathlib import Path

try:
    import numpy
except ImportError:
    numpy = None


ROOT = Path(__file__).resolve().parents[1] / "simulations" / "ice-grain"


def load(name):
    spec = importlib.util.spec_from_file_location(name, ROOT / (name + ".py"))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


@unittest.skipUnless(numpy is not None, "instrument sweep requires NumPy")
class IceDepth(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.response = load("depth_response")
        cls.baseline = load("model")

    def test_ideal_limit_and_controls(self):
        for n in self.response.BINS:
            for h in (0, *self.response.DEPTHS, 10000):
                for mixed in (0, 0.9, 1):
                    observed = self.response.ideal(n, h, mixed)
                    original = self.baseline.simulate(n, h/10000, mixed)
                    numpy.testing.assert_allclose(observed, list(original.values()), atol=1e-14)

    def test_clamping_and_recovery(self):
        for depth, expected in ((0, [0.75, 0.25, 0, 0]), (10000, [0, 0, 0.25, 0.75])):
            # Move by slightly more than one bin so both terminal boundaries
            # are tested without an exact inward edge tie.
            fractions, total = self.response.observe(4, depth, 0, 0, 2501, 0, 1)
            numpy.testing.assert_allclose(fractions, expected)
            self.assertAlmostEqual(total, 1)
        fractions, total = self.response.observe(10, 900, 200, 0, 0, 0, 0.9)
        shallow = (0.91**3 - 0.90**3) / (0.91**3 - 0.89**3)
        numpy.testing.assert_allclose(fractions[:2], [shallow, 1 - shallow])
        self.assertAlmostEqual(total, 0.9)

    def test_mass_and_overlap(self):
        for n, depth, width, blur in self.response.settings():
            grains = self.response.grains(n, depth, width, blur)
            for name, h, uniform, shift, gain, total, fractions in grains:
                self.assertAlmostEqual(sum(fractions), 1)
                self.assertGreaterEqual(min(fractions), 0)
                self.assertTrue(0.9 - 1e-14 <= total <= 1.1 + 1e-14)
        for row in list(self.response.response_rows())[1:]:
            if row[4] == "segregation_allowed":
                self.assertEqual(row[-1], 0)
