"""Dimensionless particle and tracer balance in a well-mixed bath with a 2D viewing field."""

import math
import random


INPUTS = {
    "ions": ("relative_bridging_ion_availability", "1"),
    "shear": ("relative_shear", "1"),
    "exchange": ("relative_polymer_exchange", "1"),
    "feedback": ("mesh_feedback_strength", "1"),
    "founders": ("founder_preparation_mode", "index"),
    "profile": ("chamber_forcing_profile", "index"),
    "seed": ("chamber_random_seed", "index"),
}
OUTPUTS = {
    "eligible": ("paired_family_comparison_available", "1"),
    "qualified_excess": ("qualified_mesh_packing_excess", "1"),
    "qualified_contrast": ("qualified_family_packing_contrast", "1"),
    "passive_reference": ("qualified_passive_packing_contrast", "1"),
    "eligible_a": ("eligible_a_descendants", "count"),
    "eligible_b": ("eligible_b_descendants", "count"),
    "bound_fraction": ("bound_polymer_fraction", "1"),
    "splits": ("particle_breakups", "count"),
}
STEPS = 160
TOTAL = 100.0
TARGET = 0.20
DEFAULTS = dict(ions=0.75, shear=0.65, exchange=0.65, feedback=0.85, founders=0, profile=0, seed=7)
PROFILES = ("Constant water", "Ion withdrawal", "Shear pulse", "Fixed solvent patches", "Reversed solvent patches")


def water_packing(step, x, bath, profile):
    if profile < 3:
        return bath
    sign = -1 if profile == 4 and step >= 80 else 1
    return bath + sign * .25 * math.sin(2 * math.pi * x)


def update_core(p, remaining, fresh, bath):
    """Alternative passive world. The protected pool turns over 25 times more slowly."""
    mass, slow = p["mass"], p["core_mass"]
    kept = min(remaining, slow * (1 - 0.04 * (1 - remaining / mass)))
    fast_kept = remaining - kept
    p["fast_founder"] *= fast_kept / (mass - slow)
    p["fast_packing"] = (fast_kept * p["fast_packing"] + fresh * bath) / (fast_kept + fresh)
    p["core_mass"] = kept


def conditions(t, ions, shear, profile):
    if 45 <= t < 85:
        if profile == 1:
            ions = 0.0
        elif profile == 2:
            shear = 1.0
    return ions, shear


def compare(particles):
    groups = [[], []]
    for p in particles:
        if p["family"] < 2 and p["generation"] >= 2 and p["tracer"] <= 0.10 * p["mass"]:
            groups[p["family"]].append(p)
    if not all(groups):
        return len(groups[0]), len(groups[1]), None, None
    def contrast(key):
        return sum(p[key] for p in groups[0]) / len(groups[0]) - sum(p[key] for p in groups[1]) / len(groups[1])
    return len(groups[0]), len(groups[1]), contrast("packing"), contrast("passive")


