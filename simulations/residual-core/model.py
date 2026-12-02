"""Saturating upper envelope for adhesion supplied by remaining old material."""

INPUTS = {"remaining": ("upper_old_active_fraction", "1"),
          "shape": ("saturation_constant", "1"),
          "initial": ("initial_core_force_upper", "nN"),
          "background": ("ambient_force_upper", "nN"),
          "post_lower": ("post_exchange_force_lower", "nN")}
OUTPUTS = {"core_upper": ("residual_core_force_upper", "nN"),
           "total_upper": ("old_plus_background_upper", "nN"),
           "excess": ("post_exchange_force_margin", "nN")}


def simulate(remaining, shape, initial, background, post_lower):
    if not 0 <= remaining <= 1 or shape <= 0 or min(initial, background, post_lower) < 0:
        raise ValueError("require fraction in [0, 1], positive shape and nonnegative force bounds")
    core = initial * (remaining / (shape + remaining)) * (1 + shape)
    total = core + background
    return {"core_upper": core, "total_upper": total, "excess": post_lower - total}
