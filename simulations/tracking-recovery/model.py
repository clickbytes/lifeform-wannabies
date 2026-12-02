"""Classify known events under conditional censoring and identity errors."""

INPUTS = {"opportunity": ("two_frame_probability", "1"),
          "visible": ("conditional_visibility_probability", "1"),
          "correct": ("conditional_identity_probability", "1")}
OUTPUTS = {"recovered": ("track_recovery_probability", "1"),
           "mistaken": ("mistaken_identity_probability", "1"),
           "unscorable": ("unscorable_track_probability", "1")}


def simulate(opportunity, visible, correct):
    if not all(0 <= p <= 1 for p in (opportunity, visible, correct)):
        raise ValueError("tracking probabilities must lie in [0, 1]")
    scorable = opportunity * visible
    return {"recovered": scorable * correct, "mistaken": scorable * (1 - correct),
            "unscorable": 1 - scorable}
