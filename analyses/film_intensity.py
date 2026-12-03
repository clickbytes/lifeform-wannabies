"""Measure total excess brightness across the transitions the first film measurement fixed.

The first measurement, analyses/film_breakup.py, scored projected area above a fixed
threshold and found it falling at every separation, below each panel's own event-free null.
A quantity that falls at the event it is meant to conserve is not a conservation test.
iterations/plan-film-intensity.md replaces it with total excess brightness over the panel's
own background, with no clipping and no threshold, and fixes the decision rule in advance.
This script implements that protocol and nothing else.

Nothing here selects an event. The transition in each panel is read from
analyses/film_breakup.json, so it is the one the first measurement already fixed. The panels,
the row band, the working resolution, the window lengths and the null's generator seed come
from film_breakup, which is imported rather than copied: its output is published with a
checksum and is not modified.

The film is not in the repository. Give the path to the pinned MP4; film_breakup.decode
verifies its checksum before anything is decoded.
"""

import argparse
import json
from pathlib import Path
import sys

import numpy as np

sys.path.insert(0, str(Path(__file__).resolve().parent))
import film_breakup
from film_breakup import AFTER, BAND, BEFORE, FIRST_FRAME, MIN_AREA, NULL_DRAWS

FIRST_RESULT = Path(__file__).resolve().parent / "film_breakup.json"
SEED = 20261203              # the null's generator seed, the same one the area null used
NULL_LIMIT = 10.0            # a usable null is narrower than plus or minus this per cent
CLIP_TOLERANCE = 0.02        # the synthetic conservation check's tolerance on a ratio of one


def total_excess(panel_frame):
    """The protocol's quantity: sum of grey level minus the panel's median, no clipping."""
    frame = panel_frame.astype(float)
    return float((frame - np.median(frame)).sum())


def clipped_excess(panel_frame):
    """The same sum with negatives clipped at zero, which the protocol forbids.

    Computed only to show what the prohibition costs. It is never used for a result.
    """
    frame = panel_frame.astype(float)
    return float(np.clip(frame - np.median(frame), 0.0, None).sum())


def backgrounds(panel):
    """What clipping would have to remove: the background level and the mass below it.

    The protocol forbids clipping negatives at zero. Whether the prohibition changes any
    number on this record is a question about the record, so it is measured rather than
    assumed, over every frame of the panel and not only the scored window.
    """
    levels, below, mass = [], [], []
    for frame in panel:
        values = frame.astype(float)
        background = float(np.median(values))
        difference = values - background
        levels.append(background)
        below.append(float((difference < 0).mean()))
        mass.append(float(-difference[difference < 0].sum()))
    reference = float(np.median([total_excess(frame) for frame in panel]))
    return {"median_level_min": min(levels), "median_level_max": max(levels),
            "fraction_below_background_max": round(max(below), 8),
            "mass_below_background_max": round(max(mass), 4),
            "mass_below_background_max_percent":
                round(100 * max(mass) / reference, 6) if reference else None}


def accepted_counts(section, bounds, name):
    """Accepted-component counts per frame, taken exactly as the first measurement takes them.

    film_breakup.score_panel sets the per-panel threshold from the panel's first ten frames
    and labels and filters components; calling it is what makes "a steady count of one" mean
    the same thing in both measurements. Its own transition search is ignored here.
    """
    summary, counts, _ = film_breakup.score_panel(section, bounds, name)
    return summary, np.asarray(counts)


def steady_runs(counts):
    """Runs of frames with an accepted count of one, long enough to hold a whole window."""
    runs, start = [], None
    for i in range(len(counts)):
        if counts[i] == 1 and start is None:
            start = i
        elif counts[i] != 1 and start is not None:
            runs.append((start, i))
            start = None
    if start is not None:
        runs.append((start, len(counts)))
    return [r for r in runs if r[1] - r[0] >= BEFORE + AFTER]


