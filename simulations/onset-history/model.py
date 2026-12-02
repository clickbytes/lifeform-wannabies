"""Local onset versus earlier competence after an imperfect negative read."""

INPUTS = {"local": ("local_assembly_support_probability", "1"),
          "prior_existing": ("prior_competence_given_local_probability", "1"),
          "sensitivity": ("pre_event_detection_probability", "1"),
          "interval": ("negative_to_positive_interval", "s")}
OUTPUTS = {"recent_local": ("recent_local_transition_probability", "1"),
           "earlier_local": ("earlier_local_competence_probability", "1"),
           "other_source": ("nonlocal_source_support_probability", "1"),
           "window": ("candidate_onset_interval_width", "s")}


def simulate(local, prior_existing, sensitivity, interval):
    if interval <= 0 or not all(0 <= p <= 1 for p in (local, prior_existing, sensitivity)):
        raise ValueError("onset requires a positive interval and probabilities in [0, 1]")
    # A true recent transition and either nonlocal route have a negative pre-read
    # with probability one in this model. Update all three weights together.
    recent = local * (1 - prior_existing)
    earlier = local * prior_existing * (1 - sensitivity)
    other = 1 - local
    total = recent + earlier + other
    if total == 0:
        raise ValueError("the assumed model cannot produce a negative pre-read")
    return {"recent_local": recent / total, "earlier_local": earlier / total,
            "other_source": other / total, "window": interval}