def chamber(ions, shear, exchange, feedback, founders, profile, seed, *, record=False, cooperativity=4):
    for name, value in (("ions", ions), ("shear", shear), ("exchange", exchange), ("feedback", feedback)):
        if type(value) not in (int, float) or not 0 <= value <= 1:
            raise ValueError(f"{name} must be a number from 0 to 1")
    if type(profile) is not int or profile not in range(len(PROFILES)):
        raise ValueError("unknown chamber forcing profile")
    if type(founders) is not int or founders not in (0, 1):
        raise ValueError("founders must be 0 or 1")
    if type(seed) is not int or not 0 <= seed <= 1_000_000:
        raise ValueError("seed must be an integer from 0 to 1000000")
    if type(cooperativity) is not int or cooperativity not in (1, 2, 4, 8):
        raise ValueError("recruitment exponent must be 1, 2, 4 or 8")
    rng = random.Random(seed)
    packing_rng = random.Random(seed ^ 0x4D455348)
    founder_packing = [None, None]
    free = TOTAL
    particles = []
    frames, events = [], []
    families = [0, 1]
    next_id, next_family, splits = 1, 2, 0
    for t in range(STEPS + 1):
        bridges, flow = conditions(t, ions, shear, profile)
        bath = 0.30 + 0.30 * bridges
        if t:
            # Only the two original nuclei carry the imposed contrasting packing states.
            live = {p["family"] for p in particles}
            for slot, family in enumerate(families):
                if family in live or free < 8 or rng.random() >= 0.22 * bridges:
                    continue
                x = 0.25 + slot * 0.5
                local = water_packing(t, x, bath, profile)
                initial = (0.8, 0.2)[family] if family < 2 else local
                if family < 2:
                    if founders:
                        # Matched common-bath preparation precedes local exposure in every profile.
                        initial = sum(packing_rng.random() < bath for _ in range(8)) / 8
                    founder_packing[family] = initial
                particles.append(dict(id=next_id, family=family, parent=None, generation=0, born=t,
                                      mass=8., tracer=8., packing=initial, passive=initial,
                                      core_mass=.4, fast_founder=7.6, fast_packing=initial, founder_q=initial,
                                      incoming=initial, water=local, x=x, y=rng.uniform(0.25, 0.75)))
                if record:
                    events.append(dict(step=t, kind="assembly", id=next_id, family=family))
                next_id += 1
                free -= 8
            # All particles draw from the same unlabelled reservoir at the start of the step.
            gain = min((0.3 + 0.9 * bridges) * bridges * free / TOTAL, free / max(1, len(particles)))
            updated = []
            for p in particles:
                mass = p["mass"]
                loss = mass * (0.003 + 0.14 * (1 - bridges) ** 3)
                retained = mass - loss
                replaced = retained * 0.10 * exchange
                remaining = retained - replaced
                new_mass = retained + gain
                free += loss - gain
                q = p["packing"]
                bias = q**cooperativity / (q**cooperativity + (1 - q)**cooperativity)
                local = water_packing(t, p["x"], bath, profile)
                incoming = (1 - feedback) * local + feedback * bias
                p["incoming"], p["water"], p["fresh_mass"] = incoming, local, gain + replaced
                update_core(p, remaining, gain + replaced, local)
                p["packing"] = (remaining * q + (gain + replaced) * incoming) / new_mass
                p["passive"] = (remaining * p["passive"] + (gain + replaced) * local) / new_mass
                p["tracer"] *= remaining / mass
                p["mass"] = new_mass
                p["x"] = (p["x"] + 0.010 * flow * math.sin(2 * math.pi * p["y"]) + rng.uniform(-0.006, 0.006)) % 1
                p["y"] = (p["y"] + rng.uniform(-0.008, 0.008)) % 1
                if new_mass < 0.7:
                    free += new_mass
                    if record:
                        events.append(dict(step=t, kind="dissolution", id=p["id"], family=p["family"]))
                elif new_mass >= 6 and t - p["born"] >= 8 and rng.random() < 0.10 * flow * min(2, new_mass / 9):
                    fraction = rng.uniform(0.40, 0.60)
                    angle = rng.uniform(0, 2 * math.pi)
                    if record:
                        events.append(dict(step=t, kind="split", id=p["id"], family=p["family"],
                                           children=[next_id, next_id + 1]))
                    for part, sign in ((fraction, -1), (1 - fraction, 1)):
                        updated.append(dict(p, id=next_id, parent=p["id"], born=t, generation=p["generation"] + 1,
                                            mass=new_mass * part, tracer=p["tracer"] * part,
                                            core_mass=p["core_mass"] * part, fast_founder=p["fast_founder"] * part,
                                            fresh_mass=p["fresh_mass"] * part,
                                            x=(p["x"] + sign * .025 * math.cos(angle)) % 1,
                                            y=(p["y"] + sign * .025 * math.sin(angle)) % 1))
                        next_id += 1
                    splits += 1
                else:
                    updated.append(p)
            for slot, family in enumerate(families):
                if any(p["family"] == family for p in particles) and not any(p["family"] == family for p in updated):
                    families[slot] = next_family
                    next_family += 1
            particles = updated
        if record or t == STEPS:
            count_a, count_b, observed, passive = compare(particles)
            excess = None
            if observed is not None and founder_packing[0] != founder_packing[1]:
                direction = 1 if founder_packing[0] > founder_packing[1] else -1
                excess = direction * (observed - passive)
            if record:
                frames.append(dict(step=t, free=free, ions=bridges, shear=flow, contrast=observed,
                                   passive=passive, excess=excess, eligible_a=count_a, eligible_b=count_b,
                                   particles=[p.copy() for p in particles]))
    summary = dict(eligible=int(excess is not None), qualified_excess=excess if excess is not None else 0.,
                   qualified_contrast=observed if excess is not None else 0.,
                   passive_reference=passive if excess is not None else 0.,
                   eligible_a=count_a, eligible_b=count_b, bound_fraction=(TOTAL - free) / TOTAL, splits=splits)
    return dict(summary=summary, founder_packing=founder_packing, frames=frames, events=events)


def simulate(**kwargs):
    return chamber(**kwargs)["summary"]
