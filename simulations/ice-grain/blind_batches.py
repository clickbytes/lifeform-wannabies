"""Reproduce the whole-batch synthetic trial in the dated protocol."""
import argparse
import itertools
import json
import sys
from collections import Counter
from pathlib import Path

import numpy as np

from depth_response import R, observe


ROUTES = ("frozen", "exposed", "buried")
CALLS = (*ROUTES, "indeterminate")
LIMITS = {"frozen": (0.35, 1.0), "exposed": (0.0, 0.6), "buried": (0.0, 0.9)}
REPORT = Path(__file__).resolve().parents[2] / "iterations/ice-depth-blind-batches.md"
MARKER = "## Holdout results"


def expected(depth, bulk):
    return observe(10, depth, 200, bulk, 500, 0, 1.0)[0]


def draw_batch(rng, route):
    lower, upper = LIMITS[route]
    fraction = rng.uniform(lower, upper)
    burial = rng.uniform(0.21, 0.29) if route == "buried" else 0
    for _ in range(10):
        bulk = np.clip(fraction + rng.uniform(-0.04, 0.04), lower, upper)
        depth = round(R * (burial + rng.uniform(-0.01, 0.01))) if burial else 0
        yield rng.multinomial(10_000, expected(depth, bulk)) / 10_000


def score(profile, libraries):
    compatible = [route for route, library in libraries.items()
                  if (np.max(np.abs(library - profile), axis=1) <= 0.02 + 1e-14).any()]
    if len(compatible) == 1:
        return compatible[0], compatible
    return "indeterminate", compatible


def trial():
    rng = np.random.default_rng(2026120409)
    calibration = {route: [] for route in ROUTES}
    profiles, key = [], []
    for route in ROUTES:
        for batch in range(1, 9):
            grains = list(draw_batch(rng, route))
            if batch <= 4:
                calibration[route].extend(grains)
            else:
                profiles.extend(grains)
                key.extend([(route, batch)] * len(grains))

    endpoint = expected(0, 0)
    for route in ("frozen", "exposed"):
        calibration[route].append(endpoint)
        profiles.append(endpoint.copy())
        key.append((route, "control"))

    libraries = {route: np.stack(rows) for route, rows in calibration.items()}
    order = np.random.default_rng(2026120410).permutation(len(profiles))
    anonymous = [profiles[i] for i in order]
    calls = [score(profile, libraries) for profile in anonymous]
    batches = {(route, i): Counter() for route in ROUTES for i in range(5, 9)}
    controls, ledger = [], []
    for index, (i, (call, compatible)) in enumerate(zip(order, calls), start=1):
        route, batch = key[i]
        row = dict(id=index, truth=route, batch=batch, call=call, compatible=compatible)
        ledger.append(row)
        if batch == "control":
            controls.append(row)
            continue
        counts = batches[route, batch]
        counts[call] += 1
        if call == "indeterminate":
            counts["multiple" if compatible else "zero"] += 1
    return batches, controls, ledger


def rate_interval(values):
    samples = [sum(sample) / 4 for sample in itertools.product(values, repeat=4)]
    lo, hi = np.percentile(samples, (2.5, 97.5))
    return f"{min(values):g}–{max(values):g}%", f"{lo:g}–{hi:g}%"


def summary(batches, controls):
    lines = [MARKER, "", "Rows count eligible grains. Each route contributed 40 training and "
             "40 holdout grains across separate sets of four batches. All 24 batches and "
             "240 ordinary grains qualified. Two extra controls were scored anonymously.", "",
             "| True preparation | Frozen | Exposed | Buried | Indeterminate |",
             "|---|---:|---:|---:|---:|"]
    for route in ROUTES:
        total = sum((counts for (r, _), counts in batches.items() if r == route), Counter())
        lines.append("| " + " | ".join([route, *(str(total[c]) for c in CALLS)]) + " |")
    lines.extend(["", "| True preparation | Held-out batch | Frozen | Exposed | Buried | "
                  "Indeterminate | Zero compatible | Multiple compatible |",
                  "|---|---:|---:|---:|---:|---:|---:|---:|"])
    for (route, batch), counts in batches.items():
        lines.append("| " + " | ".join([route, str(batch), *(str(counts[c]) for c in
                                       (*CALLS, "zero", "multiple"))]) + " |")
    lines.extend(["", "| True preparation | Wrong | Batch range | Bootstrap 95% interval | "
                  "Indeterminate | Batch range | Bootstrap 95% interval |",
                  "|---|---:|---:|---:|---:|---:|---:|"])
    for route in ROUTES:
        rows = [batches[route, i] for i in range(5, 9)]
        wrong = [10 * sum(row[c] for c in ROUTES if c != route) for row in rows]
        unresolved = [10 * row["indeterminate"] for row in rows]
        cells = [route]
        for values in (wrong, unresolved):
            cells.extend([f"{sum(values)/4:g}%", *rate_interval(values)])
        lines.append("| " + " | ".join(cells) + " |")
    lines.extend(["", "The two extra controls had identical channel fractions."])
    for row in controls:
        compatible = ", ".join(row["compatible"])
        lines.append(f"Anonymous profile {row['id']} ({row['truth']}) received "
                     f"{row['call']}, with compatible routes {compatible}.")
    lines.extend(["", "These rates describe this synthetic generator and its finite calibration "
                  "libraries. A zero-compatible call can arise when four calibration batches "
                  "leave a gap within a physically admissible preparation family.", "",
                  "Reproduce the tables with `python -B simulations/ice-grain/blind_batches.py`. "
                  "Use `--check` to verify them or `--ledger` to inspect every unblinded call "
                  "and its compatible routes."])
    return "\n".join(lines) + "\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--check", action="store_true")
    mode.add_argument("--ledger", action="store_true")
    args = parser.parse_args()
    batches, controls, ledger = trial()
    result = summary(batches, controls)
    if args.check:
        saved = REPORT.read_text(encoding="utf-8")
        if MARKER not in saved or saved[saved.index(MARKER):] != result:
            print(f"{REPORT}:1: STALE: regenerate the holdout results with blind_batches.py",
                  file=sys.stderr)
            return 1
    elif args.ledger:
        print(json.dumps(ledger, indent=2))
    else:
        print(result, end="")
    return 0


if __name__ == "__main__":
    sys.exit(main())
