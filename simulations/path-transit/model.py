"""Residence time of a point particle crossing a visible path at constant speed."""

INPUTS = {"path_length": ("visible_path_length", "um"), "speed": ("projected_speed", "um/s")}
OUTPUTS = {"duration": ("visible_transit_time", "s")}


def simulate(path_length, speed):
    if path_length < 0 or speed <= 0:
        raise ValueError("path_length must be nonnegative and speed must be positive")
    return {"duration": path_length / speed}
