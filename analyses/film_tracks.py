"""Track 2D footprints in the same uncropped-resolution observation window as the profile analysis."""
import argparse
from pathlib import Path

import numpy as np
from droplet_film import image_frames


CUTOFFS = (160, 190, 220)


def spots(gray, threshold):
    height, width = gray.shape
    pool = set(zip(*np.where(gray >= threshold)))
    result = []
    while pool:
        points = [pool.pop()]
        for y, x in points:
            for dy in (-1, 0, 1):
                for dx in (-1, 0, 1):
                    q = (y + dy, x + dx)
                    if q in pool:
                        pool.remove(q)
                        points.append(q)
        ys, xs = zip(*points)
        if (len(points) >= 12 and max(xs)-min(xs)+1 >= 6 and
                0 < min(xs) and max(xs) < width-1 and 0 < min(ys) and max(ys) < height-1):
            result.append(set(points))
    return sorted(result, key=lambda spot: np.mean([x for _, x in spot]))


def centre(spot):
    return np.mean(sorted(spot), axis=0)[::-1]


def qualifying_masks(gray):
    masks = [spots(gray[80:228, 119:204], cutoff) for cutoff in CUTOFFS]
    if any(len(pair) != 2 for pair in masks):
        return None
    if any(not (high <= mid <= low) for low, mid, high in zip(*masks)):
        return None
    return masks


def continues(previous, pair):
    return (all(pair[i] & previous[i] for i in (0, 1))
            and not (pair[0] & previous[1] or pair[1] & previous[0]))


def track(path):
    runs = []
    previous = None
    for frame, gray in enumerate(image_frames(path)):
        masks = qualifying_masks(gray)
        if masks is None:
            previous = None
            continue
        pair = masks[-1]
        linked = previous is not None and continues(previous, pair)
        centres = np.array([centre(spot) for spot in pair])
        if linked:
            runs[-1][1] = frame
            runs[-1][3] = centres
        else:
            runs.append([frame,frame,centres,centres])
        previous = pair
    for start,end,first,last in runs:
        print(start,end,"centroid displacement (dx,dy), pixels:",(last-first).round(2).tolist())
    print("Qualifying frames", sum(end-start+1 for start,end,_,_ in runs))


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("movie",type=Path)
    track(cli.parse_args().movie)
