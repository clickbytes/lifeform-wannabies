"""Paired parallel sections through reference inclusions of two material classes."""

INPUTS = {"spacing": ("section_spacing", "um"), "mineral_radius": ("mineral_radius", "um"),
          "bio_radius": ("biological_radius", "um"), "registered": ("registration_probability", "1"),
          "mineral_call": ("paired_positive_given_mineral_probability", "1"),
          "bio_call": ("paired_positive_given_biological_probability", "1")}
OUTPUTS = {"false_positive": ("mineral_false_positive_probability", "1"),
           "true_positive": ("biological_true_positive_probability", "1"),
           "mineral_pair": ("mineral_second_intercept_probability", "1"),
           "bio_pair": ("biological_second_intercept_probability", "1")}


def simulate(spacing, mineral_radius, bio_radius, registered, mineral_call, bio_call):
    if spacing < 0 or min(mineral_radius, bio_radius) <= 0:
        raise ValueError("require nonnegative spacing and positive radii")
    if not all(0 <= p <= 1 for p in (registered, mineral_call, bio_call)):
        raise ValueError("registration and call probabilities must lie in [0, 1]")
    mineral_pair = max(0, 1 - spacing / (2 * mineral_radius))
    bio_pair = max(0, 1 - spacing / (2 * bio_radius))
    return {"false_positive": mineral_pair * registered * mineral_call,
            "true_positive": bio_pair * registered * bio_call,
            "mineral_pair": mineral_pair, "bio_pair": bio_pair}
