"""Exact ideal depth-bin contrasts for matched amounts of retained solute."""
from math import floor

INPUTS = {"bins": ("radial_bin_count", "1"),
          "burial": ("overgrowth_to_radius_ratio", "1"),
          "mixed": ("uniformly_redistributed_fraction", "1")}
OUTPUTS = {"liquid_buried": ("maximum_bin_fraction_difference", "1"),
           "surface_buried": ("maximum_bin_fraction_difference", "1"),
           "liquid_surface": ("maximum_bin_fraction_difference", "1")}


def simulate(bins, burial, mixed):
    if not 1 <= bins <= 10000 or int(bins) != bins:
        raise ValueError("bins must be an integer from 1 to 10000")
    if not 0 <= burial <= 1 or not 0 <= mixed <= 1:
        raise ValueError("burial and mixed must be fractions")
    n = int(bins)
    buried_bin = min(n - 1, floor(n * burial))
    bulk = [((n-i)**3 - (n-i-1)**3) / n**3 for i in range(n)]

    def deposit(layer):
        return [mixed * fraction + (1 - mixed) * (i == layer)
                for i, fraction in enumerate(bulk)]

    def contrast(first, second):
        return max(abs(a - b) for a, b in zip(first, second))

    surface, buried = deposit(0), deposit(buried_bin)
    return {"liquid_buried": contrast(bulk, buried),
            "surface_buried": contrast(surface, buried),
            "liquid_surface": contrast(bulk, surface)}
