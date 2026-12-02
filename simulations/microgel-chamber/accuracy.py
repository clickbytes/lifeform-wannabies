"""Reproduce the size interpolation check, competing readouts and camera design comparison."""

import argparse
import json
import math
from pathlib import Path
from statistics import mean

from model import DEFAULTS, PROFILES, TARGET, chamber
from observation import DEFAULTS as INSTRUMENT
from observation import compare_worlds, observe, reference_size, size_table


def interpolation_check():
    table = size_table()
    temperatures = sorted({t for t, _ in table})
    phs = sorted({ph for _, ph in table})
    rows = []
    for t in temperatures[1:-1]:
        train = {k: v for k, v in table.items() if k[0] != t}
        pooled = mean(reference_size(t, ph, train) for ph in phs)
        for ph in phs:
            expected = reference_size(t, ph, train)
            rows.append(
                dict(
                    temp=t,
                    ph=ph,
                    measured=table[t, ph],
                    predicted=round(expected, 4),
                    error=round(abs(expected - table[t, ph]), 4),
                    pooled_error=round(abs(pooled - table[t, ph]), 4),
                )
            )
    return dict(
        held_out=rows,
        mae_um=round(mean(r["error"] for r in rows), 3),
        pooled_mae_um=round(mean(r["pooled_error"] for r in rows), 3),
        worst=max(rows, key=lambda r: r["error"]),
    )


def wilson(hits, n):
    if not n:
        return None
    z, p = 1.96, hits / n
    centre, width = p + z * z / (2 * n), z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n))
    return [
        round(max(0, (centre - width) / (1 + z * z / n)), 3),
        round(min(1, (centre + width) / (1 + z * z / n)), 3),
    ]


def comparison():
    rows = []
    for profile in (0, 3, 4):
        for feedback in (0.0, 0.85):
            cohorts = {weight: [] for weight in (1, 10, 100)}
            tied = missing = 0
            for seed in range(1, 33):
                run = chamber(
                    **{**DEFAULTS, "founders": 1, "profile": profile, "feedback": feedback, "seed": seed},
                    record=True,
                )
                founders = run["founder_packing"]
                if None in founders or founders[0] == founders[1]:
                    tied += founders[0] is not None and founders[0] == founders[1]
                    missing += None in founders
                    continue
                particles = run["frames"][-1]["particles"]
                for weight, group in cohorts.items():
                    result = compare_worlds(particles, founders, weight)
                    if result["bulk"] is not None:
                        group.append(result)
            for weight, group in cohorts.items():
                n = len(group)
                core_hits = sum(r["core"] - r["ordinary"] >= TARGET for r in group)
                fresh_hits = sum(r["fresh_excess"] is not None and r["fresh_excess"] >= TARGET for r in group)
                rows.append(
                    dict(
                        profile=PROFILES[profile],
                        feedback=feedback,
                        weight=weight,
                        seeds=32,
                        eligible=n,
                        ties=tied,
                        missing_founders=missing,
                        insufficient_descendants=32 - n - tied - missing,
                        bulk_over_ordinary=sum(r["bulk"] - r["ordinary"] >= TARGET for r in group),
                        core_over_ordinary=core_hits,
                        bulk_over_core=sum(r["over_core"] >= TARGET for r in group),
                        fresh_over_water=fresh_hits,
                        fresh_eligible=sum(r["fresh_excess"] is not None for r in group),
                        core_hit_interval=wilson(core_hits, n),
                    )
                )
    return rows


def camera_check():
    run = chamber(**{**DEFAULTS, "founders": 1, "seed": 2}, record=True)
    rows = []
    for temp, ph in ((22.0, 8.0), (30.0, 7.7), (40.0, 7.3)):
        for cadence in (1, 4, 10):
            obs = observe(run, **{**INSTRUMENT, "temperature": temp, "ph": ph, "cadence": cadence})
            rows.append(
                {
                    **dict(temperature=temp, ph=ph, cadence=cadence),
                    **{k: obs[k] for k in ("reference_um", "resolved", "possible", "bracketed", "splits")},
                }
            )
    return rows


def recruitment_check():
    rows = []
    for exponent in (1, 2, 4, 8):
        for feedback in (0.35, 0.65, 0.85):
            runs = [
                chamber(
                    **{**DEFAULTS, "founders": 1, "seed": s, "feedback": feedback}, cooperativity=exponent
                )["summary"]
                for s in range(1, 33)
            ]
            contrasts = [r["qualified_excess"] for r in runs if r["eligible"]]
            rows.append(
                dict(
                    exponent=exponent,
                    feedback=feedback,
                    eligible=len(contrasts),
                    hits=sum(c >= TARGET for c in contrasts),
                    mean_excess=round(mean(contrasts), 4),
                )
            )
    return rows


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    result = dict(
        size=interpolation_check(),
        competing_readouts=comparison(),
        camera=camera_check(),
        recruitment=recruitment_check(),
    )
    if args.check:
        if result != json.loads(Path(__file__).with_name("accuracy.json").read_text(encoding="utf-8")):
            parser.exit(1, "Saved accuracy report differs from the model.\n")
    else:
        print(json.dumps(result, indent=2, allow_nan=False))
