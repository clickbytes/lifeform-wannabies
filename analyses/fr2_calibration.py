"""Calibrate the passive-carryover null of the FR2 wells from fr2.csv, as pre-registered.

This script implements iterations/plan-fr2-calibration.md and nothing else. It estimates
the four null parameters of simulations/well-carryover/model.py from the moments of the
FR2 readings, bootstraps them over lineages, builds the plausible box, recomputes the null
of each of the sixteen eligible windows at 18 settings with 2000 replicates, and applies the
protocol's decision rule.

The model is reached through its own functions (plates, window, errors, simulate). The one
thing simulate does not return is the individual replicate gains, which the order-statistic
interval for the 95th percentile needs. `null_gains` below repeats the loop of simulate,
calling the same model functions; tests/test_fr2_calibration.py proves it returns exactly
the same five outputs as simulate.

Run from the repository root:  python analyses/fr2_calibration.py
"""

import argparse
import concurrent.futures
import csv
import hashlib
import itertools
import json
import math
import os
from pathlib import Path
import sys

import numpy as np

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
WELL = ROOT / "simulations" / "well-carryover"
for path in (str(ROOT), str(WELL)):
    if path not in sys.path:
        sys.path.insert(0, path)
from model import errors, plates, simulate, window  # noqa: E402

OUTPUT = HERE / "fr2_calibration.json"
COMMAND = "python analyses/fr2_calibration.py"
SEED = 20261203
ARMS = ("D", "S")
FIRSTS = tuple(range(8))
PARAMETERS = ("retention", "founder_sd", "innovation_sd", "error_sd")
W = (("D", 5), ("S", 2), ("S", 7))
MOMENTS = ("var_x", "var_y", "var_z", "cov_xy", "cov_xz", "cov_yz", "var_founder")


