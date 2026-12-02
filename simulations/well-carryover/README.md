# Passive transfer on the FR2 well genealogy

Does an earlier donor predict recipient absorbance after accounting for the material just transferred? The model follows deviations in optical signal on the archived FR2 donor-to-recipient map. At each transfer, each recipient receives a fraction of its donor's latent deviation. Its pre-feed reading adds measurement error. Its final state also has a fresh independent innovation, and its final reading has independent measurement error. Independent zero-mean Gaussian deviations apply to the stated optical baseline. The arm and selection maps are fixed. The model tests passive carryover conditional on those maps. It does not simulate how donors were selected.

The [source workbook](https://datadryad.org/dataset/doi%3A10.5061/dryad.fbg79cp99) provides both arms, generation and well IDs, parent IDs, final A₄₀₀ and pre-feed A₄₀₀ where present. [prepare.py](prepare.py) validates the pinned input and both readings of each map before writing the [small extract](fr2.csv). G7 drift uses its native sheet's exact `24G7SPM` header. The two G8–G10 windows are retained as exclusions for absent final G10 pre-feed readings.

## Reproduce the comparison

From the repository root with Python 3.10+ and NumPy 1.22+:

```sh
python simulations/run.py --scenario simulations/well-carryover/example.json
python simulations/well-carryover/benchmark.py --check
```

With openpyxl installed and `FR2_log.xlsx` downloaded, run `python simulations/well-carryover/prepare.py PATH/FR2_log.xlsx --check` to verify every extracted row against the workbook. The [pre-fit protocol](../../iterations/plan-simulation-suite.md) fixes the comparison. The [window table](benchmark.tsv) reports original and adjusted held-out RMSE pairs and 100-history null quantiles, using NumPy PCG64 and linear empirical quantiles. The seed includes the arm and replicate index so overlapping windows reuse the same simulated history. Distinct null histories and wells are different denominators. Singular training folds make the specified comparison undefined.

## Observed result

All 18 original model pairs reproduce v0.6.7. Sixteen windows permit an adjusted comparison. Positive signed RMSE reduction occurred in 2/8 drift and 4/8 selection windows. Three windows exceeded the illustrative null's 95th percentile (drift G5–G7, selection G2–G4 and G7–G9). These overlapping comparisons are descriptive. The null parameters are assumed and 100 replicates provide limited tail precision.

In the previously identified selection G5–G7 window, the earlier-donor gain fell from 0.009918338 to 0.000272638 A₄₀₀ with the mean final-recipient pre-feed reading added to both models. The adjusted RMSEs were 0.085002553 and 0.084729915. The null's 95th percentile was 0.001339221. A small positive gain remained. Mechanistic interpretation needs calibration of measurement error and transfer variability, and replication on another eligible series. A well contains a population of vesicles.

An exploratory sensitivity check after the main run varied retention (0.25, 0.5, 0.75) and measurement-error SD (0.01, 0.02, 0.04 A₄₀₀) with the same seeds. The observed selection G5–G7 gain stayed below the 95th percentile for each of the nine combinations. Reproduce the [sensitivity table](sensitivity.tsv) with `python simulations/well-carryover/benchmark.py --sensitivity --check`.

An independent numerical check read the original selection map cells, grouped both final recipients per intermediate well, and computed family-deletion residuals from the full-model QR projection. It reproduced adjusted G5–G7 RMSEs of 0.0850025529063 and 0.0847299146888. Regenerating the original v0.6.7 two-transfer and spatial-shuffle tables after sharing the holdout function also reproduced both saved tables.
