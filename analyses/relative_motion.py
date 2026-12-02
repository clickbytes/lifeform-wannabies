"""Measure separation and orientation in the two previously identified late droplet tracks."""
import argparse
from itertools import combinations
from pathlib import Path

import numpy as np

from analysis_tables import write_table
from droplet_film import image_frames
from film_tracks import CUTOFFS, centre, continues, qualifying_masks


SEQUENCES = ((158, 164), (187, 191))


def geometry(movie):
    frames, changes = [], []
    for frame, gray in enumerate(image_frames(movie)):
        for start, end in SEQUENCES:
            if not start <= frame <= end:
                continue
            masks = qualifying_masks(gray)
            if masks is None:
                raise ValueError(f"Frame {frame}: the two spots fail the component or nesting rule")
            if frame != start and not continues(previous, masks[-1]):
                raise ValueError(f"Frames {frame - 1} to {frame}: brightest footprints lose continuity")
            previous = masks[-1]
            vectors = np.array([centre(right) - centre(left) for left, right in masks])
            spread = max(np.linalg.norm(a - b) for a, b in combinations(vectors, 2))
            if frame == start:
                first = vectors
                max_spread = spread
            else:
                max_spread = max(max_spread, spread)
            lengths = np.linalg.norm(vectors, axis=1)
            angles = np.degrees(np.arctan2(vectors[:, 1], vectors[:, 0]))
            for cutoff, (dx, dy), length, angle in zip(CUTOFFS, vectors, lengths, angles):
                frames.append(dict(start=start, end=end, frame=frame, cutoff=cutoff, dx_px=dx,
                                   dy_px=dy, distance_px=length, angle_deg=angle))
            if frame == end:
                net = vectors - first
                consistent = all(a @ b > 0 for a, b in combinations(net, 2))
                distance_change = lengths - np.linalg.norm(first, axis=1)
                for cutoff, (dx, dy), delta in zip(CUTOFFS, net, distance_change):
                    changes.append(dict(start=start, end=end, cutoff=cutoff, net_dx_px=dx,
                                        net_dy_px=dy, net_motion_px=np.hypot(dx, dy),
                                        distance_change_px=delta, max_cutoff_spread_px=max_spread,
                                        consistent_directions=bool(consistent)))
    return frames, changes


def draw(frames, path):
    import matplotlib.pyplot as plt

    fig, axes = plt.subplots(2, 2, figsize=(7.8, 4.8), layout="constrained")
    for col, (start, end) in enumerate(SEQUENCES):
        axes[0, col].set_title(f"Frames {start}–{end}")
        for cutoff, style, color in zip(CUTOFFS, ("o-", "s--", "^:"), ("#17676b", "#9d4319", "#474380")):
            rows = [r for r in frames if r["start"] == start and r["cutoff"] == cutoff]
            for ax, field in zip(axes[:, col], ("distance_px", "angle_deg")):
                ax.plot([r["frame"] for r in rows], [r[field] for r in rows], style,
                        color=color, markersize=4, label=str(cutoff))
                ax.set_xticks(range(start, end + 1))
                ax.spines[["top", "right"]].set_visible(False)
        axes[1, col].set_xlabel("Movie frame")
    axes[0, 0].set_ylabel("Separation (pixels)")
    axes[1, 0].set_ylabel("Angle (degrees)")
    handles, labels = axes[0, 0].get_legend_handles_labels()
    fig.legend(handles, labels, title="Brightness cutoff", loc="outside lower center",
               ncol=3, frameon=False)
    fig.savefig(path, dpi=180)
    plt.close(fig)


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("movie", type=Path)
    cli.add_argument("output", type=Path, help="directory for frame and endpoint tables")
    cli.add_argument("--figure", type=Path, help="optional figure path (requires Matplotlib)")
    args = cli.parse_args()
    frames, changes = geometry(args.movie)
    args.output.mkdir(parents=True, exist_ok=True)
    write_table(args.output / "relative-frames.tsv", frames)
    write_table(args.output / "relative-endpoints.tsv", changes)
    if args.figure:
        draw(frames, args.figure)
