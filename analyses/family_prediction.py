"""Out-of-family prediction error used by the LIFE transfer analyses."""

import numpy as np


def family_rmse(design, outcome, families):
    residuals = np.empty(len(outcome))
    for family in np.unique(families):
        held = families == family
        fit, _, rank, _ = np.linalg.lstsq(design[~held], outcome[~held], rcond=None)
        if rank != design.shape[1]:
            raise ValueError(f"rank-deficient fit holding out family {family}")
        residuals[held] = outcome[held] - design[held] @ fit
    return np.sqrt(np.mean(residuals**2))
