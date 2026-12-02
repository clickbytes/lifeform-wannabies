"""Reproduce the v0.6.9 cross-condition two-transfer audit from Dryad 422652."""

import argparse
from collections import Counter, defaultdict
import hashlib
import math
from pathlib import Path
from statistics import median

from openpyxl import load_workbook
from openpyxl.utils import get_column_letter

from analysis_tables import write_table
from late_fr1 import map_location, unavailable
from transfer_history import history_window, source_pair
from vesicles import WELLS, generation_header, transfer_map


LOGS = {f"{condition}{rep}": (condition, 1440, 20 if condition == "FR" and rep == 1 else 10)
        for condition in ("FR", "FU", "UR", "UU") for rep in range(1, 4)}
LOGS.update({series: (series[:2], minutes, 5) for series, minutes in
             (("FR-30min", 30), ("FR-90min", 90), ("FR-5hr", 300), ("UU-30min", 30))})
REPAIRS = {
    ("FU3", "D", 3): ("drcode!H2", 2, 1, "C7', 'F6')", "('C7', 'F6')"),
    ("UR2", "D", 6): ("drcode!M49", 49, 0, "E6']", "E6'"),
}


def repair_cell(spec):
    address, target_row, index, raw, corrected = spec

    def apply(row, donor, recipients):
        pair = [donor, recipients]
        if row == target_row:
            if pair[index] != raw:
                raise ValueError(f"{address}: expected exact archived cell text for syntax repair")
            pair[index] = corrected
        return tuple(pair)

    return apply


def readings(sheet, arm, last, positional):
    rows = sheet.iter_rows(max_row=97, values_only=True)
    header = next(rows)
    plate = {}
    for well, *values in rows:
        if well not in WELLS or well in plate:
            raise ValueError(f"{sheet.title}: invalid well key {well!r}")
        plate[well] = [well, *values]
    if set(plate) != WELLS:
        raise ValueError(f"{sheet.title}: incomplete plate")
    columns, inferred, errors = {}, set(), {}
    if positional:
        populated = {i for row in plate.values() for i, value in enumerate(row) if i and value is not None}
        if populated != set(range(1, last + 2)):
            raise ValueError(f"{sheet.title}: populated columns do not match documented plate width")
        for gen in range(last + 1):
            i = gen + 1
            text = header[i] if i < len(header) else None
            if text is None:
                inferred.add(gen)
            elif generation_header(text) != (gen, arm):
                raise ValueError(f"{sheet.title}: conflicting header {text!r} in column {i + 1}")
            columns[gen] = i
    else:
        for gen in range(last + 1):
            matches = [i for i, cell in enumerate(header) if generation_header(cell) == (gen, arm)]
            if len(matches) == 1:
                columns[gen] = matches[0]
            else:
                errors[gen] = f"{sheet.title}: expected one G{gen}{arm} header, found {len(matches)}"
    values = {}
    for gen, col in columns.items():
        values[gen] = {}
        for well, row in plate.items():
            try:
                value = float(row[col])
            except (TypeError, ValueError, IndexError):
                value = math.nan
            values[gen][well] = value
    return values, columns, inferred, errors


