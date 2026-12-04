"""Find and independently integrate a frozen/buried witness between grid nodes."""
import argparse
import json
import math
import random
from itertools import product
from pathlib import Path

import numpy as np

from depth_response import R, grains, observe


def original_minimum():
    best = None
    for width, blur in product((0, 200), (0, 200, 500)):
        rows = list(grains(10, 2500, width, blur))
        liquids = [row for row in rows if row[0] == "liquid"]
        buried = [row for row in rows if row[0] == "buried"]
        for left, right in product(liquids, buried):
            distance = max(abs(left[-1] - right[-1]))
            params = (width, blur, round(right[1]*R), left[2], right[2],
                      round(left[3]*R), round(right[3]*R), left[4], right[4])
            if best is None or distance < best[0]:
                best = (distance, params)
    return best


def profiles(params, integrate):
    width, blur, h, liquid, buried, a, b, ra, rb = params
    return [integrate(10, depth, width, bulk, blur, shift, recovery)[0]
            for depth, bulk, shift, recovery in ((0, liquid, a, ra), (h, buried, b, rb))]


def shell_integral(n, depth, width, bulk, blur, shift, recovery):
    """Intersect each detector interval with each physical shell, including overflow."""
    counts = np.zeros(n)
    for i in range(n):
        for delta, weight in ((-blur, .25), (0, .5), (blur, .25)):
            lo = -math.inf if i == 0 else i*R/n - shift - delta
            hi = math.inf if i == n-1 else (i+1)*R/n - shift - delta
            for start, end, mass in ((0, R, bulk), (depth, depth+width, 1-bulk)):
                if start == end:
                    share = float(lo <= start < hi)
                else:
                    a, b = max(start, lo), min(end, hi)
                    # Integral of 3r² dr in factored form avoids CDF subtraction.
                    def volume(x, y):
                        u, v = R-x, R-y
                        return (y-x)*(u*u + u*v + v*v)
                    share = volume(a,b)/volume(start,end) if a < b else 0
                counts[i] += weight*mass*share
        if i < n//2:
            counts[i] *= recovery
    return counts/counts.sum(), counts.sum()


def candidates(base):
    rng = random.Random(20261204)
    limits = [(0,200), (0,500), (2000,3000), (0,1), (0,.9),
              (-100,100), (-100,100), (.9,1.1), (.9,1.1)]
    for index in range(100000):
        scale = .25 if index < 20000 else 1
        p = []
        for j, ((lo, hi), center) in enumerate(zip(limits, base)):
            x = (rng.uniform(lo, hi) if scale == 1 else
                 min(hi, max(lo, center+rng.uniform(-scale,scale)*(hi-lo))))
            p.append(round(x) if j in (0,1,2,5,6) else x)
        if index < 20000 and index % 4 < 3:
            # Probe the shallower side, exact edge and deeper side after displacement.
            shift = p[6] + rng.choice((-p[1], 0, p[1]))
            edge = rng.choice((2000,3000)) - shift - rng.choice((0,p[0]))
            p[2] = min(3000, max(2000, edge + index%4 - 1))
        yield p


def result():
    for calc in (observe, shell_integral):
        for depth, shift, channel in ((1000,0,1), (999,0,0), (0,-100,0)):
            expected = np.eye(10)[channel]
            np.testing.assert_array_equal(calc(10,depth,0,0,0,shift,1)[0], expected)
        assert np.isclose(calc(10,0,0,1,0,0,1)[0][0], 1-.9**3)
    original, base = original_minimum()
    best, params = original, base
    for count, candidate in enumerate(candidates(base), 1):
        left, right = profiles(candidate, observe)
        distance = max(abs(left-right))
        if distance < best:
            best, params = distance, candidate
        if best <= .02:
            break
    primary = profiles(params, observe)
    left, right = profiles(params, shell_integral)
    np.testing.assert_allclose(primary, [left,right], rtol=0, atol=1e-13)
    differences = abs(left-right)
    return dict(parameter_order="width blur burial liquid_uniform buried_uniform liquid_offset buried_offset liquid_recovery buried_recovery".split(),
                depth_units="1/10000 R", old_distance=original, old_parameters=base,
                candidates=count, parameters=params, liquid=left.tolist(), buried=right.tolist(),
                sums=[sum(left),sum(right)], max_channel=int(np.argmax(differences))+1,
                max_difference=max(differences), compatible_midpoint=((left+right)/2).tolist()
                if max(differences) <= .02 else None)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    output = (json.dumps(result(), indent=2)+"\n").encode()
    path = Path(__file__).with_name("between-grid.json")
    if args.check:
        if not path.exists() or path.read_bytes() != output:
            raise SystemExit(f"{path}:1: STALE: regenerate with between_grid.py")
    else:
        path.write_bytes(output)
