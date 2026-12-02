"""Crossed residue-by-site adhesion contrasts with bounded measurement error."""

INPUTS = {cell: ("adhesion_" + cell, "nN") for cell in ("aa", "ab", "ba", "bb")}
INPUTS["error"] = ("cell_force_error_upper", "nN")
OUTPUTS = {"residue": ("residue_force_contrast", "nN"), "site": ("site_force_contrast", "nN"),
           "interaction": ("force_difference_of_differences", "nN"),
           "site_upper": ("site_force_difference_upper", "nN")}


def simulate(aa, ab, ba, bb, error):
    if min(aa, ab, ba, bb, error) < 0:
        raise ValueError("adhesion magnitudes and error bounds must be nonnegative")
    site_a, site_b = aa - ab, ba - bb
    return {"residue": ((aa - ba) + (ab - bb)) / 2, "site": (site_a + site_b) / 2,
            "interaction": site_a - site_b, "site_upper": max(abs(site_a), abs(site_b)) + 2 * error}
