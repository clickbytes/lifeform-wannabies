"""Score the first eligible one-to-two transition in the Song supplement's diatom panels.

The question, the observation unit, the eligibility rule, the four measurements and the
decision rule are fixed in iterations/plan-film-breakup.md, written before any frame of a
transition was scored. This script implements that protocol and nothing else. It reports
numbers; the card cards/OC-0002.md states what they mean.

The film is not in the repository. Give the path to the pinned MP4; its checksum is
verified before anything is decoded.
"""

import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys

import numpy as np

CHECKSUM = "61187555a5caea7bf3f46e7b59ab30182006c578c0833c87d5ff33b7b8c56033"
FIRST_FRAME, LAST_FRAME = 163, 703          # the diatom section, zero-based, inclusive
WIDTH, HEIGHT = 960, 540                    # working resolution; areas below are in these pixels
BAND = (80, 300)                            # rows holding the aggregates, below the panel labels
MIN_AREA = 50                               # an accepted component, in working pixels
BEFORE, AFTER = 20, 10                      # the settled window and the confirmation window
WAIST_RATIO = 1 / 3                         # a cut below this share of the widest cut is a waist
NULL_DRAWS = 100


def decode(movie, ffmpeg):
    """Return the diatom section as (frames, rows, columns) of grey level."""
    digest = hashlib.sha256(Path(movie).read_bytes()).hexdigest()
    if digest != CHECKSUM:
        raise ValueError(f"unexpected supplement checksum: {digest}")
    select = f"select='between(n\\,{FIRST_FRAME}\\,{LAST_FRAME})'"
    decoded = subprocess.run(
        [ffmpeg, "-hide_banner", "-nostats", "-i", str(movie),
         "-vf", f"{select},scale={WIDTH}:{HEIGHT},format=gray",
         "-fps_mode", "passthrough", "-f", "rawvideo", "-pix_fmt", "gray", "pipe:1"],
        capture_output=True, check=True).stdout
    frames = np.frombuffer(decoded, dtype=np.uint8).reshape(-1, HEIGHT, WIDTH)
    expected = LAST_FRAME - FIRST_FRAME + 1
    if len(frames) != expected:
        raise ValueError(f"decoded {len(frames)} frames, expected {expected}")
    return frames


