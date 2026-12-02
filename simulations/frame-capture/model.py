"""Phase-averaged sampling of a transit by an instantaneous periodic camera."""

INPUTS = {"duration": ("visible_transit_time", "s"), "interval": ("frame_interval", "s")}
OUTPUTS = {"one_frame": ("one_frame_probability", "1"), "two_frames": ("two_frame_probability", "1")}


def simulate(duration, interval):
    if duration < 0 or interval <= 0:
        raise ValueError("duration must be nonnegative and interval must be positive")
    periods = duration / interval
    return {"one_frame": min(1.0, periods),
            "two_frames": min(1.0, max(0.0, periods - 1.0))}
