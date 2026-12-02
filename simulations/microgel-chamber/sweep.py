"""Reproduce the prespecified environmental comparisons in the chamber protocol."""

import argparse
from itertools import product
from pathlib import Path
from statistics import mean

from model import DEFAULTS, PROFILES, TARGET, simulate


def table():
    rows = ["founders\tprofile\tfeedback\truns\teligible\ttarget_hits\tmean_A_minus_B\tmean_passive_A_minus_B\tmean_oriented_excess"]
    # Reproduce the original protocol's three water profiles.
    for founders, profile, feedback in product((0, 1), range(3), (0.0, 0.85)):
        runs = [simulate(**{**DEFAULTS, "founders": founders, "profile": profile, "feedback": feedback, "seed": seed})
                for seed in range(1, 13)]
        contrasts = [r["qualified_excess"] for r in runs if r["eligible"]]
        hits = sum(c >= TARGET for c in contrasts)
        metrics = [f"{mean(r[key] for r in runs if r['eligible']):.6f}" if contrasts else "NA"
                   for key in ("qualified_contrast", "passive_reference", "qualified_excess")]
        rows.append("\t".join([("contrasting", "sampled")[founders], PROFILES[profile], str(feedback),
                               str(len(runs)), str(len(contrasts)), str(hits), *metrics]))
    return "\n".join(rows) + "\n"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    result = table()
    if args.check:
        if result != Path(__file__).with_name("sweep.tsv").read_text(encoding="utf-8"):
            parser.exit(1, "The saved chamber sweep differs from the current model.\n")
    else:
        print(result, end="")
