"""Fit three synthetic standards, then score the reserved thickness."""
import argparse
import csv
import io
import json
import sys
from itertools import product
from pathlib import Path

import numpy as np

from depth_response import displaced


ROOT = Path(__file__).resolve().parent
STANDARDS = (("uniform", 0, 1), ("exposed", 0, 0), ("training", 1800, 0),
             ("withheld", 3200, 0))
GRID = list(product(range(200, 501, 50), range(-100, 101, 50),
                    (np.arange(9) + 36) / 40))


def standards(blur, offset, recovery, weights):
    shapes, totals = [], []
    for _, depth, bulk in STANDARDS:
        end = 10000 if bulk else depth
        mass = sum(w * displaced(10, depth, end, offset+d)
                   for w, d in zip(weights, (-blur, 0, blur)))
        mass[:5] *= recovery
        totals.append(mass.sum())
        shapes.append(mass/mass.sum())
    return np.array(shapes), totals


def fit(training, library):
    loss = np.max(abs(library[:, :3] - training), axis=(1, 2))
    best = loss.min()
    return np.flatnonzero(loss <= best + 1e-14), best


def experiment():
    symmetric = (.25, .5, .25)
    library = np.array([standards(*theta, symmetric)[0] for theta in GRID])
    rng = np.random.default_rng(20261204)
    stream = io.StringIO()
    writer = csv.writer(stream, delimiter="\t", lineterminator="\n")
    writer.writerow(["generator", "level", "repeat", "standard", "relative_total_response",
                     "count_total", "counts_or_exact_expected_counts", "normalized_shares"])
    report = {}
    for generator, kernel in (("symmetric", symmetric), ("inward", (.125,.5,.375))):
        truth, totals = standards(400, 0, .95, kernel)
        report[generator] = {}
        for n in (0, 1000, 10000):
            repeats = 200 if n else 1
            biases_lo, biases_hi, nearest_errors = [], [], []
            furthest_errors = []
            for i in range(repeats):
                counts = ([rng.multinomial(n, p) for p in truth] if n else
                          [10000*t*p for t,p in zip(totals, truth)])
                readings = np.array([c/sum(c) for c in counts])
                for (name, _, _), total, c, p in zip(STANDARDS, totals, counts, readings):
                    writer.writerow([generator, n or "exact", i+1, name, format(total,".12g"),
                                     format(sum(c),".12g"), ",".join(format(x,".12g") for x in c),
                                     ",".join(format(x,".12g") for x in p)])
                indices, loss = fit(readings[:3], library)
                predictions = library[indices, 3]
                errors = predictions - readings[3]
                distance = np.max(abs(errors), axis=1)
                nearest_errors.append(distance.min())
                furthest_errors.append(distance.max())
                # Bias is relative to the generator mean, free of holdout count noise.
                biases_lo.append(predictions.min(axis=0) - truth[3])
                biases_hi.append(predictions.max(axis=0) - truth[3])
                if not n:
                    exact = dict(training_loss=loss, fitted=[list(GRID[k]) for k in indices],
                                 signed_errors_min=errors.min(axis=0).tolist(),
                                 signed_errors_max=errors.max(axis=0).tolist())
            summary = dict(repeats=repeats,
                           all_fits_exceed=int(np.sum(np.array(nearest_errors) > .01+1e-14)),
                           any_fit_exceeds=int(np.sum(np.array(furthest_errors) > .01+1e-14)),
                           mean_bias_min=np.mean(biases_lo,axis=0).tolist(),
                           mean_bias_max=np.mean(biases_hi,axis=0).tolist())
            if not n:
                summary.update(exact)
            report[generator][n or "exact"] = summary
    return {"standard-readings.tsv": stream.getvalue(),
            "standard-calibration.json": json.dumps(report,indent=2)+"\n"}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    errors = 0
    for filename, content in experiment().items():
        path = ROOT / filename
        data = content.encode()
        if args.check:
            if not path.exists() or path.read_bytes() != data:
                print(f"{path}:1: STALE: regenerate with calibrate_depth.py", file=sys.stderr)
                errors += 1
        else:
            path.write_bytes(data)
    sys.exit(bool(errors))
