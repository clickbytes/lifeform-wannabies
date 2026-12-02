"""Reproduce the well-level comparisons using the three FR logs from Dryad.

Usage: python analyses/vesicles.py directory_with_FR_logs
Requires Python >= 3.10 and openpyxl. Dataset DOI: 10.5061/dryad.fbg79cp99.
"""

import argparse
from ast import literal_eval
from itertools import islice
from pathlib import Path
import re
from statistics import correlation, mean

from openpyxl import load_workbook


WELLS = {f'{letter}{number}' for letter in 'ABCDEFGH' for number in range(1, 13)}
GENERATION_HEADER = re.compile(r"(?:[0-9]+|G1)?G([0-9]+)([DS])", re.IGNORECASE)


def generation_header(label):
    match = GENERATION_HEADER.fullmatch(str(label))
    return (int(match[1]), match[2].upper()) if match else None


def measurements(sheet, arm, *, allow_missing=False, generations=range(11)):
    rows = iter(sheet.values)
    header = next(rows)
    columns = {}
    for generation in generations:
        indices = [i for i, label in enumerate(header) if generation_header(label) == (generation, arm)]
        if len(indices) != 1:
            raise ValueError(f"{sheet.title}: expected one G{generation}{arm} reading column, found {len(indices)}")
        index, = indices
        columns[generation] = index
    results = {generation: {} for generation in columns}
    # The first block is the plate for this header (rows 2 through 97).
    for row in islice(rows, 96):
        well = row[0]
        if well in WELLS:
            for generation, index in columns.items():
                if well in results[generation]:
                    raise ValueError(f'Duplicate well {well}')
                try:
                    results[generation][well] = float(row[index])
                except (TypeError, ValueError):
                    if not allow_missing:
                        raise
                    results[generation][well] = float('nan')
    if any(set(plate) != WELLS for plate in results.values()):
        raise ValueError('Incomplete plate')
    return results


def transfer_map(sheet, generation, arm, *, repair=None):
    rows = iter(sheet.values)
    header = next(rows)
    donor_column, = [i for i in range(len(header) - 1)
                     if generation_header(header[i]) == (generation, arm)
                     and generation_header(header[i + 1]) == (generation + 1, arm)]
    parents, children = {}, set()
    for row_number, row in enumerate(rows, 2):
        if len(row) <= donor_column or not row[donor_column]:
            continue
        donor, recipients = row[donor_column:donor_column + 2]
        if repair is not None:
            donor, recipients = repair(row_number, donor, recipients)
        donor = donor.strip("' ")
        a, b = literal_eval(recipients)
        if donor not in WELLS or donor in parents or a == b or a in children or b in children:
            raise ValueError('Invalid assignment in transfer map')
        parents[donor] = (a, b)
        children.update([a, b])
    if len(parents) != 48 or children != WELLS:
        raise ValueError('Incomplete transfer map')
    return parents


def transfer_correlation(sheet, readings, generation, arm):
    pairs = transfer_map(sheet, generation, arm)
    return correlation([readings[generation][donor] for donor in pairs],
                       [mean(readings[generation + 1][child] for child in children)
                        for children in pairs.values()])


def summarize_founders(folder):
    print('file,arm,G0,G1,G2,G3,G4,G5,G6,G7,G8,G9,G10')
    for replicate in (1, 2, 3):
        path = folder / f'FR{replicate}_log.xlsx'
        book = load_workbook(path, read_only=True, data_only=True)
        try:
            for label, arm in [('dr', 'D'), ('sel', 'S')]:
                founders = {well: well for well in WELLS}
                counts = [len(founders)]
                for generation in range(10):
                    pairs = transfer_map(book[f'{label}code'], generation, arm)
                    founders = {child: founders[donor] for donor, children in pairs.items()
                                for child in children}
                    counts.append(len(set(founders.values())))
                print(path.name, arm, *counts, sep=',')
        finally:
            book.close()


def plot_differences(differences, destination):
    import matplotlib.pyplot as plt

    fig, axis = plt.subplots(figsize=(7, 3.5), layout='constrained')
    axis.axhline(0, color='#56636a', linewidth=1)
    for values, label, style in zip(differences, ['FR1', 'FR2', 'FR3'], ['o-', 's--', '^-.']):
        axis.plot(range(11), values, style, label=label, markersize=4)
    axis.set(xlabel='Transfer number', ylabel='Difference in mean absorbance A₄₀₀\n(selection − drift)',
             xticks=range(11))
    axis.spines[['right', 'top']].set_visible(False)
    axis.legend(frameon=False, ncol=3)
    destination.parent.mkdir(exist_ok=True, parents=True)
    fig.savefig(destination, dpi=180)
    plt.close(fig)


def summarize(folder, figure):
    print('file,arm,mean_G0,mean_G10,r_G0_to_G1,r_G9_to_G10')
    differences = []
    for replicate in (1, 2, 3):
        path = folder / f'FR{replicate}_log.xlsx'
        book = load_workbook(path, read_only=True, data_only=True)
        try:
            means = {}
            for label, arm in [('dr', 'D'), ('sel', 'S')]:
                values = measurements(book[f'{label}data'], arm)
                means[arm] = [mean(values[g].values()) for g in range(11)]
                mapping = book[f'{label}code']
                first = transfer_correlation(mapping, values, 0, arm)
                tenth = transfer_correlation(mapping, values, 9, arm)
                print(f'{path.name},{arm},{mean(values[0].values()):.6f},'
                      f'{mean(values[10].values()):.6f},{first:.6f},{tenth:.6f}')
            differences.append([s - d for s, d in zip(means['S'], means['D'])])
        finally:
            book.close()
    if figure:
        plot_differences(differences, figure)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('folder', type=Path)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--figure', type=Path, help='Optional PNG output (requires matplotlib)')
    mode.add_argument('--founders', action='store_true', help='Count G0 well families per generation')
    args = parser.parse_args()
    if args.founders:
        summarize_founders(args.folder)
    else:
        summarize(args.folder, args.figure)
