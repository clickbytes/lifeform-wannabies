# Blind classification of synthetic preparation batches

## Frozen design, 4 December 2026

Before generation or scoring, the question is whether a classifier trained on whole batches of known preparation can assign anonymous single-grain observations to frozen solution, surface coating or buried coating. Prior work specified a blind trial and established exact overlap between a fully segregated droplet and surface coating. No measured batch outcomes are used here. The primary comparison is frozen versus buried. Surface coating is a control. Each grain has the same final radius and retained acetaldehyde amount.

Generate eight independent preparations per route and ten grains per preparation. Batches 1–4 train the reference library and batches 5–8 supply the single holdout evaluation. Generate in the order frozen, exposed, buried, then by batch and grain number. Use NumPy PCG64 seed 2026120409 for preparation variation and counts and a separate PCG64 seed 2026120410 for anonymous order. One grain yields ten radial channels. Layer width is 0.02 R, blur is symmetric at 0.05 R, registration is zero and relative outer recovery is one. Condition on 10,000 recovered counts per grain. All simulated observations are eligible.

Draw one uniform-by-volume mass fraction per batch, uniformly over [0.35, 1] for frozen solution, [0, 0.60] for exposed coating and [0, 0.90] for buried coating. Each grain adds uniform variation over ±0.04, clipped to those route limits. For buried coatings draw a depth uniformly from 0.21–0.29 R per batch, add uniform grain jitter of ±0.01 R and round to the nearest 0.0001 R. The localized mass sits at the surface for the other preparations. Draw a multinomial count vector from the existing depth observer for each grain. These assumed distributions exercise batch variation and overlapping histories. Their frequencies have no empirical calibration.

Build a separate library of whole normalized count vectors for each route from its four labeled calibration batches. Append the known noiseless pure-surface endpoint to both the exposed and frozen libraries, since complete segregation is physically admitted by the original model. This endpoint is a boundary control outside the ordinary frozen generator range. Freeze the resulting libraries before scoring. A route is compatible if a single library vector differs by at most 0.02 in **every** channel (one percentage point allowance on each of two compared readouts). This tests empirical library coverage as well as readout variation. Conditional multinomial fluctuations can exceed that allowance. One compatible route gives an assignment, zero or multiple give indeterminate with the specific reason.

Shuffle the 120 holdout profiles together with two additional physically identical noiseless profiles, one from each endpoint history. Keep IDs, route and batch outside the scorer. Join labels after all anonymous calls are complete. Exclude the two challenge controls from the 3 × 4 matrix. Report by batch and true route. For uncertainty enumerate all 256 ordered four-batch bootstrap samples with replacement for each route. Report the 2.5th and 97.5th percentiles of wrong and indeterminate rates and their observed batch ranges. Four independent validation replicates per route give coarse uncertainty estimates.

## Holdout results

Rows count eligible grains. Each route contributed 40 training and 40 holdout grains across separate sets of four batches. All 24 batches and 240 ordinary grains qualified. Two extra controls were scored anonymously.

| True preparation | Frozen | Exposed | Buried | Indeterminate |
|---|---:|---:|---:|---:|
| frozen | 33 | 0 | 0 | 7 |
| exposed | 0 | 30 | 0 | 10 |
| buried | 0 | 0 | 3 | 37 |

| True preparation | Held-out batch | Frozen | Exposed | Buried | Indeterminate | Zero compatible | Multiple compatible |
|---|---:|---:|---:|---:|---:|---:|---:|
| frozen | 5 | 6 | 0 | 0 | 4 | 4 | 0 |
| frozen | 6 | 10 | 0 | 0 | 0 | 0 | 0 |
| frozen | 7 | 10 | 0 | 0 | 0 | 0 | 0 |
| frozen | 8 | 7 | 0 | 0 | 3 | 0 | 3 |
| exposed | 5 | 0 | 4 | 0 | 6 | 6 | 0 |
| exposed | 6 | 0 | 10 | 0 | 0 | 0 | 0 |
| exposed | 7 | 0 | 6 | 0 | 4 | 4 | 0 |
| exposed | 8 | 0 | 10 | 0 | 0 | 0 | 0 |
| buried | 5 | 0 | 0 | 0 | 10 | 10 | 0 |
| buried | 6 | 0 | 0 | 3 | 7 | 7 | 0 |
| buried | 7 | 0 | 0 | 0 | 10 | 10 | 0 |
| buried | 8 | 0 | 0 | 0 | 10 | 10 | 0 |

| True preparation | Wrong | Batch range | Bootstrap 95% interval | Indeterminate | Batch range | Bootstrap 95% interval |
|---|---:|---:|---:|---:|---:|---:|
| frozen | 0% | 0–0% | 0–0% | 17.5% | 0–40% | 0–35% |
| exposed | 0% | 0–0% | 0–0% | 25% | 0–60% | 0–50% |
| buried | 0% | 0–0% | 0–0% | 92.5% | 70–100% | 77.5–100% |

The two extra controls had identical channel fractions.
Anonymous profile 43 (frozen) received indeterminate, with compatible routes frozen, exposed.
Anonymous profile 55 (exposed) received indeterminate, with compatible routes frozen, exposed.

These rates describe this synthetic generator and its finite calibration libraries. A zero-compatible call can arise when four calibration batches leave a gap within a physically admissible preparation family.

Reproduce the tables with `python -B simulations/ice-grain/blind_batches.py`. Use `--check` to verify them or `--ledger` to inspect every unblinded call and its compatible routes.