def panel_columns(section):
    """Split the band into panels at columns that stay dark for the whole section.

    This is layout, not evidence about any event: it uses only where the panels are, and is
    computed before any object is counted.
    """
    band = section[:, BAND[0]:BAND[1], :]
    brightest = band.max(axis=(0, 1)).astype(int)
    dark = brightest < 32
    gaps, run = [], None
    for x, is_dark in enumerate(dark):
        if is_dark and run is None:
            run = x
        elif not is_dark and run is not None:
            if x - run >= 8:
                gaps.append((run, x))
            run = None
    if run is not None and WIDTH - run >= 8:
        gaps.append((run, WIDTH))
    cuts = [0] + [(a + b) // 2 for a, b in gaps if a > 0 and b < WIDTH] + [WIDTH]
    panels = [(cuts[i], cuts[i + 1]) for i in range(len(cuts) - 1)]
    return [(a, b) for a, b in panels if (brightest[a:b] >= 32).any()]


def runs_of(mask):
    """Every maximal true run of every row, in row-major order.

    Returns the row, the first column and the column after the last of each run.
    A column of background is inserted on both sides of every row before the rows
    are laid end to end, so one difference over the whole panel finds all the
    boundaries at once and no run can straddle two rows. This visits the runs
    rather than all 960 columns of every row, and it does so in one pass per
    panel instead of one per row: the runs, and their order, are unchanged.
    """
    rows, cols = mask.shape
    padded = np.zeros((rows, cols + 2), dtype=np.int8)
    padded[:, 1:cols + 1] = mask
    edges = np.diff(padded.ravel())
    stride = cols + 2
    start = np.flatnonzero(edges == 1) + 1
    end = np.flatnonzero(edges == -1) + 1
    return start // stride, start % stride - 1, end % stride - 1


def components(mask):
    """Label 4-connected components by runs, then merge with union-find. Returns a label image.

    Every row is read left to right and every run is given the smallest label it
    touches in the row above, the others being merged into it. The order of those
    operations fixes the numbering, so it is preserved exactly: the two saved
    measurements in cards/OC-0002.md reproduce their recorded SHA-256.
    """
    rows, cols = mask.shape
    parent = [0]
    labels = np.zeros(mask.shape, dtype=np.int32)

    def find(a):
        while parent[a] != a:
            parent[a] = parent[parent[a]]
            a = parent[a]
        return a

    def union(a, b):
        ra, rb = find(a), find(b)
        if ra != rb:
            parent[max(ra, rb)] = min(ra, rb)

    run_row, run_start, run_end = runs_of(mask)
    bounds = np.searchsorted(run_row, np.arange(rows + 1)).tolist()
    run_start, run_end = run_start.tolist(), run_end.tolist()

    previous = []
    for y in range(rows):
        current = []
        for k in range(bounds[y], bounds[y + 1]):
            start, x = run_start[k], run_end[k]
            # Every column of a run in the row above carries that run's own label,
            # so the labels the run touches are the labels of the runs it overlaps.
            touching = sorted({label for a, b, label in previous
                               if not (b <= start or a >= x)})
            if touching:
                label = touching[0]
                for other in touching[1:]:
                    union(label, other)
            else:
                parent.append(len(parent))
                label = len(parent) - 1
            labels[y, start:x] = label
            current.append((start, x, label))
        previous = current
    if len(parent) > 1:
        roots = np.array([find(i) for i in range(len(parent))], dtype=np.int32)
        order = {root: i + 1 for i, root in enumerate(sorted(set(roots[1:])))}
        remap = np.zeros(len(parent), dtype=np.int32)
        for i in range(1, len(parent)):
            remap[i] = order[roots[i]]
        labels = remap[labels]
    return labels


def accepted(labels):
    """Areas, in descending order, of the components that pass the minimum area."""
    if labels.max() == 0:
        return np.zeros(0, dtype=int), labels
    counts = np.bincount(labels.ravel())
    counts[0] = 0
    keep = np.flatnonzero(counts >= MIN_AREA)
    mask = np.isin(labels, keep)
    return np.sort(counts[keep])[::-1], np.where(mask, labels, 0)


def waist(labels, label):
    """Smallest interior cut of one component, as a share of its widest cut, over both axes."""
    piece = labels == label
    best = 1.0
    for axis_profile in (piece.sum(axis=0), piece.sum(axis=1)):
        present = np.flatnonzero(axis_profile)
        if len(present) < 5:
            continue
        low, high = present[0], present[-1]
        span = high - low + 1
        inner = axis_profile[low + int(0.15 * span):high + 1 - int(0.15 * span)]
        if inner.size and axis_profile.max():
            best = min(best, inner.min() / axis_profile.max())
    return best


def score_panel(section, bounds, name):
    left, right = bounds
    band = section[:, BAND[0]:BAND[1], left:right]
    calibration = band[:10].astype(float)
    cut = 0.5 * (np.median(calibration) + np.percentile(calibration, 99.5))
    per_frame = []
    for frame in band:
        labels = components(frame > cut)
        areas, labels = accepted(labels)
        touches = False
        if labels.max():
            edge = np.concatenate([labels[0], labels[-1], labels[:, 0], labels[:, -1]])
            touches = bool(edge.max())
        per_frame.append({"count": int(len(areas)), "areas": areas.tolist(),
                          "touches_border": touches, "labels": labels})
    counts = np.array([f["count"] for f in per_frame])

    transition = None
    for i in range(BEFORE, len(counts) - AFTER):
        if counts[i - 1] != 1 or counts[i] != 2:
            continue
        if not (counts[i - BEFORE:i] == 1).all():
            continue
        if not (counts[i:i + AFTER] == 2).all():
            continue
        if min(per_frame[i]["areas"]) < MIN_AREA:
            continue
        if per_frame[i]["touches_border"]:
            continue
        transition = i
        break

    result = {"panel": name, "columns": [int(left), int(right)], "threshold": round(float(cut), 2),
              "frames_with_one": int((counts == 1).sum()),
              "frames_with_two": int((counts == 2).sum()),
              "frames_with_other": int(((counts != 1) & (counts != 2)).sum()),
              "transition": None}
    if transition is None:
        return result, counts, per_frame

    waists = []
    for j in range(transition - 1, max(transition - 1 - BEFORE, -1), -1):
        if per_frame[j]["count"] != 1:
            break
        labels = per_frame[j]["labels"]
        label = int(np.bincount(labels.ravel())[1:].argmax() + 1)
        ratio = waist(labels, label)
        waists.append(round(float(ratio), 4))
        if ratio >= WAIST_RATIO:
            break
    consecutive = 0
    for ratio in waists:
        if ratio < WAIST_RATIO:
            consecutive += 1
        else:
            break

    before = np.median([sum(per_frame[j]["areas"]) for j in range(transition - BEFORE, transition)])
    after = np.median([sum(per_frame[j]["areas"]) for j in range(transition, transition + AFTER)])

    steady = np.flatnonzero(counts == 1)
    rng = np.random.default_rng(20261203)
    null = []
    runs = []
    start = None
    for i in range(len(counts)):
        if counts[i] == 1 and start is None:
            start = i
        elif counts[i] != 1 and start is not None:
            runs.append((start, i))
            start = None
    if start is not None:
        runs.append((start, len(counts)))
    usable = [r for r in runs if r[1] - r[0] >= BEFORE + AFTER]
    for _ in range(NULL_DRAWS):
        if not usable:
            break
        a, b = usable[rng.integers(len(usable))]
        origin = int(rng.integers(a, b - BEFORE - AFTER + 1))
        lhs = np.median([sum(per_frame[j]["areas"]) for j in range(origin, origin + BEFORE)])
        rhs = np.median([sum(per_frame[j]["areas"])
                         for j in range(origin + BEFORE, origin + BEFORE + AFTER)])
        if lhs:
            null.append(rhs / lhs)
    null = np.array(null)

    border = any(per_frame[j]["touches_border"] for j in range(transition - BEFORE, transition))
    ratio = float(after / before) if before else float("nan")
    low, high = (float(np.percentile(null, 5)), float(np.percentile(null, 95))) if null.size else (float("nan"),) * 2

    result["transition"] = {
        "frame_in_section": int(transition),
        "frame_in_film": int(FIRST_FRAME + transition),
        "waist_ratios_before": waists,
        "consecutive_waist_frames": int(consecutive),
        "area_before": float(before), "area_after": float(after), "area_ratio": round(ratio, 4),
        "null_draws": int(null.size),
        "null_5th": round(low, 4), "null_95th": round(high, 4),
        "null_width_percent": round(100 * (high - low) / 2, 2) if null.size else None,
        "border_touched_before": bool(border),
    }
    return result, counts, per_frame


def decide(transition):
    """The decision rule of the protocol, applied without further judgement."""
    if transition is None:
        return "no_record", "no eligible transition"
    reasons = []
    if transition["consecutive_waist_frames"] < 2:
        reasons.append("fewer than two consecutive frames with a waist")
    if transition["border_touched_before"]:
        reasons.append("a component touched the panel border before the transition")
    if not (transition["null_5th"] <= transition["area_ratio"] <= transition["null_95th"]):
        reasons.append("the area ratio lies outside the central 90 per cent of the no-event null")
    if transition["null_width_percent"] is None or transition["null_width_percent"] > 10:
        reasons.append("the no-event area null is wider than plus or minus ten per cent")
    return ("distinguishes", "every criterion met") if not reasons else ("does_not_distinguish", "; ".join(reasons))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("movie", type=Path)
    parser.add_argument("--ffmpeg", default="ffmpeg")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args()
    # Python on Windows would write CRLF, and the saved output is committed with LF, so the
    # same command would give a different SHA-256 on each platform. Write LF everywhere.
    sys.stdout.reconfigure(newline="\n")

    section = decode(args.movie, args.ffmpeg)
    panels = panel_columns(section)
    names = "abcde"
    report = {"checksum": CHECKSUM, "section_frames": [FIRST_FRAME, LAST_FRAME],
              "resolution": [WIDTH, HEIGHT], "band_rows": list(BAND),
              "panels": [], "scored": None, "outcome": None, "reason": None}
    for index, bounds in enumerate(panels):
        name = names[index] if index < len(names) else str(index)
        summary, _, _ = score_panel(section, bounds, name)
        report["panels"].append(summary)
        if summary["transition"] and report["scored"] is None:
            report["scored"] = name
            report["outcome"], report["reason"] = decide(summary["transition"])
    if report["scored"] is None:
        report["outcome"], report["reason"] = decide(None)

    if args.json:
        json.dump(report, sys.stdout, indent=2)
        print()
        return
    print(f"panels found: {len(report['panels'])}")
    for panel in report["panels"]:
        print(f"\npanel {panel['panel']}  columns {panel['columns']}  threshold {panel['threshold']}")
        print(f"  frames with one object {panel['frames_with_one']}, two {panel['frames_with_two']}, "
              f"other {panel['frames_with_other']}")
        if panel["transition"]:
            for key, value in panel["transition"].items():
                print(f"  {key}: {value}")
        else:
            print("  no eligible transition")
    print(f"\nscored panel: {report['scored']}\noutcome: {report['outcome']}\nreason: {report['reason']}")


if __name__ == "__main__":
    main()
