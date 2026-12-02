"""Held-out donor prediction and within-plate label permutations for every transfer."""
import argparse
from pathlib import Path

import numpy as np
from vesicles import load_workbook, measurements, transfer_map


def prediction_error(x, y):
    # Exact leave-one-out residuals for ordinary least squares with an intercept.
    xc = x - x.mean()
    yc = y - y.mean()
    squares = xc @ xc
    if squares == 0:
        return np.sqrt(np.mean((yc / (1 - 1 / len(y)))**2))
    leverage = 1 / len(x) + xc**2 / squares
    return np.sqrt(np.mean(((yc - xc * (xc @ yc / squares)) / (1 - leverage))**2))


def compare(folder):
    rng = np.random.default_rng(20261202)
    print("series arm donor_round mean_RMSE donor_RMSE permuted_median permuted_as_good_of_999")
    for series in ("FR1","FR2","FR3"):
        book = load_workbook(folder / (series+"_log.xlsx"), read_only=True, data_only=True)
        try:
            for label,arm in (("dr","D"),("sel","S")):
                reads = measurements(book[label+"data"],arm)
                counts = np.zeros(3,dtype=int)
                for gen in range(10):
                    pairs = transfer_map(book[label+"code"],gen,arm)
                    donors = sorted(pairs)
                    x = np.array([reads[gen][d] for d in donors])
                    y = np.array([np.mean([reads[gen+1][c] for c in pairs[d]]) for d in donors])
                    baseline = prediction_error(np.zeros_like(x),y)
                    real = prediction_error(x,y)
                    null = np.array([prediction_error(rng.permutation(x),y) for _ in range(999)])
                    median = np.median(null)
                    better = int(np.sum(null <= real))
                    print(series,arm,gen,*(f"{v:.5f}" for v in (baseline,real,median)),better)
                    counts += (real < baseline, real < median, better < 50)
                print("summary",series,arm,*counts)
        finally:
            book.close()


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("folder",type=Path)
    compare(cli.parse_args().folder)
