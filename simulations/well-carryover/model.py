"""Passive-transfer null on the fixed 96-well FR2 genealogies."""

import csv
from functools import lru_cache
from pathlib import Path

import numpy as np
from analyses.family_prediction import family_rmse

HERE = Path(__file__).resolve().parent
DEPENDENCIES = [HERE / "fr2.csv", HERE.parents[1] / "analyses/family_prediction.py"]
WELLS = [f"{row}{col}" for row in "ABCDEFGH" for col in range(1, 13)]
INDEX = {well: index for index, well in enumerate(WELLS)}
INPUTS = {"arm": ("fr2_arm_d0_s1", "index"), "first": ("first_generation", "index"),
          "retention": ("passive_signal_retention", "1"), "founder_sd": ("founder_sd", "A400"),
          "innovation_sd": ("innovation_sd", "A400"), "error_sd": ("measurement_error_sd", "A400"),
          "replicates": ("simulation_replicates", "count"), "seed": ("rng_seed", "index")}
OUTPUTS = {key: (key, "A400") for key in ("null_p05", "null_median", "null_p95", "observed_gain", "above_p95")}


@lru_cache(maxsize=2)
def plates(arm):
    parents = np.full((11, 96), -1, dtype=int)
    end = np.full((11, 96), np.nan)
    pm = np.full_like(end, np.nan)
    with (HERE / "fr2.csv").open(newline="", encoding="utf-8") as file:
        for row in csv.DictReader(file):
            if row["arm"] != arm:
                continue
            g, i = int(row["generation"]), INDEX[row["well"]]
            if np.isfinite(end[g, i]):
                raise ValueError(f"duplicate {arm} G{g} {row['well']}")
            end[g, i] = float(row["endpoint"])
            if row["pre_feed"]:
                pm[g, i] = float(row["pre_feed"])
            if g:
                parents[g, i] = INDEX[row["parent"]]
    if not np.isfinite(end).all() or not np.isfinite(pm[1:10]).all():
        raise ValueError(f"incomplete {arm} FR2 extract")
    for generation in parents[1:]:
        _, counts = np.unique(generation, return_counts=True)
        if min(generation) < 0 or len(counts) != 48 or not (counts == 2).all():
            raise ValueError(f"invalid {arm} FR2 genealogy")
    return parents, end, pm


def window(parents, g):
    # Sorting by parent keeps each pair together; branch order does not affect RMSE.
    kids = np.argsort(parents[g+2], kind="stable").reshape(-1, 2)
    mid = parents[g+2, kids[:, 0]]
    family = parents[g+1, mid]
    return kids, mid, family


def errors(g, layout, end, pm=None):
    kids, mid, family = layout
    columns = [np.ones(len(mid)), end[g+1, mid], mid // 12 + 1, mid % 12 + 1]
    if pm is not None:
        columns.append(pm[g+2, kids].mean(axis=1))
    outcome = end[g+2, kids].mean(axis=1)
    base = family_rmse(np.column_stack(columns), outcome, family)
    extended = family_rmse(np.column_stack([*columns, end[g, family]]), outcome, family)
    return float(base), float(extended)


def simulate(arm, first, retention, founder_sd, innovation_sd, error_sd, replicates, seed):
    integers = (arm, first, replicates, seed)
    if any(int(value) != value for value in integers) or arm not in (0, 1) or not 0 <= first <= 7:
        raise ValueError("use arm 0/1 and an eligible integer first generation 0–7")
    if replicates < 2 or seed < 0 or not 0 <= retention <= 1 or min(founder_sd, innovation_sd, error_sd) < 0:
        raise ValueError("invalid null parameters, seed or replicate count")
    g = int(first)
    parents, observed, before = plates(("D", "S")[int(arm)])
    layout = window(parents, g)
    base, extended = errors(g, layout, observed, before)
    gains = []
    for rep in range(int(replicates)):
        rng = np.random.Generator(np.random.PCG64(np.random.SeedSequence([int(seed), int(arm), rep])))
        end = np.empty((g+3, 96))
        pm = np.empty_like(end)
        latent = rng.normal(0, founder_sd, 96)
        end[0] = latent + rng.normal(0, error_sd, 96)
        for generation in range(1, g+3):
            carried = retention * latent[parents[generation]]
            pm[generation] = carried + rng.normal(0, error_sd, 96)
            latent = carried + rng.normal(0, innovation_sd, 96)
            end[generation] = latent + rng.normal(0, error_sd, 96)
        a, b = errors(g, layout, end, pm)
        gains.append(a - b)
    low, median, high = map(float, np.quantile(gains, [0.05, 0.5, 0.95], method="linear"))
    gain = base - extended
    return {"null_p05": low, "null_median": median, "null_p95": high,
            "observed_gain": gain, "above_p95": gain - high}