def window_ratio(values, transition):
    """Median over the AFTER frames from the transition over the median over the BEFORE before."""
    before = float(np.median(values[transition - BEFORE:transition]))
    after = float(np.median(values[transition:transition + AFTER]))
    return before, after, (after / before if before else float("nan"))


def event_free_null(values, counts):
    """The ratio on NULL_DRAWS event-free window pairs, drawn as the area null drew them."""
    usable = steady_runs(counts)
    rng = np.random.default_rng(SEED)
    draws = []
    for _ in range(NULL_DRAWS):
        if not usable:
            break
        a, b = usable[rng.integers(len(usable))]
        origin = int(rng.integers(a, b - BEFORE - AFTER + 1))
        lhs = float(np.median(values[origin:origin + BEFORE]))
        rhs = float(np.median(values[origin + BEFORE:origin + BEFORE + AFTER]))
        if lhs:
            draws.append(rhs / lhs)
    return np.array(draws)


def summarise(values, counts, transition):
    """The ratio, the null and where the ratio falls relative to it, for one measure."""
    before, after, ratio = window_ratio(values, transition)
    null = event_free_null(values, counts)
    low = float(np.percentile(null, 5)) if null.size else float("nan")
    high = float(np.percentile(null, 95)) if null.size else float("nan")
    width = round(100 * (high - low) / 2, 2) if null.size else None
    if not null.size or not np.isfinite(ratio):
        position = "undetermined"
    elif ratio < low:
        position = "below"
    elif ratio > high:
        position = "above"
    else:
        position = "inside"
    return {
        "excess_before": round(before, 2),
        "excess_after": round(after, 2),
        "ratio": round(ratio, 4),
        "null_draws": int(null.size),
        "null_5th": round(low, 4),
        "null_95th": round(high, 4),
        "null_width_percent": width,
        "position": position,
    }


def score_panel(section, bounds, name, transition):
    """Total excess for one panel at the transition the first measurement fixed."""
    left, right = bounds
    summary, counts = accepted_counts(section, bounds, name)
    panel = section[:, BAND[0]:BAND[1], left:right]
    result = {"panel": name, "columns": [int(left), int(right)],
              "threshold": summary["threshold"],
              "frames_with_one": summary["frames_with_one"],
              "steady_runs": len(steady_runs(counts)),
              "transition": None}
    if transition is None:
        return result
    plain = np.array([total_excess(frame) for frame in panel])
    clipped = np.array([clipped_excess(frame) for frame in panel])
    measured = summarise(plain, counts, transition)
    measured["frame_in_section"] = int(transition)
    measured["frame_in_film"] = int(FIRST_FRAME + transition)
    measured["background"] = backgrounds(panel)
    measured["clipped"] = summarise(clipped, counts, transition)
    measured["clipping_shifts_ratio_percent"] = round(
        100 * (measured["clipped"]["ratio"] - measured["ratio"]) / measured["ratio"], 3)
    measured["clipping_shifts_excess_before_percent"] = round(
        100 * (measured["clipped"]["excess_before"] - measured["excess_before"])
        / measured["excess_before"], 3)
    result["transition"] = measured
    return result


def decide(panel):
    """The protocol's decision rule, applied without further judgement.

    Rules 1 to 4 of iterations/plan-film-intensity.md. The protocol names three cases for a
    usable measure's ratio: inside the central 90 per cent of the null, below it, and the
    measure being unusable. A ratio above the null is not one of its cases; it is reported as
    unstated_by_protocol rather than forced into a neighbouring rule.
    """
    if panel is None or panel["transition"] is None:
        return "no_record", None, "no eligible transition was fixed for this panel"
    measured = panel["transition"]
    width = measured["null_width_percent"]
    if width is None or width > NULL_LIMIT:
        return ("does_not_distinguish", 4,
                "the event-free null of the total-excess measure is wider than plus or minus "
                f"{NULL_LIMIT:g} per cent, so the measure is not usable")
    if measured["position"] == "inside":
        return ("distinguishes", 2,
                "the measure is usable and the ratio lies inside the central 90 per cent of "
                "its null, so total brightness is conserved across the separation while area "
                "is not")
    if measured["position"] == "below":
        return ("does_not_distinguish", 3,
                "the measure is usable and the ratio lies below the null, so light is leaving "
                "the panel rather than merely dimming")
    return ("unstated_by_protocol", None,
            "the measure is usable and the ratio lies above the null, a case the protocol's "
            "decision rule does not name")


