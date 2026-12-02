"""Reproduce the Fig. 2 equilibrium-size transcription from the publisher image (requires Pillow)."""

import argparse
import hashlib
import statistics
from pathlib import Path

from PIL import Image


URL = "https://journals.plos.org/plosone/article/figure/image?size=large&id=10.1371/journal.pone.0118300.g002"
SHA256 = "75946f318d3f1c92c3fa5c39f7da641a31f3f0006d03314d66d326f4a1d21dce"
TEMPS = (22, 24, 26, 28, 30, 32, 35, 40)


def trace_centre(pixels, x0, side, colour):
    # Outside the marker and error-bar caps, the connecting stroke is locally straight.
    points = []
    for dx in range(18, 35):
        x = round(x0 + side * dx)
        ys = [y for y in range(32, 763) if colour(*pixels[x, y])]
        if ys:
            points.append((x, statistics.median(ys)))
    if len(points) < 6:
        return None
    slope = statistics.median(
        (v - y) / (u - x) for i, (x, y) in enumerate(points) for u, v in points[i + 1 :]
    )
    return statistics.median(y - slope * (x - x0) for x, y in points)


def extract(path):
    if hashlib.sha256(path.read_bytes()).hexdigest() != SHA256:
        raise ValueError("unexpected figure checksum")
    image = Image.open(path).convert("RGB")
    pixels = image.load()
    colours = {
        7.3: lambda r, g, b: g > max(r, b) + 60,
        7.5: lambda r, g, b: r > max(g, b) + 80,
        7.7: lambda r, g, b: b > max(r, g) + 80,
        8.0: lambda r, g, b: max(r, g, b) < 60,
    }
    lines = ["temperature_c\tph\tmean_size_um"]
    for t in TEMPS:
        x0 = 146.1 + (t - 20) * (1149.8 - 146.1) / 20
        for ph, colour in colours.items():
            sides = [s for s in (-1, 1) if not (s < 0 and t == TEMPS[0] or s > 0 and t == TEMPS[-1])]
            # At 26 C the red stroke overlaps the incoming green stroke. The outgoing
            # green segment is clear and meets the partially visible marker near y=448.
            if (t, ph) == (26, 7.3):
                sides = [1]
            ys = [y for s in sides if (y := trace_centre(pixels, x0, s, colour)) is not None]
            if not ys or max(ys) - min(ys) > 9.34:
                raise ValueError(f"review marker at {t} C and pH {ph}: {ys}")
            size = (773.7 - statistics.mean(ys)) * 8 / (773.7 - 26.5)
            lines.append(f"{t}\t{ph:.1f}\t{size:.1f}")
    return "\n".join(lines) + "\n"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("figure", type=Path)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    out = extract(args.figure)
    if args.check:
        if out != Path(__file__).with_name("chen-size.tsv").read_text(encoding="utf-8"):
            parser.exit(1, "The figure transcription differs.\n")
    else:
        print(out, end="")