def sha256(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


# --- the null, through the model's own functions -------------------------------------------

def history(parents, g, arm, retention, founder_sd, innovation_sd, error_sd, seed, rep):
    """One replicate history, statement for statement the body of the loop in model.simulate."""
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
    return end, pm


def null_gains(arm, first, retention, founder_sd, innovation_sd, error_sd, replicates, seed):
    """The observed gain and every replicate gain that model.simulate computes internally."""
    if not 0 <= retention <= 1 or min(founder_sd, innovation_sd, error_sd) < 0:
        raise ValueError("invalid null parameters")
    g = int(first)
    parents, observed, before = plates(ARMS[int(arm)])
    layout = window(parents, g)
    base, extended = errors(g, layout, observed, before)
    gains = []
    for rep in range(int(replicates)):
        end, pm = history(parents, g, arm, retention, founder_sd, innovation_sd, error_sd, seed, rep)
        a, b = errors(g, layout, end, pm)
        gains.append(a - b)
    return base - extended, gains


def summarise_gains(gain, gains):
    """The five outputs of model.simulate, computed by the same expression."""
    low, median, high = map(float, np.quantile(gains, [0.05, 0.5, 0.95], method="linear"))
    return {"null_p05": low, "null_median": median, "null_p95": high,
            "observed_gain": gain, "above_p95": gain - high}


def order_ranks(n, p=0.95, level=0.95):
    """1-based ranks (l, u) of a distribution-free interval for the p-quantile, and its coverage.

    X_(k) <= q exactly when B >= k, with B ~ Binomial(n, p) the count of draws at or below q.
    l is the largest rank with P(B <= l-1) <= (1-level)/2; u the smallest with
    P(B <= u-1) >= 1-(1-level)/2. Coverage is P(l <= B <= u-1). u is None if no rank <= n
    reaches the upper bound, in which case the interval is open above.
    """
    alpha = (1 - level) / 2
    logs = [math.lgamma(n + 1) - math.lgamma(k + 1) - math.lgamma(n - k + 1)
            + (k * math.log(p) if k else 0.0) + ((n - k) * math.log1p(-p) if n - k else 0.0)
            for k in range(n + 1)]
    cdf, total = [], 0.0
    for value in logs:
        total += math.exp(value)
        cdf.append(total)          # cdf[k] = P(B <= k)
    lower = max([l for l in range(1, n + 1) if (cdf[l-2] if l >= 2 else 0.0) <= alpha], default=None)
    upper = min([u for u in range(1, n + 1) if cdf[u-1] >= 1 - alpha], default=None)
    low_cdf = (cdf[lower-2] if lower and lower >= 2 else 0.0)
    high_cdf = cdf[upper-1] if upper else 1.0
    return lower, upper, high_cdf - low_cdf


def run_setting(job):
    arm, first, name, params, replicates, seed = job
    gain, gains = null_gains(ARMS.index(arm), first, **params, replicates=replicates, seed=seed)
    out = summarise_gains(gain, gains)
    ordered = np.sort(np.asarray(gains, dtype=float))
    lower, upper, coverage = order_ranks(replicates)
    low = float(ordered[lower-1]) if lower else None
    high = float(ordered[upper-1]) if upper else None
    if low is not None and gain < low:
        position = "below"
    elif high is not None and gain > high:
        position = "above"
    else:
        position = "inside"
    out.update(setting=name, parameters=params, replicates=replicates, seed=seed,
               p95_interval={"lower": low, "upper": high, "lower_rank": lower, "upper_rank": upper,
                             "coverage": coverage, "observed_gain_relative_to_interval": position,
                             "above_p95_lower": None if high is None else gain - high,
                             "above_p95_upper": None if low is None else gain - low})
    return out


def run_supplementary(job):
    arm, first, params, replicates, seed = job
    return simulate(ARMS.index(arm), first, **params, replicates=replicates, seed=seed)["above_p95"]


# --- estimators ---------------------------------------------------------------------------

def founders(parents):
    """founders[g, i]: the generation-0 well from which well i of generation g descends."""
    out = np.empty_like(parents)
    out[0] = np.arange(96)
    for g in range(1, parents.shape[0]):
        out[g] = out[g-1][parents[g]]
    return out


def moments(parents, end, pm, weights=None):
    """Pooled moments of the protocol, with frequency weights per founder (all 1 = the data).

    For g = 1..9, x = end[g], y = pm[g], z = end[g-1] of the donor, each centred on the mean
    of the generation's rows; the centred products are pooled over generations and divided
    by the pooled degrees of freedom, sum over g of (n_g - 1). With unit weights this is the
    mean over g of each generation's ddof=1 variance or covariance.
    """
    if weights is None:
        weights = np.ones(96)
    lineage = founders(parents[:10])
    sums = dict.fromkeys(MOMENTS[:-1], 0.0)
    df = 0.0
    for g in range(1, 10):
        w = weights[lineage[g]]
        n = w.sum()
        if n == 0:
            continue
        x, y, z = end[g], pm[g], end[g-1][parents[g]]
        x, y, z = (v - (w @ v) / n for v in (x, y, z))
        for key, (a, b) in (("var_x", (x, x)), ("var_y", (y, y)), ("var_z", (z, z)),
                            ("cov_xy", (x, y)), ("cov_xz", (x, z)), ("cov_yz", (y, z))):
            sums[key] += float(w @ (a * b))
        df += n - 1
    out = {key: value / df for key, value in sums.items()}
    w0 = weights
    n0 = w0.sum()
    e0 = end[0] - (w0 @ end[0]) / n0
    out["var_founder"] = float(w0 @ (e0 * e0)) / (n0 - 1)
    return out


def estimate(m):
    """The five quantities of the protocol, each truncated at its feasible edge and flagged."""
    flags = {"error_variance": False, "latent_variance": False, "retention": False,
             "innovation_variance": False, "founder_variance": False}
    e2 = m["var_y"] - m["cov_xy"]
    if e2 < 0:
        e2, flags["error_variance"] = 0.0, True
    vl = m["var_z"] - e2
    numerator = m["cov_xz"] + m["cov_yz"]
    if vl <= 0:
        # Truncated at zero; the ratio is then +/- infinity, which the retention truncation
        # takes to 1 or 0 by the sign of the numerator (0/0 would stay undefined).
        flags["latent_variance"] = True
        vl = 0.0
        r = 1.0 if numerator > 0 else 0.0 if numerator < 0 else float("nan")
        flags["retention"] = True
    else:
        r = numerator / (2 * vl)
        if not 0 <= r <= 1:
            r, flags["retention"] = min(max(r, 0.0), 1.0), True
    vi = m["var_x"] - e2 - r * r * vl
    if vi < 0:
        vi, flags["innovation_variance"] = 0.0, True
    f2 = m["var_founder"] - e2
    if f2 < 0:
        f2, flags["founder_variance"] = 0.0, True
    raw = {"error_variance": m["var_y"] - m["cov_xy"], "latent_variance": m["var_z"] - e2,
           "retention": numerator / (2 * vl) if vl > 0 else None,
           "retention_numerator": numerator,
           "innovation_variance": m["var_x"] - e2 - r * r * vl, "founder_variance": m["var_founder"] - e2}
    params = {"retention": r, "founder_sd": math.sqrt(f2), "innovation_sd": math.sqrt(vi),
              "error_sd": math.sqrt(e2)}
    return params, flags, {"latent_variance": vl, "untruncated": raw}


# A parameter "needs a truncation" when its own quantity is truncated; retention also when the
# latent variance it divides by is not positive.
PARAMETER_FLAGS = {"retention": ("retention", "latent_variance"), "founder_sd": ("founder_variance",),
                   "innovation_sd": ("innovation_variance",), "error_sd": ("error_variance",)}


def bootstrap(parents, end, pm, resamples, seed, arm_index):
    rng = np.random.Generator(np.random.PCG64(np.random.SeedSequence([int(seed), int(arm_index)])))
    rows = []
    for _ in range(resamples):
        picks = rng.integers(0, 96, 96)
        weights = np.bincount(picks, minlength=96).astype(float)
        m = moments(parents, end, pm, weights)
        params, flags, _ = estimate(m)
        rows.append((m, params, flags))
    return rows


def calibrate_arm(arm, resamples):
    parents, end, pm = plates(arm)
    observed = moments(parents, end, pm)
    params, flags, extra = estimate(observed)
    boots = bootstrap(parents, end, pm, resamples, SEED, ARMS.index(arm))
    intervals = {}
    for name in PARAMETERS:
        values = np.array([b[1][name] for b in boots])
        lo, hi = np.nanpercentile(values, [2.5, 97.5])
        intervals[name] = {"point": params[name], "p2_5": float(lo), "p97_5": float(hi),
                           "nan_resamples": int(np.isnan(values).sum())}
    moment_intervals = {}
    for name in MOMENTS:
        values = np.array([b[0][name] for b in boots])
        lo, hi = np.percentile(values, [2.5, 97.5])
        moment_intervals[name] = {"observed": observed[name], "p2_5": float(lo), "p97_5": float(hi)}
    counts = {key: sum(b[2][key] for b in boots) for key in flags}
    per_parameter = {}
    for name, keys in PARAMETER_FLAGS.items():
        point = any(flags[k] for k in keys)
        boot = sum(any(b[2][k] for k in keys) for b in boots)
        per_parameter[name] = {"point_truncated": point, "bootstrap_truncated": boot,
                               "bootstrap_fraction": boot / resamples}
    return {"point": params, "intervals": intervals, "moments": moment_intervals,
            "latent_variance": extra["latent_variance"], "untruncated_point": extra["untruncated"],
            "truncation": {"point_flags": flags, "bootstrap_counts": counts, "resamples": resamples,
                           "per_parameter": per_parameter}}, boots


def plausible_box(arms):
    box = {}
    for name in PARAMETERS:
        lo = min(arms[a]["intervals"][name]["p2_5"] for a in ARMS)
        hi = max(arms[a]["intervals"][name]["p97_5"] for a in ARMS)
        lo, hi = max(lo, 0.0), max(hi, 0.0)
        if name == "retention":
            lo, hi = min(lo, 1.0), min(hi, 1.0)
        box[name] = {"lower": lo, "upper": hi}
    return box


def corners(box):
    out = []
    for edges in itertools.product(("lower", "upper"), repeat=4):
        name = "corner " + ",".join(f"{p}={e}" for p, e in zip(PARAMETERS, edges))
        out.append((name, {p: box[p][e] for p, e in zip(PARAMETERS, edges)}))
    return out


def assumed_parameters():
    scenario = json.loads((WELL / "example.json").read_bytes())
    bindings = scenario["models"]["well-carryover"]
    return {name: bindings[name]["value"] for name in PARAMETERS}


def benchmark_rows():
    with (WELL / "benchmark.tsv").open(encoding="utf-8", newline="") as file:
        rows = [r for r in csv.DictReader(file, delimiter="\t") if r["status"] == "ok"]
    return {f"{r['arm']} {r['first']}": {k: float(r[k]) for k in
            ("pm_gain", "null_p05", "null_median", "null_p95", "above_p95")} for r in rows}


def moment_fit(arm, point, intervals):
    """Simulate one plate (generations 0-9) at the point estimate and compare with the data."""
    parents, _, _ = plates(arm)
    end, pm = history(parents, 7, ARMS.index(arm), **point, seed=SEED, rep=0)
    simulated = moments(parents, end, pm)
    params, flags, _ = estimate(simulated)
    out = {"simulated_moments": simulated, "simulated_estimates": params, "simulated_flags": flags,
           "moments_outside_bootstrap_interval": [k for k in MOMENTS if not
                                                   intervals["moments"][k]["p2_5"] <= simulated[k]
                                                   <= intervals["moments"][k]["p97_5"]],
           "parameters_outside_bootstrap_interval": [k for k in PARAMETERS if not
                                                      intervals["intervals"][k]["p2_5"] <= params[k]
                                                      <= intervals["intervals"][k]["p97_5"]]}
    return out


def decide(arms, windows):
    unidentified = []
    for name in PARAMETERS:
        for arm in ARMS:
            t = arms[arm]["truncation"]["per_parameter"][name]
            if t["point_truncated"]:
                unidentified.append(f"{name}: the point estimate of arm {arm} needs a truncation")
            if t["bootstrap_fraction"] > 0.05:
                unidentified.append(f"{name}: {t['bootstrap_truncated']} of "
                                    f"{arms[arm]['truncation']['resamples']} bootstrap resamples of "
                                    f"arm {arm} need a truncation, more than 5 per cent")
    if unidentified:
        return "no_record", "; ".join(unidentified)
    failures = []
    for arm, first in W:
        for result in windows[f"{arm} {first}"]["settings"]:
            if result["setting"] == "assumed, repeated":
                continue
            if not result["above_p95"] > 0:
                failures.append(f"{arm} {first}-{first+2} at {result['setting']} "
                                f"(above_p95 {result['above_p95']:.9f})")
    if not failures:
        return "distinguishes", ("every window in W has above_p95 > 0 at its arm's point estimate "
                                 "and at all 16 corners of the plausible box")
    return "does_not_distinguish", ("above_p95 is not positive for " + str(len(failures))
                                    + " of the 51 required settings: " + "; ".join(failures))


def run(replicates=2000, resamples=1000, supplementary_vectors=200, supplementary_replicates=200,
        windows=None, workers=None):
    windows = [(a, g) for a in ARMS for g in FIRSTS] if windows is None else list(windows)
    workers = workers or max(1, (os.cpu_count() or 1) * 3 // 4)
    arms, boots = {}, {}
    for arm in ARMS:
        arms[arm], boots[arm] = calibrate_arm(arm, resamples)
    box = plausible_box(arms)
    assumed = assumed_parameters()
    jobs = []
    for arm, first in windows:
        settings = [("assumed, repeated", assumed), ("point", arms[arm]["point"]), *corners(box)]
        jobs += [(arm, first, name, params, replicates, SEED) for name, params in settings]
    chosen = {}
    supplementary_jobs = []
    for arm in ARMS:
        rng = np.random.Generator(np.random.PCG64(np.random.SeedSequence([SEED, ARMS.index(arm), 1])))
        count = min(supplementary_vectors, resamples)
        chosen[arm] = sorted(int(i) for i in rng.choice(resamples, size=count, replace=False))
        for arm_w, first in W:
            if arm_w == arm and (arm_w, first) in windows:
                supplementary_jobs += [(arm, first, boots[arm][i][1], supplementary_replicates, SEED)
                                       for i in chosen[arm]]
    if workers == 1:
        results = list(map(run_setting, jobs))
        supplementary = list(map(run_supplementary, supplementary_jobs))
    else:
        with concurrent.futures.ProcessPoolExecutor(max_workers=workers) as pool:
            results = list(pool.map(run_setting, jobs, chunksize=1))
            supplementary = list(pool.map(run_supplementary, supplementary_jobs, chunksize=4))
    bench = benchmark_rows()
    table = {}
    for arm, first in windows:
        key = f"{arm} {first}"
        table[key] = {"arm": arm, "first": first, "last": first + 2, "settings": [],
                      "benchmark_100_replicates": bench[key]}
    for job, result in zip(jobs, results):
        table[f"{job[0]} {job[1]}"]["settings"].append(result)
    for key, entry in table.items():
        above = [r["setting"] for r in entry["settings"] if r["above_p95"] > 0]
        entry["settings_above"] = above
    fractions = {}
    position = 0
    for arm in ARMS:
        for arm_w, first in W:
            if arm_w == arm and (arm_w, first) in windows:
                values = supplementary[position:position + len(chosen[arm])]
                position += len(chosen[arm])
                fractions[f"{arm} {first}"] = {"vectors": len(values), "replicates": supplementary_replicates,
                                               "seed": SEED, "above": sum(v > 0 for v in values),
                                               "fraction_above": sum(v > 0 for v in values) / len(values)}
    fit = {arm: moment_fit(arm, arms[arm]["point"], arms[arm]) for arm in ARMS}
    complete = all((a, g) in windows for a, g in W)
    verdict, reason = decide(arms, table) if complete else ("not computed", "W not in the windows run")
    return {
        "protocol": "iterations/plan-fr2-calibration.md",
        "command": COMMAND,
        "inputs": {"simulations/well-carryover/fr2.csv": sha256(WELL / "fr2.csv"),
                   "simulations/well-carryover/model.py": sha256(WELL / "model.py"),
                   "analyses/family_prediction.py": sha256(HERE / "family_prediction.py"),
                   "simulations/well-carryover/example.json": sha256(WELL / "example.json"),
                   "simulations/well-carryover/benchmark.tsv": sha256(WELL / "benchmark.tsv")},
        "numpy": np.__version__,
        "settings": {"replicates": replicates, "bootstrap_resamples": resamples, "seed": SEED,
                     "supplementary_vectors": supplementary_vectors,
                     "supplementary_replicates": supplementary_replicates,
                     "order_statistic_level": 0.95},
        "assumed_parameters": assumed,
        "arms": arms,
        "plausible_box": box,
        "windows": table,
        "supplementary": {"chosen_bootstrap_indices": chosen, "fractions": fractions},
        "moment_fit": fit,
        "verdict": verdict,
        "reason": reason,
    }


def dumps(report):
    return json.dumps(report, sort_keys=True, indent=2, allow_nan=False) + "\n"


def check(workers=None):
    """Recompute the parameter estimation, bootstrap and box in full, and window D 5-7 in full,
    and compare them byte for byte with the saved output."""
    saved = json.loads(OUTPUT.read_text(encoding="utf-8"))
    fresh = json.loads(dumps(run(windows=[("D", 5)], workers=workers)))
    problems = [key for key in ("arms", "plausible_box", "inputs", "assumed_parameters")
                if fresh[key] != saved[key]]
    if fresh["windows"]["D 5"] != saved["windows"]["D 5"]:
        problems.append("windows/D 5")
    if fresh["supplementary"]["fractions"]["D 5"] != saved["supplementary"]["fractions"]["D 5"]:
        problems.append("supplementary/D 5")
    if fresh["moment_fit"] != saved["moment_fit"]:
        problems.append("moment_fit")
    return problems


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--check", action="store_true",
                        help="recompute estimates, bootstrap, box and window D 5-7 and compare with the saved output")
    parser.add_argument("--workers", type=int, default=None)
    args = parser.parse_args()
    if args.check:
        problems = check(args.workers)
        if problems:
            parser.exit(1, "fr2_calibration differs from the saved output: " + ", ".join(problems) + "\n")
        print("fr2_calibration.json: estimates, bootstrap, box, moment fit and window D 5-7 reproduce")
    else:
        text = dumps(run(workers=args.workers))
        with OUTPUT.open("w", encoding="utf-8", newline="\n") as file:
            file.write(text)
        print(f"wrote {OUTPUT.relative_to(ROOT).as_posix()} sha256 {hashlib.sha256(text.encode()).hexdigest()}")
