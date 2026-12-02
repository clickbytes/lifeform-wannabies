"""Reproduce the observed and passive-null FR2 window table."""

import argparse
import csv
import io
import json
import math
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path.insert(0, str(ROOT))
from model import errors, plates, simulate, window


def parameters():
    scenario = json.loads((HERE / "example.json").read_bytes())
    return {name: binding["value"] for name, binding in scenario["models"]["well-carryover"].items()}


def sensitivity():
    params = parameters()
    stream = io.StringIO()
    writer = csv.writer(stream, delimiter="\t", lineterminator="\n")
    writer.writerow(("retention", "error_sd", "observed_gain", "null_p05", "null_median", "null_p95", "above_p95"))
    for retention in (0.25, 0.5, 0.75):
        for error_sd in (0.01, 0.02, 0.04):
            null = simulate(**{**params, "retention": retention, "error_sd": error_sd})
            writer.writerow([retention, error_sd, *[f"{null[k]:.9f}" for k in
                             ("observed_gain", "null_p05", "null_median", "null_p95", "above_p95")]])
    return stream.getvalue()


def benchmark():
    with (ROOT / "iterations/v0.6.7/two-transfers.tsv").open(encoding="utf-8") as file:
        old = {(r["arm"], int(r["first_generation"])): r for r in csv.DictReader(file, delimiter="\t")
               if r["series"] == "FR2"}
    params = parameters()
    fields = ("arm", "first", "last", "families", "branches", "final_wells", "status",
              "base", "extended", "gain", "pm_base", "pm_extended", "pm_gain",
              "null_p05", "null_median", "null_p95", "above_p95")
    stream = io.StringIO()
    writer = csv.DictWriter(stream, fieldnames=fields, restval="NA", delimiter="\t", lineterminator="\n")
    writer.writeheader()
    for arm_index, arm in enumerate(("D", "S")):
        parents, end, pm = plates(arm)
        for g in range(9):
            layout = window(parents, g)
            row = dict(arm=arm, first=g, last=g+2, families=len(set(layout[2])),
                       branches=len(layout[1]), final_wells=layout[0].size)
            a, b = errors(g, layout, end)
            previous = old[arm, g]
            for value, key in ((a, "base_rmse"), (b, "extended_rmse")):
                if not math.isclose(value, float(previous[key]), rel_tol=0, abs_tol=1e-10):
                    raise ValueError(f"{arm} G{g}: does not reproduce {key} in v0.6.7")
            row.update(base=a, extended=b, gain=a-b)
            if g == 8:
                row["status"] = "excluded: final G10 has no pre-feed reading"
            else:
                a, b = errors(g, layout, end, pm)
                null = simulate(**{**params, "arm": arm_index, "first": g})
                row.update(status="ok", pm_base=a, pm_extended=b, pm_gain=a-b,
                           **{key: null[key] for key in ("null_p05", "null_median", "null_p95", "above_p95")})
            writer.writerow({key: f"{v:.9f}" if isinstance(v, float) else v for key, v in row.items()})
    return stream.getvalue()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="compare with the saved benchmark")
    parser.add_argument("--sensitivity", action="store_true", help="vary retention and error in selection G5–G7")
    args = parser.parse_args()
    report = sensitivity() if args.sensitivity else benchmark()
    if args.check:
        filename = "sensitivity.tsv" if args.sensitivity else "benchmark.tsv"
        if report != (HERE / filename).read_text(encoding="utf-8"):
            parser.exit(1, "FR2 benchmark differs\n")
    else:
        sys.stdout.write(report)
