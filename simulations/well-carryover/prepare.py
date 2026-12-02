"""Rebuild the FR2 extract from the original Dryad workbook."""

import argparse
import csv
import hashlib
import io
from pathlib import Path
import sys

from openpyxl import load_workbook

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[1] / "analyses"))
from transfer_history import source_parents
from vesicles import WELLS, measurements, transfer_map

WORKBOOK_SHA = "fddf328c71d8b8f5afd3f4836c6923c6fcce3693ae2a6efeeb63cf8be870666b"


def extract(path):
    if hashlib.sha256(path.read_bytes()).hexdigest() != WORKBOOK_SHA:
        raise ValueError("unexpected FR2 workbook checksum")
    book = load_workbook(path, data_only=True)
    stream = io.StringIO()
    writer = csv.writer(stream, lineterminator="\n")
    writer.writerow(("arm", "generation", "well", "parent", "endpoint", "pre_feed"))
    try:
        for arm, prefix in (("D", "dr"), ("S", "sel")):
            data, code = book[prefix + "data"], book[prefix + "code"]
            ends = measurements(data, arm)
            parents = source_parents(code, arm)
            for g, expected in enumerate(parents):
                mapped = {child: donor for donor, children in transfer_map(code, g, arm).items() for child in children}
                if mapped != expected:
                    raise ValueError(f"inconsistent maps in {arm} G{g}")
            header, *plate = list(data.values)[:97]
            row_by_well = {row[0]: row for row in plate}
            for g in range(11):
                label_arm = "S" if (arm, g) == ("D", 7) else arm
                label = f"24G{g}{label_arm}PM"
                if 1 <= g <= 9 and header.count(label) != 1:
                    raise ValueError(f"missing or duplicate {label} on {data.title}")
                col = header.index(label) if label in header else None
                for well in sorted(WELLS):
                    pm = "" if col is None else float(row_by_well[well][col])
                    writer.writerow((arm, g, well, parents[g-1][well] if g else "", ends[g][well], pm))
    finally:
        book.close()
    return stream.getvalue().encode("utf-8")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("workbook", type=Path)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    data = extract(args.workbook)
    target = HERE / "fr2.csv"
    if args.check:
        if target.read_text(encoding="utf-8") != data.decode("utf-8"):
            parser.exit(1, "FR2 extract differs from the original workbook\n")
    else:
        target.write_bytes(data)
