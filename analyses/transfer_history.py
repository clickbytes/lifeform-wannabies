"""Evaluate two-transfer predictions and plate-block controls on the archived FR logs."""
import argparse
from ast import literal_eval
from collections import defaultdict
from pathlib import Path

import numpy as np
from openpyxl import load_workbook

from analysis_tables import write_table
from transfer_controls import prediction_error
from vesicles import WELLS, generation_header, measurements, transfer_map


def position(well):
    return ord(well[0]) - ord("A") + 1, int(well[1:])


def source_pair(sheet, arm, gen, column, *, repair=None):
    """Read a specified pair directly, independently of header-based discovery."""
    rows = sheet.iter_rows(min_col=column, max_col=column + 1, values_only=True)
    headers = next(rows)
    for offset, label in enumerate(headers):
        if generation_header(label) != (gen + offset, arm):
            raise ValueError(f"{sheet.title}: unexpected header in column {column + offset}")
    lookup = {}
    for row_number, (donor, recipients) in enumerate(rows, 2):
        if repair is not None:
            donor, recipients = repair(row_number, donor, recipients)
        if donor is None and recipients is None:
            continue
        if not isinstance(donor, str) or not isinstance(recipients, str):
            raise ValueError(f"{sheet.title} G{gen}: incomplete donor/recipient cell pair")
        donor = donor.strip("' ")
        for well in literal_eval(recipients):
            if well in lookup or donor not in WELLS:
                raise ValueError(f"{sheet.title} G{gen}: invalid source edge {donor} to {well}")
            lookup[well] = donor
    if set(lookup) != WELLS:
        raise ValueError(f"{sheet.title} G{gen}: incomplete source plate")
    return lookup


def source_parents(sheet, arm):
    """Independently read the first ten map pairs on the original sheet."""
    return [source_pair(sheet, arm, gen, 2 * gen + 1) for gen in range(10)]


def family_rmse(design, outcome, families):
    residuals = np.empty(len(outcome))
    for family in np.unique(families):
        held = families == family
        fit, _, rank, _ = np.linalg.lstsq(design[~held], outcome[~held], rcond=None)
        if rank != design.shape[1]:
            raise ValueError(f"rank-deficient fit holding out family {family}")
        residuals[held] = outcome[held] - design[held] @ fit
    return np.sqrt(np.mean(residuals**2))


def history_window(gen, maps, reads, source):
    earlier = {child: donor for donor, children in maps[gen].items() for child in children}
    pairs = maps[gen + 1]
    wells = sorted(pairs)
    families = np.array([earlier[w] for w in wells])
    # Trace the fitted rows forward, then independently trace each final well backward.
    reconstructed = {last: (earlier[mid], mid) for mid in wells for last in pairs[mid]}
    expected = {last: (source[gen][source[gen + 1][last]], source[gen + 1][last])
                for last in WELLS}
    if reconstructed != expected:
        raise ValueError(f"G{gen} to G{gen + 2}: joined branches disagree with source cells")

    outcome = np.array([np.mean([reads[gen + 2][c] for c in pairs[w]]) for w in wells])
    mid = [reads[gen + 1][w] for w in wells]
    base = np.column_stack((np.ones(len(wells)), mid, [position(w) for w in wells]))
    extended = np.column_stack((base, [reads[gen][family] for family in families]))
    row = dict(first_generation=gen, last_generation=gen + 2, families=len(set(families)),
               branches=len(wells), final_wells_checked=len(expected), base_rmse=None,
               extended_rmse=None, rmse_reduction=None, status="ok")
    if not (np.isfinite(extended).all() and np.isfinite(outcome).all()):
        row["status"] = "missing or nonfinite absorbance in mapped branch"
        return row
    try:
        base_error = family_rmse(base, outcome, families)
        extended_error = family_rmse(extended, outcome, families)
    except ValueError as exc:
        row["status"] = str(exc)
    else:
        row.update(base_rmse=base_error, extended_rmse=extended_error,
                   rmse_reduction=base_error - extended_error)
    return row


def donor_blocks(wells):
    blocks = defaultdict(list)
    for i, well in enumerate(wells):
        row, col = position(well)
        blocks[(row - 1) // 2, (col - 1) // 3].append(i)
    return [np.array(indices) for _, indices in sorted(blocks.items()) if len(indices) >= 2]


def spatial_round(gen, pairs, reads, unrestricted_rng, local_rng):
    wells = sorted(pairs)
    x = np.array([reads[gen][w] for w in wells])
    y = np.array([np.mean([reads[gen + 1][c] for c in pairs[w]]) for w in wells])
    blocks = donor_blocks(wells)
    row = dict(donor_generation=gen, donors=len(wells), swappable=sum(map(len, blocks)),
               mean_rmse=None, donor_rmse=None, unrestricted_median=None,
               unrestricted_as_good_of_999=None, local_median=None, local_as_good_of_999=None,
               status="ok")
    if not (np.isfinite(x).all() and np.isfinite(y).all()):
        row["status"] = "missing or nonfinite absorbance in mapped pair"
        return row
    real = prediction_error(x, y)
    unrestricted = [prediction_error(unrestricted_rng.permutation(x), y) for _ in range(999)]
    local = np.empty(999)
    shuffled = x.copy()
    for draw in range(len(local)):
        for indices in blocks:
            shuffled[indices] = x[local_rng.permutation(indices)]
        local[draw] = prediction_error(shuffled, y)
    row.update(mean_rmse=prediction_error(np.zeros_like(x), y), donor_rmse=real,
               unrestricted_median=np.median(unrestricted),
               unrestricted_as_good_of_999=np.count_nonzero(unrestricted <= real),
               local_median=np.median(local), local_as_good_of_999=np.count_nonzero(local <= real))
    return row


def analyse(folder, output):
    history, spatial = [], []
    unrestricted_rng = np.random.default_rng(20261202)
    local_rng = np.random.default_rng(20261202)
    for series in ("FR1", "FR2", "FR3"):
        book = load_workbook(folder / f"{series}_log.xlsx", read_only=True, data_only=True)
        try:
            for label, arm in (("dr", "D"), ("sel", "S")):
                key = dict(series=series, arm=arm)
                reads = measurements(book[label + "data"], arm, allow_missing=True)
                sheet = book[label + "code"]
                maps = [transfer_map(sheet, gen, arm) for gen in range(10)]
                source = source_parents(sheet, arm)
                for gen, pairs in enumerate(maps):
                    edges = {c: d for d, children in pairs.items() for c in children}
                    if edges != source[gen]:
                        raise ValueError(f"{series} {arm} G{gen}: map disagrees with source cells")
                    spatial.append(key | spatial_round(gen, pairs, reads, unrestricted_rng, local_rng))
                for gen in range(9):
                    history.append(key | history_window(gen, maps, reads, source))
        finally:
            book.close()
    output.mkdir(parents=True, exist_ok=True)
    write_table(output / "two-transfers.tsv", history)
    write_table(output / "spatial-shuffles.tsv", spatial)


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("folder", type=Path, help="directory containing FR1_log.xlsx through FR3_log.xlsx")
    cli.add_argument("output", type=Path, help="destination for the two tab-separated tables")
    args = cli.parse_args()
    analyse(args.folder, args.output)
