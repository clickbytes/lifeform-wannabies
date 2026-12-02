"""Virtual observer: what fraction of possible histories could a schedule see?

Model
-----
A trace lasts ``trace_duration`` minutes inside a repeating cycle of
``cycle`` minutes. Its start is uniform over one cycle, and the trace wraps
around the end of the cycle. An observation is a reading at ``time`` (minutes
into the cycle, 0 <= time < cycle) with an exposure ``duration`` (0 for an
instantaneous reading) and a ``place`` label. A reading sees the trace when
their time intervals overlap and the reading's place equals the trace's place.

The answer is the measure of the set of trace start times caught by at least
one reading, divided by the cycle length. It is computed exactly as a union
of intervals on the circle using ``fractions.Fraction``; nothing is sampled.

Interval ends
-------------
The trace occupies [s, s + d) and a reading occupies [t, t + e), both
half-open. They overlap when s < t + e and t < s + d, so the start times
caught by one reading are (t - d, t + e), plus the end point t when e == 0
(an instantaneous reading at t sees a trace that began exactly at t, and
does not see one that ended exactly at t). The set has length d + e. The
end points have measure zero, so the fraction is the same for open, closed
or half-open ends. A trace of duration zero has no extent and is seen only
through an exposure of positive length. A trace of at least one full cycle
is seen by any reading in its place.

Places
------
A place is a plain label (any hashable value, such as "surface" or "rock").
A reading counts only for a trace with the same label. A caller who says the
trace is "rock" while every reading is "surface" gets 0.

What the fraction is not
------------------------
It is a property of the schedule: how much of the space of possible start
times the schedule covers. It is not an estimate of how often anything
happens in nature, and it says nothing about the probability that the trace
exists.
"""

from fractions import Fraction
from typing import Hashable, Iterable, List, NamedTuple, Tuple, Union

Number = Union[int, Fraction, str, float]


class Observation(NamedTuple):
    """One reading: ``time`` in [0, cycle), exposure ``duration`` >= 0, ``place`` label."""

    time: Number
    place: Hashable = "here"
    duration: Number = 0


def _exact(value: Number, name: str) -> Fraction:
    """Convert to Fraction. Floats go through their shortest decimal text."""
    if isinstance(value, bool):
        raise ValueError(f"{name} must be a number, got {value!r}")
    if isinstance(value, float):
        value = repr(value)
    try:
        return Fraction(value)
    except (TypeError, ValueError, ZeroDivisionError):
        raise ValueError(f"{name} must be a number, got {value!r}") from None


def _union_length(intervals: List[Tuple[Fraction, Fraction]]) -> Fraction:
    total = Fraction(0)
    end = None
    for lo, hi in sorted(intervals):
        if end is None or lo > end:
            total += hi - lo
            end = hi
        elif hi > end:
            total += hi - end
            end = hi
    return total


def caught_fraction(
    cycle: Number,
    trace_duration: Number,
    observations: Iterable[Observation],
    trace_place: Hashable = "here",
) -> Fraction:
    """Exact fraction of trace start times in one cycle seen by any reading.

    cycle: cycle length in minutes, > 0.
    trace_duration: length of the trace in minutes, >= 0.
    observations: readings; each is an Observation or a (time, place, duration)
        tuple. Each time must lie in [0, cycle).
    trace_place: label of the place where the trace occurs.
    """
    c = _exact(cycle, "cycle")
    if c <= 0:
        raise ValueError(f"cycle length must be positive, got {cycle!r}")
    d = _exact(trace_duration, "trace duration")
    if d < 0:
        raise ValueError(f"trace duration must not be negative, got {trace_duration!r}")

    intervals: List[Tuple[Fraction, Fraction]] = []
    for obs in observations:
        obs = Observation(*obs)
        t = _exact(obs.time, "observation time")
        e = _exact(obs.duration, "observation duration")
        if not 0 <= t < c:
            raise ValueError(
                f"observation time {obs.time!r} is outside the cycle [0, {cycle!r})"
            )
        if e < 0:
            raise ValueError(f"observation duration must not be negative, got {obs.duration!r}")
        if obs.place != trace_place:
            continue
        if d >= c:
            return Fraction(1)
        lo, hi = t - d, t + e  # start times caught, length d + e
        if hi - lo >= c:
            return Fraction(1)
        lo %= c
        hi = lo + (hi - (t - d))
        if hi <= c:
            intervals.append((lo, hi))
        else:  # wraps past the end of the cycle
            intervals.append((lo, c))
            intervals.append((Fraction(0), hi - c))
    return _union_length(intervals) / c


def percent(fraction: Fraction, places: int = 1) -> str:
    """Format a fraction as a percentage string, e.g. 1/6 -> '16.7'."""
    return f"{float(fraction) * 100:.{places}f}"


def reference_cases() -> List[Tuple[str, Fraction]]:
    """The three reference cases: 10-minute trace in a 180-minute cycle."""
    surface = [Observation(t, "surface") for t in (0, 60, 120)]
    close = [Observation(t, "surface") for t in (0, 1, 2)]
    return [
        ("three readings an hour apart", caught_fraction(180, 10, surface, "surface")),
        ("three readings at minutes 0, 1, 2", caught_fraction(180, 10, close, "surface")),
        ("trace in the rock, readings above the surface", caught_fraction(180, 10, surface, "rock")),
    ]


if __name__ == "__main__":
    for label, value in reference_cases():
        print(f"{label}: {value} = {percent(value)}%")
