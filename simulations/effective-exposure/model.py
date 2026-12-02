"""Poisson power after conditional thinning of disjoint volume-time exposure."""

from math import expm1

INPUTS = {"volume": ("observed_volume", "L"), "duration": ("observation_duration", "h"),
          "eligible": ("conditional_eligibility_probability", "1"),
          "recovery": ("track_recovery_probability", "1"),
          "rate": ("candidate_class_arrival_rate", "1/(L*h)")}
OUTPUTS = {"exposure": ("effective_volume_time", "L*h"),
           "expected": ("expected_confirmed_events", "events"),
           "power": ("at_least_one_detection_probability", "1")}


def simulate(volume, duration, eligible, recovery, rate):
    if min(volume, duration, rate) < 0 or not all(0 <= p <= 1 for p in (eligible, recovery)):
        raise ValueError("exposure and rate must be nonnegative and efficiencies in [0, 1]")
    exposure = volume * duration * eligible * recovery
    expected = rate * exposure
    return {"exposure": exposure, "expected": expected, "power": -expm1(-expected)}
