# Protocol: calibrating the passive-carryover null of the FR2 wells from the data

Written 3 December 2026, before any parameter was estimated from `fr2.csv` and before any null was recomputed on estimated values. It is the protocol of card [OC-0003](../cards/OC-0003.md). Everything the card may later say about its result is fixed here, including what each outcome would mean.

## The question

[The FR2 comparison](../simulations/well-carryover/README.md#observed-result) found that three of sixteen adjusted windows have a gain from knowing the earlier donor above the 95th percentile of a passive-carryover null: drift G5-G7, selection G2-G4 and selection G7-G9. The null's four parameters are all marked `assumed` in [example.json](../simulations/well-carryover/example.json): retention 0.5, founder SD 0.07, innovation SD 0.04 and measurement-error SD 0.02, in A400 units. The coverage register's own `next` field says to calibrate them, and nobody has.

So the verdict "above the 95th percentile" depends on four numbers nobody measured. The question here is narrow: **when the four numbers are estimated from the same wells, do the three windows stay above the null's 95th percentile?** If they do not, the observation is a property of the assumptions. If they do, the observation survives the one check this repository can run on it, and still says nothing about what carries the signal.

## What is already known, stated before the computation

- The adjusted gains and the assumed-null 95th percentiles of all sixteen windows are in [benchmark.tsv](../simulations/well-carryover/benchmark.tsv), computed with 100 replicates. The three windows above the percentile are D 5-7 (+0.001390), S 2-4 (+0.000594) and S 7-9 (+0.001780) A400. S 5-7, the window first examined, is below it (-0.001067).
- The sensitivity table [sensitivity.tsv](../simulations/well-carryover/sensitivity.tsv) varies retention and error SD, for S 5-7 only. It does not touch the founder or innovation SD and it does not examine the three windows above.
- The model README says that 100 replicates give limited tail precision. A 95th percentile from 100 draws sits between the fifth and sixth largest; its own sampling error may be as large as the margins above (0.0006 to 0.0018). **This is why the first step below repeats the assumed-parameter result with 2000 replicates.**
- With sixteen overlapping windows and a one-sided 95th percentile, three above it is somewhat more than the 0.8 expected by chance alone, and about 4 per cent if the windows were independent, which they are not. No correction is applied; the sixteen are descriptive, as the model README already says.

## Eligibility and the unit

The eligible rows are the sixteen of the benchmark: for each arm D and S, the windows that start at generation 0 through 7, with their final-recipient pre-feed readings present. The two windows that start at generation 8 are excluded as before, because generation 10 has no pre-feed reading. Missing readings are not imputed. The unit of observation is a well; the unit of dependence is a **lineage**, defined as all wells that descend from the same generation-0 well. Wells of one lineage are not independent, so every uncertainty below is a bootstrap over lineages, not over wells.

## Estimators

All of them use `fr2.csv` and nothing else, each arm separately, and are computed from the model's own structure, which is the structure the null assumes: at each transfer a recipient receives `retention` times its donor's latent deviation; its pre-feed reading is that plus measurement error; its endpoint is that plus a fresh innovation plus a second, independent measurement error. Let, for a generation `g` from 1 to 9 and each of the 96 wells at `g`, `x` be the endpoint of the well, `y` its pre-feed reading and `z` the endpoint of its donor at generation `g-1`, each with the generation's mean removed. Then, under the model:

| Quantity | Estimator, pooled over g = 1..9 and the 96 wells of each generation |
| --- | --- |
| error variance `e2` | the mean of `var(y) - cov(x, y)`, because `y` and `x` share the carried signal and nothing else |
| variance of the donor's latent state `vL` | `var(z) - e2` |
| retention `r` | `(cov(x, z) + cov(y, z)) / (2 vL)`, both covariances being `r vL` under the model |
| innovation variance `vi` | `var(x) - e2 - r^2 vL` |
| founder variance | at generation 0, `var(endpoint) - e2`, over its 96 wells |

The standard deviations are the square roots. A negative variance is **truncated at zero and counted**; a retention outside 0 to 1 is truncated and counted. Generation means are removed because the selection arm moves them and the null has none. Selection on the donor does not bias a covariance taken over the selected donors, since `vL` is taken over the same donors.

**The estimators assume the model.** The real pre-feed reading is an optical measurement of a well after a transfer; the model treats it as a noisy copy of the carried signal. Two things could violate that and are reported rather than assumed away: errors of the two readings that are correlated within a well, which would inflate `cov(x, y)` and lower the error estimate, and plate-position effects, which the held-out regression removes but these moments do not. As a check, the null is simulated once at the point estimate and its variances and covariances are compared with the observed ones; any of the four that falls outside the bootstrap interval of the observed value is reported as a model misfit.

## Uncertainty and the plausible region

A cluster bootstrap over lineages, 1000 resamples, seed 20261203, per arm: resample the generation-0 wells with replacement, take every descendant of each, recompute the five quantities. Report the point estimate and the 2.5th and 97.5th percentiles of each of the four parameters per arm.

The **plausible region** is a box. For each parameter its lower edge is the smaller and its upper edge the larger of the two arms' 2.5th and 97.5th percentiles, restricted to the parameter's feasible range. Using both arms' union is deliberately wide: the null has one parameter set for both arms, and the claim is meant to survive anywhere in the region.

## Recomputing the null

For every one of the sixteen windows, with the model [as it stands](../simulations/well-carryover/model.py), reached through its input ports and copied nowhere:

| Setting | Parameters | Replicates | Seed |
| --- | --- | --- | --- |
| assumed, repeated | those of `example.json` | 2000 | 20261203 |
| point | the point estimate of the window's own arm | 2000 | 20261203 |
| corners | each of the 16 corners of the plausible box | 2000 | 20261203 |

2000 replicates is twenty times the original; the seed scheme of the model, which includes the arm and the replicate index, is unchanged. For each of the 18 settings per window report the null's 5th, 50th and 95th percentile and `above_p95`. Report with it a distribution-free 95 per cent interval for the 95th percentile, from the order statistics of the 2000 gains, so that a verdict inside that interval is visible as such. The 100-replicate values of the benchmark are kept for comparison and are not recomputed.

As supplementary and not decisive: for a random 200 of the bootstrap parameter vectors per arm, 200 replicates each, the fraction of draws in which each of the three windows is above its 95th percentile.

## Decision rule, fixed in advance

The set `W` is the three windows named above. The outcome recorded on the card is:

1. **`no_record`** if any one of the four parameters cannot be estimated from `fr2.csv`: its point estimate needs a truncation in either arm, or more than 5 per cent of bootstrap resamples need one. The card then names the parameter and the measurement that would supply it.
2. **`distinguishes`** if, for every window in `W`, `above_p95` is positive at the point estimate of its arm **and** at all sixteen corners of the plausible box. The record then separates the histories in the one sense available here: the observation does not depend on the assumptions.
3. **`does_not_distinguish`** otherwise.

The first step is reported whatever it shows. If the assumed-parameter repetition at 2000 replicates does not reproduce the three windows above the percentile, the card says that its premise did not survive more replicates, and the rule above still applies to the three windows as named.

## What each outcome would and would not mean

`distinguishes` would mean that an earlier donor predicts a recipient's endpoint beyond what passive carryover with measured parameters produces, on this plate. It would not say what the earlier donor carries, that anything is inherited by a vesicle, or that the effect would appear in another series. The unit is a well of many vesicles, the pre-feed reading is an optical stand-in for transferred material, and the model that stands for the alternative history, `descendant-trait`, is in units of force, not absorbance: it gives the shape of that history and does not compute it on these data.

`does_not_distinguish` would mean that the verdict "above the 95th percentile" is a property of the parameters assumed, or of 100 replicates, and not of the wells. It would not mean that nothing is there; it would mean that this record cannot show it.

`no_record` would mean that the readings do not identify the parameter, and the card would say which reading would.

## Commands and what is recorded

The script and its output are `analyses/fr2_calibration.py` and `analyses/fr2_calibration.json`. The output records the checksum of `fr2.csv`, the model's file hashes, the command, every estimate with its interval, the count of truncations, the 18 settings of each of the sixteen windows, and the order-statistic intervals. The saved output is reproduced by one command, and its SHA-256 is bound to it in the card with a `<!-- sha256:path -->` comment, which `tools/consistency.py` verifies.

## Order of work

This protocol and the card are committed together before the script is written. Then the script is written, run, and checked: one number of the result is recomputed independently, in a separate few lines, for one window, before it is entered on the card as a fact. The prediction on the card is not edited after the calibration is computed.
