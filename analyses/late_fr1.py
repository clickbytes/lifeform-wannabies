"""Reproduce the v0.6.8 late FR1 and transition comparisons from Dryad."""

import argparse
import hashlib
from pathlib import Path

from openpyxl import load_workbook

from analysis_tables import write_table
from transfer_history import history_window, source_pair
from vesicles import WELLS, measurements, transfer_map


FR1_SHA256 = "40abcad0cf41b02c7fa2ea1d0ba36a8666fb0e5942b7edd62abbc2e59d706610"


def map_location(label, generation):
    split = 13
    return (label + "code cont", 2 * (generation - split) + 1) if generation >= split else (
        label + "code", 2 * generation + 1)


def load_maps(book, label, arm):
    maps, sources, errors = {}, {}, {}
    for generation in range(20):
        sheet, column = map_location(label, generation)
        try:
            mapping = transfer_map(book[sheet], generation, arm)
            source = source_pair(book[sheet], arm, generation, column)
            if {w: d for d, ws in mapping.items() for w in ws} != source:
                raise ValueError("map disagrees with source cells")
        except (KeyError, ValueError, SyntaxError, TypeError) as exc:
            errors[generation] = f"{sheet} G{generation}→G{generation + 1}: {exc}"
        else:
            maps[generation], sources[generation] = mapping, source
    return maps, sources, errors


def founder_counts(sources):
    founders = {0: {w: w for w in WELLS}}
    for generation, source in sorted(sources.items()):
        if generation not in founders:
            break
        founders[generation + 1] = {
            recipient: founders[generation][donor] for recipient, donor in source.items()
        }
    return founders


def unavailable(generation, reason):
    return dict(first_generation=generation, last_generation=generation + 2, families=None,
                branches=None, final_wells_checked=None, base_rmse=None, extended_rmse=None,
                rmse_reduction=None, status=reason)


def analyse(workbook, output):
    if hashlib.sha256(workbook.read_bytes()).hexdigest() != FR1_SHA256:
        raise ValueError("FR1 workbook differs from the checksum-verified Dryad version")
    rows = []
    book = load_workbook(workbook, read_only=True, data_only=True)
    try:
        for label, arm in (("dr", "D"), ("sel", "S")):
            maps, sources, errors = load_maps(book, label, arm)
            founders = founder_counts(sources)
            # Keep failures local to windows which actually use a broken generation.
            reads, read_errors = {}, {}
            for generation in range(9, 21):
                try:
                    reads.update(measurements(book[label + "data"], arm, allow_missing=True,
                                              generations=(generation,)))
                except (KeyError, ValueError) as exc:
                    read_errors[generation] = str(exc)
            for generation in range(9, 19):
                reasons = [errors[g] for g in (generation, generation + 1) if g in errors]
                reasons.extend(read_errors[g] for g in range(generation, generation + 3)
                               if g in read_errors)
                row = (unavailable(generation, " | ".join(reasons)) if reasons
                       else history_window(generation, maps, reads, sources))
                represented = None
                if generation + 1 in founders and generation + 1 in maps:
                    represented = len({founders[generation + 1][mid] for mid in maps[generation + 1]})
                rows.append(dict(series="FR1", arm=arm,
                                 scope="transition" if generation == 9 else "main")
                            | row | dict(g0_founders=represented))
    finally:
        book.close()
    output.parent.mkdir(parents=True, exist_ok=True)
    write_table(output, rows)


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("workbook", type=Path)
    cli.add_argument("output", type=Path)
    args = cli.parse_args()
    analyse(args.workbook, args.output)