def audit_arm(book, series, last, label, arm):
    positional = series.startswith(("FU", "FR-"))
    maps, sources, map_errors, repairs_used = {}, {}, {}, {}
    for g in range(last):
        sheet, column = map_location(label, g)
        spec = REPAIRS.get((series, arm, g))
        repair = repair_cell(spec) if spec else None
        try:
            forward = transfer_map(book[sheet], g, arm, repair=repair)
            reverse = source_pair(book[sheet], arm, g, column, repair=repair)
            if {w: d for d, ws in forward.items() for w in ws} != reverse:
                raise ValueError("forward and reverse maps disagree")
        except (KeyError, ValueError, SyntaxError, TypeError) as exc:
            map_errors[g] = f"{sheet} G{g}→G{g+1}: {exc}"
        else:
            maps[g], sources[g] = forward, reverse
            if spec:
                repairs_used[g] = spec[0]
    try:
        reads, cols, inferred, read_errors = readings(book[label + "data"], arm, last, positional)
        if positional and any(g in map_errors for g in (0, last - 1)):
            raise ValueError("map endpoints do not independently confirm the positional reading block")
    except (KeyError, ValueError) as exc:
        reads, cols, inferred = {}, {}, set()
        read_errors = dict.fromkeys(range(last + 1), str(exc))
    detail = []
    for g in range(last - 1):
        reasons = [map_errors[k] for k in (g, g + 1) if k in map_errors]
        reasons.extend(read_errors[k] for k in range(g, g + 3) if k in read_errors)
        if reasons:
            row = unavailable(g, " | ".join(dict.fromkeys(reasons)))
        else:
            row = history_window(g, maps, reads, sources)
        stage = "new"
        if series in ("FR1", "FR2", "FR3"):
            stage = "transition" if series == "FR1" and g == 9 else (
                "late_FR1_reference" if series == "FR1" and g >= 10 else "early_FR_reference")
        detail.append(dict(scope=stage, inferred_headers=" ".join(
            f"G{k}" for k in range(g, g + 3) if k in inferred),
            syntax_repairs=" ".join(repairs_used[k] for k in (g, g + 1) if k in repairs_used)) | row)
    counts = Counter(row["status"] for row in detail)
    ok = counts.pop("ok", 0)
    overview = dict(
        readings_sheet=label + "data",
        used_columns=" ".join(f"G{g}={get_column_letter(i+1)}" + ("*" if g in inferred else "")
                              for g, i in sorted(cols.items())),
        map_sheets=" / ".join(dict.fromkeys(map_location(label, g)[0] for g in range(last))),
        syntax_repairs=" ".join(repairs_used.values()),
        checked_maps=len(maps), expected_windows=len(detail),
        unavailable_reasons=" | ".join(f"{n} × {reason}" for reason, n in sorted(counts.items())),
        evaluated_windows=ok,
    )
    return overview, detail


def aggregate(detail):
    groups = defaultdict(list)
    for row in detail:
        groups[(row["condition"], row["nominal_minutes"], row["scope"], row["arm"])].append(row)
    summary = []
    for (condition, minutes, scope, arm), candidates in sorted(groups.items()):
        evaluated = [row for row in candidates if row["status"] == "ok"]
        shifts = [row["rmse_reduction"] for row in evaluated]
        labelled = [row["rmse_reduction"] for row in evaluated if not row["inferred_headers"]]
        summary.append(dict(
            condition=condition, nominal_minutes=minutes, scope=scope, arm=arm,
            series=len({row["series"] for row in candidates}),
            expected=len(candidates), evaluated=len(shifts),
            improved=sum(v > 0 for v in shifts), median_reduction=median(shifts) if shifts else None,
            min_reduction=min(shifts, default=None), max_reduction=max(shifts, default=None),
            labelled_median_reduction=median(labelled) if labelled else None,
            labelled_evaluated=len(labelled), labelled_improved=sum(v > 0 for v in labelled),
        ))
    return summary


def analyse(folder, output):
    audit, detail = [], []
    for series, (condition, minutes, last) in sorted(LOGS.items()):
        path = folder / f"{series}_log.xlsx"
        book = load_workbook(path, read_only=True, data_only=True)
        try:
            for label, arm in (("dr", "D"), ("sel", "S")):
                key = dict(series=series, condition=condition, nominal_minutes=minutes, arm=arm)
                overview, windows = audit_arm(book, series, last, label, arm)
                audit.append(key | dict(file=path.name, sha256=hashlib.sha256(path.read_bytes()).hexdigest())
                             | overview)
                detail.extend(key | row for row in windows)
        finally:
            book.close()
    output.mkdir(parents=True, exist_ok=True)
    write_table(output / "log-inventory.tsv", audit)
    write_table(output / "two-transfers.tsv", detail)
    write_table(output / "condition-summary.tsv", aggregate(detail))


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("folder", type=Path)
    cli.add_argument("output", type=Path)
    args = cli.parse_args()
    analyse(args.folder, args.output)
