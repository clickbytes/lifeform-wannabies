"""The connected-component labeller of the film measurements.

analyses/film_breakup.py labels 4-connected components of a mask, and both saved
film measurements depend on it: the counts of objects per frame, their areas, and
whether one touches the panel border. The labeller was rewritten to find each
row's runs from one difference over the whole panel rather than by scanning every
column, which made the two scripts about five times faster. It must label exactly
as before, so the properties the rest of the code relies on are checked here
against an independent flood fill, on shapes chosen to break a run-based
labeller: a U whose arms join only at the bottom, a spiral, diagonal touching
that must NOT join, and a row-long run.

The film itself is not in the repository, so its saved SHA-256 cannot be checked
here. cards/OC-0002.md records both, and the README gives the command.
"""

import unittest
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "analyses"))

try:
    import numpy as np
    from film_breakup import components, runs_of
except ImportError as error:  # pragma: no cover - reported, not skipped silently
    raise unittest.SkipTest(f"needs NumPy: {error}") from error


def flood_labels(mask):
    """Label 4-connected components by flood fill, numbered by first appearance.

    This is the independent reference: a different algorithm, in the order a
    reader would write it, giving label 1 to the component whose first pixel
    comes first in row-major order.
    """
    rows, cols = mask.shape
    out = np.zeros(mask.shape, dtype=np.int32)
    nextLabel = 1
    for y in range(rows):
        for x in range(cols):
            if not mask[y, x] or out[y, x]:
                continue
            stack = [(y, x)]
            out[y, x] = nextLabel
            while stack:
                cy, cx = stack.pop()
                for dy, dx in ((-1, 0), (1, 0), (0, -1), (0, 1)):
                    ny, nx = cy + dy, cx + dx
                    if 0 <= ny < rows and 0 <= nx < cols and mask[ny, nx] and not out[ny, nx]:
                        out[ny, nx] = nextLabel
                        stack.append((ny, nx))
            nextLabel += 1
    return out


def grid(*lines):
    """A mask from rows of '.' and '#'."""
    return np.array([[c == "#" for c in line] for line in lines], dtype=bool)


SHAPES = {
    "empty": grid("....", "....").copy(),
    "single": grid(".#..", "...."),
    "full_row": grid("####", "...."),
    # Two runs on the top row that the bottom row joins into one component.
    "u_shape": grid("#..#", "#..#", "####"),
    # Diagonal contact must not join: these are two components, not one.
    "diagonal": grid("#...", ".#..", "..#."),
    "spiral": grid("#####", "....#", "###.#", "#...#", "#####"),
    # Three separate runs on one row, and a second row joining only the last two.
    "partial_join": grid("#.#.#", "...##"),
    "two_rows_apart": grid("##..", "....", "..##"),
}


class Labelling(unittest.TestCase):
    def test_matches_an_independent_flood_fill(self):
        for name, mask in SHAPES.items():
            with self.subTest(shape=name):
                np.testing.assert_array_equal(components(mask), flood_labels(mask))

    def test_matches_on_random_masks(self):
        """Random masks at several densities, including ones that are mostly set."""
        rng = np.random.default_rng(20261203)
        for density in (0.05, 0.2, 0.5, 0.8):
            for trial in range(12):
                mask = rng.random((17, 23)) < density
                with self.subTest(density=density, trial=trial):
                    np.testing.assert_array_equal(components(mask), flood_labels(mask))

    def test_labels_are_consecutive_from_one(self):
        mask = SHAPES["partial_join"]
        labels = components(mask)
        found = sorted(set(labels.ravel().tolist()) - {0})
        self.assertEqual(found, list(range(1, len(found) + 1)))
        self.assertEqual((labels > 0).sum(), int(mask.sum()))

    def test_background_only(self):
        labels = components(np.zeros((4, 5), dtype=bool))
        self.assertEqual(labels.max(), 0)
        self.assertEqual(labels.shape, (4, 5))


class Runs(unittest.TestCase):
    def test_runs_are_row_major_and_half_open(self):
        row, start, end = runs_of(grid("#.##.", ".....", "####."))
        self.assertEqual(row.tolist(), [0, 0, 2])
        self.assertEqual(start.tolist(), [0, 2, 0])
        self.assertEqual(end.tolist(), [1, 4, 4])

    def test_a_run_never_straddles_two_rows(self):
        """A row ending set and the next beginning set are two runs, not one."""
        row, start, end = runs_of(grid("..##", "##.."))
        self.assertEqual(row.tolist(), [0, 1])
        self.assertEqual(start.tolist(), [2, 0])
        self.assertEqual(end.tolist(), [4, 2])

    def test_a_full_row(self):
        row, start, end = runs_of(grid("###"))
        self.assertEqual((row.tolist(), start.tolist(), end.tolist()), ([0], [0], [3]))

    def test_runs_agree_with_the_mask(self):
        rng = np.random.default_rng(7)
        mask = rng.random((11, 13)) < 0.4
        rebuilt = np.zeros_like(mask)
        for y, a, b in zip(*(v.tolist() for v in runs_of(mask))):
            self.assertTrue(mask[y, a:b].all())
            rebuilt[y, a:b] = True
        np.testing.assert_array_equal(rebuilt, mask)


if __name__ == "__main__":
    unittest.main()
