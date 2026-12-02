import sys
import unittest
from pathlib import Path
from unittest.mock import patch

try:
    import numpy as np
    from openpyxl import Workbook
except ImportError as exc:
    raise unittest.SkipTest("Transfer tests require NumPy and openpyxl") from exc

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "analyses"))
from late_fr1 import map_location
from transfer_conditions import REPAIRS, readings, repair_cell
from transfer_history import family_rmse, history_window, source_pair
from vesicles import WELLS, measurements, transfer_map


class TransferHistoryTests(unittest.TestCase):
    def test_map_repairs_are_limited_to_exact_cells(self):
        fix = repair_cell(REPAIRS[("FU3", "D", 3)])
        self.assertEqual(fix(2, "G5'", "C7', 'F6')"), ("G5'", "('C7', 'F6')"))
        self.assertEqual(fix(3, "G5'", "C7', 'F6')"), ("G5'", "C7', 'F6')"))
        with self.assertRaisesRegex(ValueError, "drcode!H2"):
            fix(2, "G5'", "C8', 'F6')")

    def test_position_inference_requires_exact_plate_shape_and_matching_headers(self):
        sheet = Workbook().active
        sheet.append([None, "g0d", None, "g2d"])
        for well in sorted(WELLS):
            sheet.append([well, 0.1, 0.2, 0.3])
        values, columns, inferred, errors = readings(sheet, "D", 2, positional=True)
        self.assertEqual((columns, inferred, errors), ({0: 1, 1: 2, 2: 3}, {1}, {}))
        self.assertEqual(values[1]["A1"], 0.2)
        _, _, inferred, errors = readings(sheet, "D", 2, positional=False)
        self.assertEqual(inferred, set())
        self.assertIn("G1D header", errors[1])
        sheet["C1"] = "G1D-F"
        with self.assertRaisesRegex(ValueError, "conflicting header"):
            readings(sheet, "D", 2, positional=True)
        sheet["E2"] = 0.4
        with self.assertRaisesRegex(ValueError, "documented plate width"):
            readings(sheet, "D", 2, positional=True)

    def test_measurements_skip_auxiliary_columns(self):
        sheet = Workbook().active
        sheet.append([None, "21G10D-PM", "21G10D", "21G10D-F", "aux21G10D", "21G10S"])
        for well in sorted(WELLS):
            sheet.append([well, 111, 0.4, 222, 333, 444])
        self.assertEqual(measurements(sheet, "D", generations=[10]), {10: dict.fromkeys(WELLS, 0.4)})

    def test_map_pair_joins_by_well_across_g13(self):
        book = Workbook()
        wells = sorted(WELLS)
        sources, maps = {}, {}
        for gen in (12, 13):
            sheet_name, col = map_location("dr", gen)
            sheet = book.create_sheet(sheet_name)
            sheet.cell(1, col, f"21G{gen}D")
            sheet.cell(1, col + 1, f"21G{gen + 1}D")
            children = wells if gen == 12 else wells[::-1]
            for i, donor in enumerate(wells[:48] if gen == 12 else wells[:48][::-1]):
                sheet.cell(i + 2, col, donor)
                sheet.cell(i + 2, col + 1, str(tuple(children[2*i:2*i+2])))
            maps[gen] = transfer_map(sheet, gen, "D")
            sources[gen] = source_pair(sheet, "D", gen, col)
        reads = {g: {w: (i * i % 101) / 100 for i, w in enumerate(wells)}
                 for g in (12, 13, 14)}
        result = history_window(12, maps, reads, sources)
        self.assertEqual(result["status"], "ok")
        self.assertEqual((result["final_wells_checked"], result["branches"], result["families"]),
                         (96, 48, 24))
        final = next(iter(sources[13]))
        sources[13][final] = wells[0]
        with self.assertRaisesRegex(ValueError, "joined branches disagree"):
            history_window(12, maps, reads, sources)

    def test_family_fold_withholds_both_siblings(self):
        families = np.array(["A1", "B1", "A1", "C1", "B1", "D1"])
        design = np.ones((6, 1))
        outcome = np.arange(6.0)
        fit = np.linalg.lstsq
        with patch("transfer_history.np.linalg.lstsq", wraps=fit) as solver:
            actual = family_rmse(design, outcome, families)
        expected = []
        for family, call in zip(np.unique(families), solver.call_args_list, strict=True):
            held = families == family
            np.testing.assert_array_equal(call.args[1], outcome[~held])
            expected.extend(outcome[held] - outcome[~held].mean())
        self.assertAlmostEqual(actual, np.sqrt(np.mean(np.square(expected))))
