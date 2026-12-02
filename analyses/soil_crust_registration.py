"""Fit the manual dry-to-wet landmark map and report held-out errors in pixels."""
import argparse
import hashlib
import json
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw


def bright_patches(rgb, polygon, threshold=210):
    """Return fully interior bright components of at least five pixels (8-connected)."""
    mask = Image.new("1", (rgb.shape[1], rgb.shape[0]))
    ImageDraw.Draw(mask).polygon([tuple(pt) for pt in polygon], fill=1)
    inside = np.asarray(mask)
    bright = (rgb.min(axis=2) >= threshold) & (np.ptp(rgb, axis=2) <= 25) & inside
    pool = set(zip(*np.where(bright)))
    centres = []
    boundary = 0
    while pool:
        component = [pool.pop()]
        touches_edge = False
        for y, x in component:
            for dy in (-1, 0, 1):
                for dx in (-1, 0, 1):
                    q = (y + dy, x + dx)
                    if not inside[q]:
                        touches_edge = True
                    if q in pool:
                        pool.remove(q)
                        component.append(q)
        if len(component) >= 5:
            if touches_edge:
                boundary += 1
            else:
                centres.append(np.mean(component, axis=0)[::-1])
    return sorted(centres, key=lambda p: p[0]), boundary


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("figure", type=Path, help="Full resolution PMC gr4.jpg")
    parser.add_argument("--threshold", type=int, choices=range(256), metavar="0..255", default=210)
    parser.add_argument("--radius", type=int, choices=range(1, 21), metavar="1..20", default=4)
    args = parser.parse_args()
    data = json.loads(Path(__file__).with_name("soil_crust_points.json").read_text())
    if hashlib.sha256(args.figure.read_bytes()).hexdigest() != data["sha256"]:
        parser.error("Expected the original 750 by 894 pixel Figure 4 JPEG.")
    fit = [p for p in data["points"] if p["role"] == "fit"]
    transform = np.linalg.solve([p["dry"] + [1] for p in fit], [p["wet"] for p in fit])
    errors = []
    for point in data["points"]:
        if point["role"] == "check":
            predicted = np.append(point["dry"], 1) @ transform
            error = np.linalg.norm(predicted - point["wet"])
            print(f"{point['feature']}: predicted {predicted.round(2)}, observed {point['wet']}, error {error:.2f} px")
            errors.append(error)
    print(f"Median {np.median(errors):.2f} px; maximum {max(errors):.2f} px")
    rgb = np.asarray(Image.open(args.figure).convert("RGB"))
    corners = [(35, 765), (205, 765), (205, 850), (35, 850)]
    wet_corners = [np.rint(np.append(p, 1) @ transform).astype(int) for p in corners]
    dry, dry_edge = bright_patches(rgb, corners, args.threshold)
    wet, wet_edge = bright_patches(rgb, wet_corners, args.threshold)
    projected = np.asarray([np.append(point, 1) @ transform for point in dry]).reshape(-1, 2)
    distances = np.linalg.norm(np.asarray(wet).reshape(-1, 1, 2) - projected, axis=2)
    candidates = distances <= args.radius
    print(f"Interior patches: dry {len(dry)}, wet {len(wet)}; boundary: dry {dry_edge}, wet {wet_edge}")
    for point, matches in zip(wet, candidates):
        state = "unmatched"
        if matches.any():
            state = "unique" if matches.sum() == 1 and candidates[:, matches].sum() == 1 else "ambiguous"
        print(f"Wet {point.round(1)}: {state}")


if __name__ == "__main__":
    main()
