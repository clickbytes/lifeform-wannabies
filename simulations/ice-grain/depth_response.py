"""Reproduce the placement audit, conditional error map and per-grain readouts."""
import argparse
import csv
import io
import sys
from functools import lru_cache
from itertools import product
from pathlib import Path

import numpy as np


# Integer depths make the prescribed point-on-boundary convention exact.
R = 10000
ROOT = Path(__file__).resolve().parent
BINS = (1, 4, 10, 50)
DEPTHS = (200, 1000, 2500)
PAIRS = (("liquid", "buried"), ("surface", "buried"), ("liquid", "surface"))


def volume(start, end):
    return (R - start) ** 3 - (R - end) ** 3


def layer_cdf(edge, start, end):
    """Mass strictly shallower than edge for a point or a volume-filled shell."""
    if start == end:
        return float(start < edge)
    return volume(start, min(end, max(start, edge))) / volume(start, end)


@lru_cache(maxsize=8192)
def displaced(n, start, end, shift):
    # Cumulative readings at internal edges put every escaped count in an end bin.
    cdf = [0.0, *(layer_cdf(i * R // n - shift, start, end)
                  for i in range(1, n)), 1.0]
    return np.diff(cdf)


def observe(n, depth, width, uniform, blur, offset, recovery):
    """Apply one common response to the uniform and localized mass components."""
    end = min(R, depth + width)
    fractions = np.zeros(n)
    for delta, weight in ((-blur, 0.25), (0, 0.5), (blur, 0.25)):
        shift = offset + delta
        bulk = displaced(n, 0, R, shift)
        layer = displaced(n, depth, end, shift)
        fractions += weight * (uniform * bulk + (1 - uniform) * layer)
    fractions[:(n + 1) // 2] *= recovery
    recovered = fractions.sum()
    return fractions / recovered, recovered


def contrasts(profiles):
    return [float(np.max(np.abs(profiles[a] - profiles[b]))) for a, b in PAIRS]


def ideal(n, h, mixed):
    return contrasts({name: observe(n, depth, 0, bulk, 0, 0, 1)[0]
                      for name, depth, bulk in (("liquid", 0, 1), ("surface", 0, mixed),
                                                 ("buried", h, mixed))})


def placement_rows():
    yield ("bins", "nominal_h/R", "mixed", "placement", "h/R", *pair_names())
    for n, nominal, mixed in product(BINS, DEPTHS, (0, 0.9)):
        step = R // n
        lo, hi = max(0, nominal - step // 2), min(R, nominal + step // 2)
        edges = range(0, R + 1, step)
        nearest = min(edges, key=lambda x: abs(x - nominal))
        probes = {"before": max(0, nearest - 1), "edge": nearest,
                  "after": min(R, nearest + 1)}
        for label, h in probes.items():
            yield (n, nominal/R, mixed, label, h/R, *ideal(n, h, mixed))
        # A point deposit changes bin only at an edge. Endpoints and each
        # interior edge therefore exhaust the continuous placement interval.
        cases = [ideal(n, h, mixed) for h in {lo, hi, *(x for x in edges if lo <= x <= hi)}]
        for label, reduce in (("minimum", min), ("maximum", max)):
            yield (n, nominal/R, mixed, label, "", *map(reduce, zip(*cases)))


def pair_names():
    return [f"{a}_{b}" for a, b in PAIRS]


def grains(n, nominal, width, blur):
    step = R // n
    depths = sorted({max(0, nominal - step//2), nominal, min(R, nominal + step//2)})
    for name, locations, bulk in (("liquid", [0], (1, 0.5, 0)),
                                  ("surface", [0], (0, 0.9)),
                                  ("buried", depths, (0, 0.9))):
        for h, uniform, offset, recovery in product(locations, bulk, (-100, 0, 100), (0.9, 1, 1.1)):
            fractions, total = observe(n, h, width, uniform, blur, offset, recovery)
            yield name, h/R, uniform, offset/R, recovery, total, fractions


def settings():
    return product(BINS, DEPTHS, (0, 200), (0, 200, 500))


def profile_rows():
    yield ("bins", "nominal_h/R", "w/R", "b/R", "history", "h/R", "uniform",
           "offset/R", "relative_outer_recovery", "relative_total", "fractions_outer_to_inner")
    for n, h, width, blur in settings():
        for *params, fractions in grains(n, h, width, blur):
            yield (n, h/R, width/R, blur/R, *params, ",".join(format(x, ".12g") for x in fractions))


def closest(left, right):
    # The worst case is a pair of whole profiles with the smallest maximum
    # bin difference. Taking bin-wise minima first could combine different grains.
    differences = np.abs(np.asarray(left)[:, None, :] - np.asarray(right))
    return float(differences.max(axis=2).min())


def response_rows():
    yield ("bins", "nominal_h/R", "w/R", "b/R", "droplet", *pair_names(),
           "eps_primary_strict", "eps_all_strict")
    for n, h, width, blur in settings():
        profiles = {name: [] for name in ("liquid", "surface", "buried", "uniform")}
        for name, depth, uniform, offset, recovery, total, fractions in grains(n, h, width, blur):
            profiles[name].append(fractions)
            if name == "liquid" and uniform == 1:
                profiles["uniform"].append(fractions)
        for family in ("uniform", "segregation_allowed"):
            selected = dict(profiles)
            if family == "uniform":
                selected["liquid"] = profiles["uniform"]
            values = [closest(selected[a], selected[b]) for a, b in PAIRS]
            yield (n, h/R, width/R, blur/R, family, *values, values[0]/2, min(values)/2)


def write_rows(stream, rows):
    writer = csv.writer(stream, delimiter="\t", lineterminator="\n")
    for row in rows:
        writer.writerow([format(v, ".12g") if isinstance(v, float) else v for v in row])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--check", action="store_true", help="compare saved tables without writing")
    mode.add_argument("--profiles", type=Path, help="write all individual profiles to this TSV")
    args = parser.parse_args()
    if args.profiles:
        with args.profiles.open("w", encoding="utf-8", newline="") as stream:
            write_rows(stream, profile_rows())
        return 0
    errors = 0
    for filename, rows in (("placement.tsv", placement_rows()), ("response.tsv", response_rows())):
        stream = io.StringIO()
        write_rows(stream, rows)
        data = stream.getvalue().encode()
        path = ROOT / filename
        if args.check:
            if not path.exists() or path.read_bytes() != data:
                print(f"{path}:1: STALE: regenerate with depth_response.py", file=sys.stderr)
                errors += 1
        else:
            path.write_bytes(data)
    return int(bool(errors))


if __name__ == "__main__":
    sys.exit(main())
