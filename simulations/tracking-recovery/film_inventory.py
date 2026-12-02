"""Locate the three presentation sections in the pinned Song et al. supplement."""

import argparse
import hashlib
from itertools import groupby
from pathlib import Path
import re
import subprocess

import numpy as np


def inventory(movie, ffmpeg):
    digest = hashlib.sha256(movie.read_bytes()).hexdigest()
    if digest != "61187555a5caea7bf3f46e7b59ab30182006c578c0833c87d5ff33b7b8c56033":
        raise ValueError("unexpected supplement checksum")
    decoded = subprocess.run(
        [ffmpeg, "-hide_banner", "-nostats", "-i", str(movie), "-vf", "scale=240:135,format=gray,showinfo",
         "-fps_mode", "passthrough", "-f", "rawvideo", "-pix_fmt", "gray", "pipe:1"],
        capture_output=True, check=True)
    frames = np.frombuffer(decoded.stdout, dtype=np.uint8).reshape(-1, 135, 240)
    times = re.findall(rb"\bn:\s*\d+\s+pts:\s*\d+\s+pts_time:([\d.]+)", decoded.stderr)
    if len(frames) != 1632 or len(times) != len(frames):
        raise ValueError("decoded frames and presentation times do not match the reviewed video")
    captions = frames[:, 76:104].astype(float)
    # These three reference layouts were identified visually on the original supplement.
    distances = [np.mean(np.abs(captions - captions[i]), axis=(1, 2)) for i in (60, 400, 1100)]
    labels = np.argmin(distances, axis=0)
    names = ("title", "five diatom panels", "one polystyrene sequence")
    for label, indices in groupby(range(len(frames)), key=lambda i: labels[i]):
        group = list(indices)
        first, last = group[0], group[-1]
        yield names[label], first, last, float(times[first]), float(times[last])


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("movie", type=Path)
    parser.add_argument("--ffmpeg", default="ffmpeg")
    args = parser.parse_args()
    print("section\tfirst_frame\tlast_frame\tfirst_pts_s\tlast_pts_s")
    for row in inventory(args.movie, args.ffmpeg):
        print(*row, sep="\t")