def read_transitions(path):
    """The transitions the first measurement fixed, by panel name, from its saved output."""
    first = json.loads(Path(path).read_text())
    return first, {panel["panel"]: (panel["transition"]["frame_in_section"]
                                    if panel["transition"] else None)
                   for panel in first["panels"]}


def conservation_check():
    """A blob of fixed total brightness splits into two thinner ones. Nothing real is used.

    Total excess must return a ratio of one; area above a threshold fixed on the compact
    object must not. This is the whole claim of the new measure, so it is checked before any
    frame of the film is read.
    """
    rows, cols = BAND[1] - BAND[0], 60
    frames = np.zeros((BEFORE + AFTER, rows, cols), dtype=np.uint8)
    rng = np.random.default_rng(7)
    background, carried = 20, 20000.0
    for index in range(len(frames)):
        frame = np.full((rows, cols), float(background))
        if index < BEFORE:                       # one compact blob, 100 pixels
            frame[20:30, 25:35] += carried / 100
        else:                                    # two thin blobs, 250 pixels, same total
            frame[18:23, 10:35] += carried / 250
            frame[28:33, 25:50] += carried / 250
        frame += rng.normal(0.0, 2.0, frame.shape)
        frames[index] = np.clip(np.rint(frame), 0, 255).astype(np.uint8)

    excess = np.array([total_excess(frame) for frame in frames])
    _, _, excess_ratio = window_ratio(excess, BEFORE)
    clipped = np.array([clipped_excess(frame) for frame in frames])
    _, _, clipped_ratio = window_ratio(clipped, BEFORE)

    calibration = frames[:10].astype(float)      # the first measurement's threshold rule
    cut = 0.5 * (np.median(calibration) + np.percentile(calibration, 99.5))
    areas = []
    for frame in frames:
        accepted, _ = film_breakup.accepted(film_breakup.components(frame > cut))
        areas.append(float(accepted.sum()))
    _, _, area_ratio = window_ratio(np.array(areas), BEFORE)

    passed = abs(excess_ratio - 1.0) <= CLIP_TOLERANCE and abs(area_ratio - 1.0) > CLIP_TOLERANCE
    return {"carried_brightness": carried, "pixels_before": 100, "pixels_after": 250,
            "area_threshold": round(float(cut), 2), "minimum_accepted_area": MIN_AREA,
            "total_excess_ratio": round(float(excess_ratio), 6),
            "area_ratio": round(float(area_ratio), 6),
            "clipped_total_excess_ratio": round(float(clipped_ratio), 6),
            "clipping_shifts_ratio_percent":
                round(100 * (clipped_ratio - excess_ratio) / excess_ratio, 4),
            "tolerance": CLIP_TOLERANCE, "passed": bool(passed)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("movie", nargs="?", type=Path)
    parser.add_argument("--ffmpeg", default="ffmpeg")
    parser.add_argument("--first", type=Path, default=FIRST_RESULT,
                        help="the first measurement's saved output, which fixes the transitions")
    parser.add_argument("--json", action="store_true")
    parser.add_argument("--check", action="store_true",
                        help="run the synthetic conservation check alone and exit")
    args = parser.parse_args()
    # Python on Windows would write CRLF, and the saved output is committed with LF, so the
    # same command would give a different SHA-256 on each platform. Write LF everywhere.
    sys.stdout.reconfigure(newline="\n")

    if args.check:
        check = conservation_check()
        if args.json:
            json.dump(check, sys.stdout, indent=2)
            print()
        else:
            print("synthetic conservation check")
            for key, value in check.items():
                print(f"  {key}: {value}")
        raise SystemExit(0 if check["passed"] else 1)

    if args.movie is None:
        parser.error("the movie is required unless --check is given")

    check = conservation_check()
    if not check["passed"]:
        raise SystemExit(f"synthetic conservation check failed: {check}")

    first, transitions = read_transitions(args.first)
    section = film_breakup.decode(args.movie, args.ffmpeg)
    panels = film_breakup.panel_columns(section)
    names = "abcde"
    report = {"checksum": film_breakup.CHECKSUM,
              "section_frames": [FIRST_FRAME, film_breakup.LAST_FRAME],
              "resolution": list(first["resolution"]), "band_rows": list(BAND),
              "windows": {"before": BEFORE, "after": AFTER},
              "null": {"draws": NULL_DRAWS, "seed": SEED, "limit_percent": NULL_LIMIT},
              "transitions_from": str(args.first.name),
              "conservation_check": check,
              "panels": [], "scored": None, "outcome": None, "rule": None, "reason": None}
    for index, bounds in enumerate(panels):
        name = names[index] if index < len(names) else str(index)
        panel = score_panel(section, bounds, name, transitions.get(name))
        report["panels"].append(panel)
        if panel["transition"] and report["scored"] is None:
            report["scored"] = name
            report["outcome"], report["rule"], report["reason"] = decide(panel)
    if report["scored"] is None:
        report["outcome"], report["rule"], report["reason"] = decide(None)
    report["directions"] = {panel["panel"]:
                            (panel["transition"]["position"] if panel["transition"] else None)
                            for panel in report["panels"]}

    if args.json:
        json.dump(report, sys.stdout, indent=2)
        print()
        return

    print("synthetic conservation check")
    print(f"  total excess ratio {check['total_excess_ratio']}, "
          f"area ratio {check['area_ratio']}, passed {check['passed']}")
    print(f"  the same ratio with negatives clipped at zero: "
          f"{check['clipped_total_excess_ratio']} "
          f"({check['clipping_shifts_ratio_percent']} per cent)")
    print("\nno-clipping check on the real panels, over every frame")
    for panel in report["panels"]:
        if not panel["transition"]:
            continue
        background = panel["transition"]["background"]
        print(f"  panel {panel['panel']}: background median "
              f"{background['median_level_min']} to {background['median_level_max']}, "
              f"pixels below it at most {background['fraction_below_background_max']}, "
              f"ratio shift from clipping "
              f"{panel['transition']['clipping_shifts_ratio_percent']} per cent")
    print(f"\npanels found: {len(report['panels'])}")
    header = (f"{'panel':<6}{'frame':>7}{'ratio':>9}{'null 5th':>10}{'null 95th':>11}"
              f"{'half-width %':>14}{'position':>10}{'clip shift %':>14}")
    print(f"\n{header}")
    for panel in report["panels"]:
        measured = panel["transition"]
        if not measured:
            print(f"{panel['panel']:<6}{'none':>7}"
                  f"{'-':>9}{'-':>10}{'-':>11}{'-':>14}{'-':>10}{'-':>14}")
            continue
        print(f"{panel['panel']:<6}{measured['frame_in_film']:>7}{measured['ratio']:>9.4f}"
              f"{measured['null_5th']:>10.4f}{measured['null_95th']:>11.4f}"
              f"{measured['null_width_percent']:>14.2f}{measured['position']:>10}"
              f"{measured['clipping_shifts_ratio_percent']:>14.3f}")
    print(f"\nscored panel: {report['scored']}")
    print(f"outcome: {report['outcome']}  (rule {report['rule']})")
    print(f"reason: {report['reason']}")


if __name__ == "__main__":
    main()
