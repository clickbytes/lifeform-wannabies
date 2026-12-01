"""Recount archived BA3A spectra and estimate a control-calibrated band ratio.

Usage: python analyses/ba3a.py Raman_spectra_tidy.csv
Requires NumPy >= 2.0. Input: EMBL-EBI BioStudies S-MBRS23.
"""

import argparse
import csv
import hashlib
from collections import Counter, defaultdict
from itertools import groupby
from operator import itemgetter

import numpy as np


def band_area(x, y, low, high, left, right):
    """Signed area above a line through the medians of the two flanks."""
    pre = (x >= left) & (x < low)
    post = (x > high) & (x <= right)
    band = (x >= low) & (x <= high)
    if min(pre.sum(), post.sum(), band.sum()) < 3:
        return np.nan
    axis = x[band]
    baseline = np.interp(axis, [np.median(x[pre]), np.median(x[post])],
                         [np.median(y[pre]), np.median(y[post])])
    return np.trapezoid(y[band] - baseline, axis)


def score(points):
    x, y = points.T
    if not np.all(np.isfinite(y)) or not np.all(np.diff(x) > 0):
        return np.nan
    cd = band_area(x, y, 2040, 2300, 2000, 2340)
    ch = band_area(x, y, 2800, 3100, 2750, 3140)
    return 100 * cd / (cd + ch) if ch > 0 and cd + ch > 0 else np.nan


def summarize(path):
    spectra = defaultdict(list)
    spectra_by_digest = defaultdict(list)
    conflicts = defaultdict(list)
    seen = set()
    with open(path, newline='', encoding='utf-8-sig') as source:
        rows = csv.reader(source)
        if next(rows) != ['FileID', 'TimePoint', 'Borehole', 'Condition',
                          'Wavelength', 'Intensity']:
            raise ValueError('Unexpected BioStudies CSV header')
        for key, group in groupby(rows, itemgetter(0, 1, 2, 3)):
            if key in seen:
                raise ValueError(f'Noncontiguous spectrum: {key}')
            seen.add(key)
            _, time, borehole, condition = key
            if borehole == 'BA3A 270':
                points = np.array([row[4:] for row in group], dtype='<f8')
                ratio = score(points)
                spectra[time, condition].append(ratio)
                spectra_by_digest[hashlib.sha256(points.tobytes()).digest()].append(key)
                if condition.startswith('D2O') and '_H2O_' in key[0].upper():
                    conflicts[time, condition].append((key, ratio))
    print('Archived spectra by borehole:', dict(Counter(k[2] for k in seen)))
    controls = np.array([s for (_, c), group in spectra.items() if c == 'H2O'
                         for s in group if np.isfinite(s)])
    if not len(controls):
        raise ValueError('No valid BA3A H2O control spectra')
    threshold = np.quantile(controls, 0.975)
    low, high = np.quantile(controls, [0.95, 0.99])
    print(f'BA3A H2O threshold (97.5th percentile): {threshold:.6f}')
    print('time,condition,archived,valid,above_threshold,percent')
    for (time, condition), results in sorted(spectra.items()):
        valid = np.array([s for s in results if np.isfinite(s)])
        hits = np.count_nonzero(valid > threshold)
        percent = 100 * hits / len(valid) if len(valid) else float('nan')
        print(f'{time},{condition},{len(results)},{len(valid)},{hits},{percent:.2f}')
    print('Distinct numeric BA3A spectra:', len(spectra_by_digest))
    repeated = [group for group in spectra_by_digest.values() if len(group) > 1]
    print('Repeated numeric profiles:', len(repeated))
    print('Repeated profiles spanning time or condition:',
          sum(len({(key[1], key[3]) for key in group}) > 1 for group in repeated))
    print(f'BA3A H2O sensitivity thresholds (95%, 99%): {low:.6f}, {high:.6f}')
    for (time, condition), flagged in sorted(conflicts.items()):
        keys = {key for key, _ in flagged}
        shared = sum(sum(key in keys for key in group) for group in spectra_by_digest.values()
                     if any(key[3] == 'H2O' for key in group))
        hits = sum(value > threshold for _, value in flagged)
        main = spectra[time, condition]
        print(f'{time} {condition}, hits at 95% and 99% thresholds:',
              sum(value > low for value in main), sum(value > high for value in main))
        print(f'{time} {condition}: H2O in filename for {len(keys)} spectra; '
              f'{hits} exceed threshold; {shared} match a labelled H2O spectrum exactly.')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('csv_file')
    summarize(parser.parse_args().csv_file)
