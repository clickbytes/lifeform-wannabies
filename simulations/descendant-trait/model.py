"""Two-step signed family contrasts against inherited material and site effects."""

INPUTS = {"core": ("residual_core_force_upper", "nN"),
          "site": ("site_force_difference_upper", "nN"),
          "contraction": ("upper_force_retention_per_step", "1"),
          "daughter": ("daughter_contrast_lower", "nN"),
          "granddaughter": ("granddaughter_contrast_lower", "nN")}
OUTPUTS = {"first_margin": ("daughter_force_margin", "nN"),
           "second_margin": ("granddaughter_force_margin", "nN"),
           "joint_margin": ("two_step_minimum_margin", "nN")}


def simulate(core, site, contraction, daughter, granddaughter):
    if min(core, site) < 0 or not 0 <= contraction <= 1:
        raise ValueError("require nonnegative force bounds and contraction in [0, 1]")
    first = daughter - core - site
    second = granddaughter - core * contraction - site
    return {"first_margin": first, "second_margin": second, "joint_margin": min(first, second)}
