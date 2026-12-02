"""Alternative old-core readout and a resolution-limited observation of a simulated chamber."""

import csv
import math
from bisect import bisect_left
from functools import lru_cache
from pathlib import Path
from statistics import mean

DATA = Path(__file__).with_name("chen-size.tsv")
DEFAULTS = dict(temperature=30.0, ph=8.0, diameter_floor=1.0, cadence=4, core_weight=100.0)
FIELD_UM = (80.0, 50.0)


@lru_cache(maxsize=1)
def size_table():
    with DATA.open(encoding="utf-8", newline="") as src:
        return {
            (float(r["temperature_c"]), float(r["ph"])): float(r["mean_size_um"])
            for r in csv.DictReader(src, delimiter="\t")
        }


def bracket(values, x):
    axis = sorted(set(values))
    if not axis[0] <= x <= axis[-1]:
        raise ValueError(f"value must lie inside [{axis[0]}, {axis[-1]}]")
    i = bisect_left(axis, x)
    if axis[i] == x:
        return [(x, 1.0)]
    fraction = (x - axis[i - 1]) / (axis[i] - axis[i - 1])
    return [(axis[i - 1], 1 - fraction), (axis[i], fraction)]


def reference_size(temp, ph, table=None):
    table = size_table() if table is None else table
    ts = bracket((t for t, _ in table), temp)
    ps = bracket((p for _, p in table), ph)
    return sum(table[t, p] * wt * wp for t, wt in ts for p, wp in ps)


def core_signal(p, weight):
    slow = p["core_mass"] * weight
    fast = p["mass"] - p["core_mass"]
    return (slow * p["founder_q"] + fast * p["fast_packing"]) / (slow + fast)


def compare_worlds(particles, founders, weight):
    """Same descendants eligible under both tracer histories. Signs follow founder order."""
    groups = [[], []]
    for p in particles:
        if (
            p["family"] < 2
            and p["generation"] >= 2
            and max(p["tracer"], p["core_mass"] + p["fast_founder"]) <= 0.1 * p["mass"]
        ):
            groups[p["family"]].append(p)
    result = dict(
        counts=[len(g) for g in groups],
        bulk=None,
        ordinary=None,
        core=None,
        fresh=None,
        fresh_water=None,
        fresh_excess=None,
        over_core=None,
    )
    if not all(groups) or founders[0] == founders[1]:
        return result
    direction = 1 if founders[0] > founders[1] else -1

    def contrast(fn):
        return direction * (mean(fn(p) for p in groups[0]) - mean(fn(p) for p in groups[1]))

    result.update(
        bulk=contrast(lambda p: p["packing"]),
        ordinary=contrast(lambda p: p["passive"]),
        core=contrast(lambda p: core_signal(p, weight)),
    )
    result["over_core"] = result["bulk"] - result["core"]
    if all(p["fresh_mass"] > 0 for g in groups for p in g):
        result.update(fresh=contrast(lambda p: p["incoming"]), fresh_water=contrast(lambda p: p["water"]))
        result["fresh_excess"] = result["fresh"] - result["fresh_water"]
    return result


def resolved_spots(particles, size, floor):
    # Rectangular field with open image edges. Simulated motion itself is periodic.
    width, height = FIELD_UM
    disks = [
        (p["id"], p["x"] * width, p["y"] * height, 0.5 * size * (p["mass"] / 8.0) ** (1 / 3))
        for p in particles
    ]
    detected = []
    for pid, x, y, radius in disks:
        if radius * 2 < floor or min(x, width - x, y, height - y) < radius:
            continue
        if any(other != pid and math.hypot(x - ox, y - oy) < radius + r for other, ox, oy, r in disks):
            continue
        detected.append(dict(id=pid, x_um=x, y_um=y, diameter_um=radius * 2))
    return detected


def observe(run, temperature, ph, diameter_floor, cadence, core_weight):
    if not 0.1 <= diameter_floor <= 10 or not 1 <= core_weight <= 100:
        raise ValueError("diameter floor must be 0.1–10 µm and core weight must be 1–100")
    if type(cadence) is not int or not 1 <= cadence <= 40:
        raise ValueError("camera cadence must be an integer from 1 to 40")
    size = reference_size(temperature, ph)
    ids_by_step = {}
    frames = []
    resolved = possible = 0
    for f in run["frames"]:
        spots = None
        if f["step"] % cadence == 0:
            spots = resolved_spots(f["particles"], size, diameter_floor)
            ids_by_step[f["step"]] = {s["id"] for s in spots}
            possible += len(f["particles"])
            resolved += len(spots)
            # Truth labels are used to score opportunities, never passed to a blind reader.
            spots = sorted(
                ({k: v for k, v in s.items() if k != "id"} for s in spots),
                key=lambda s: (s["x_um"], s["y_um"]),
            )
        frames.append(
            dict(spots=spots, readout=compare_worlds(f["particles"], run["founder_packing"], core_weight))
        )
    bracketed = 0
    splits = [event for event in run["events"] if event["kind"] == "split"]
    for event in splits:
        before = (event["step"] - 1) // cadence * cadence
        if event["id"] in ids_by_step[before] and set(event["children"]) <= ids_by_step.get(
            before + cadence, set()
        ):
            bracketed += 1
    return dict(
        reference_um=size,
        field_um=FIELD_UM,
        frames=frames,
        possible=possible,
        resolved=resolved,
        exposures=len(ids_by_step),
        splits=len(splits),
        bracketed=bracketed,
        conditions=dict(
            temperature=temperature,
            ph=ph,
            diameter_floor=diameter_floor,
            cadence=cadence,
            core_weight=core_weight,
        ),
    )
