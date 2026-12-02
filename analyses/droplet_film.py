"""Temporal subsampling of Ianeselli et al., Supplementary Video 2.

Usage: python analyses/droplet_film.py 41557_2021_830_MOESM3_ESM.avi
Requires Pillow and NumPy. Coordinates use the published movie without resizing.
"""

import argparse
import hashlib
import re
from io import BytesIO
from pathlib import Path

import numpy as np
from PIL import Image


SHA256 = 'a63bead5319dcb3148aab72a5ce080fa7b16bfb314c73e64d0cf0793e9065dac'


def image_frames(path):
    movie = path.read_bytes()
    if hashlib.sha256(movie).hexdigest() != SHA256:
        raise ValueError('This analysis requires the original published video.')
    count = 0
    # Each Motion JPEG frame in this particular AVI contains one complete JPEG.
    for frame in re.finditer(rb'\xff\xd8\xff.*?\xff\xd9', movie, re.DOTALL):
        with Image.open(BytesIO(frame.group())) as image:
            gray = np.asarray(image.convert('L'))
        count += 1
        yield gray
    if count != 192:
        raise ValueError('Unexpected frame count')


def intensity_profiles(path):
    return [gray[80:228, 119:204].max(axis=0) for gray in image_frames(path)]


def segments(profile, threshold):
    active = np.flatnonzero(profile >= threshold)
    runs = np.split(active, np.flatnonzero(np.diff(active) > 1) + 1)
    return sum(len(run) >= 6 and run[0] > 0 and run[-1] < len(profile) - 1
               for run in runs)


def contains_sequence(values, pattern):
    position = 0
    for value in values:
        if value == pattern[position]:
            position += 1
            if position == len(pattern):
                return True
    return False


def summarize(path):
    profiles = intensity_profiles(path)
    print('threshold,step_frames,phases,one_then_two,two_then_one_then_two')
    for threshold in (160, 190, 220):
        counts = [segments(profile, threshold) for profile in profiles]
        for step in (1, 16, 32, 64, 96):
            samples = [counts[phase::step] for phase in range(step)]
            division = sum(contains_sequence(sample, [1, 2]) for sample in samples)
            both = sum(contains_sequence(sample, [2, 1, 2]) for sample in samples)
            print(f'{threshold},{step},{step},{division},{both}')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('movie', type=Path)
    summarize(parser.parse_args().movie)
