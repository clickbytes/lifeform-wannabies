"""Reproduce the well-level comparisons using the three FR logs from Dryad.

Usage: python analizy/pecherzyki.py directory_with_FR_logs
Requires Python >= 3.10 and openpyxl. Dataset DOI: 10.5061/dryad.fbg79cp99.
"""

import argparse
from ast import literal_eval
from itertools import islice
from pathlib import Path
from statistics import correlation, mean

from openpyxl import load_workbook


WELLS = {f'{letter}{number}' for letter in 'ABCDEFGH' for number in range(1, 13)}


def measurements(sheet, arm):
    rows = iter(sheet.values)
    header = next(rows)
    columns = {}
    for generation in range(11):
        suffix = f'G{generation}{arm}'
        index, = [i for i, label in enumerate(header) if str(label).endswith(suffix)]
        columns[generation] = index
    results = {generation: {} for generation in columns}
    # The first block is the plate for this header (rows 2 through 97).
    for row in islice(rows, 96):
        well = row[0]
        if well in WELLS:
            for generation, index in columns.items():
                if well in results[generation]:
                    raise ValueError(f'Duplicate well {well}')
                results[generation][well] = float(row[index])
    if set(results[0]) != WELLS:
        raise ValueError('Incomplete plate')
    return results


def transfer_correlation(sheet, readings, generation, arm):
    rows = iter(sheet.values)
    header = next(rows)
    donor_column, = [i for i in range(len(header) - 1)
                     if str(header[i]).endswith(f'G{generation}{arm}')
                     and str(header[i + 1]).endswith(f'G{generation + 1}{arm}')]
    parents, children = {}, set()
    for row in rows:
        if len(row) <= donor_column or not row[donor_column]:
            continue
        donor = row[donor_column].strip("' ")
        a, b = literal_eval(row[donor_column + 1])
        if donor in parents or a == b or a in children or b in children:
            raise ValueError('Repeated assignment in transfer map')
        parents[donor] = mean([readings[generation + 1][a], readings[generation + 1][b]])
        children.update([a, b])
    if len(parents) != 48 or children != WELLS:
        raise ValueError('Incomplete transfer map')
    return correlation([readings[generation][key] for key in parents], list(parents.values()))


def plot_differences(differences, destination):
    import matplotlib.pyplot as plt

    fig, axis = plt.subplots(figsize=(7, 3.5), layout='constrained')
    axis.axhline(0, color='#56636a', linewidth=1)
    for values, label, style in zip(differences, ['FR1', 'FR2', 'FR3'], ['o-', 's--', '^-.']):
        axis.plot(range(11), values, style, label=label, markersize=4)
    axis.set(xlabel='Numer transferu', ylabel='Różnica średniej absorbancji A₄₀₀\n(selekcja − dryf)',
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
    parser.add_argument('--figure', type=Path, help='Optional PNG output (requires matplotlib)')
    args = parser.parse_args()
    summarize(args.folder, args.figure)
