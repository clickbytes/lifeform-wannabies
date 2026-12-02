# Nine models and the FR2 carryover comparison

Design recorded at LIFE `e0cc7d3` before fitting the PM-adjusted FR2 windows or running the nine new scenarios. The earlier unadjusted FR2 selection G5–G7 improvement (0.12044 to 0.11052 A₄₀₀) and the companion's one-transfer drift correlation are known. Thresholds for example scenarios are illustrative design choices. No model threshold changes the field assessment automatically.

## FR2 eligibility and comparison

Use the SHA-256-pinned FR2 workbook from [Dryad version 422652](https://datadryad.org/api/v2/versions/422652/download). Retain the drift and selection arms and the first plate (96 named wells per generation). Cross-check each transfer map in both directions. Use the existing endpoint-column rules. For PM, require the exact arm and generation on its native data sheet, with the documented exception `drdata` G7 labelled `24G7SPM`. Average the final two recipients' PM readings on the same pair as their mean endpoint. Preserve both G8–G10 rows as exclusions if G10 PM is absent.

For each G0–G2 through G8–G10 window and arm, fit the original base (intermediate endpoint and row/column) and extended (plus earlier donor) models on the same eligible branches as the PM-adjusted pair. Include mean final-recipient PM in both adjusted models. Use the intercept, whole-earlier-family holdout and signed RMSE reduction of v0.6.7. Require complete inputs and full training rank. Record family count, both errors in each pair and explicit exclusions. Check against published unadjusted errors. Report G5–G7 selection alongside every other window.

For the passive-carryover null, hold the recorded recipient maps fixed, including in the selection arm. Model centered optical deviations. Founders have Gaussian SD 0.07 A₄₀₀. Each recipient receives half its donor's latent deviation. Add independent post-transfer innovations of SD 0.04 and independent pre-feed and endpoint measurement error of SD 0.02. Generate 100 complete histories per arm with an explicit reproducible seed (20261202). Compare observed PM-adjusted reductions to the simulated median and 5th/95th percentiles. Treat shared genealogies and overlapping windows as dependent. Map conditioning does not recreate selection, and the null is uncalibrated. A remaining G5–G7 improvement warrants independent replication.

## Scenario checks

| Model and unit | Alternative and planned decision |
| --- | --- |
| Tracking recovery, one known event | Apply two-frame opportunity, visibility and correct identity in sequence. Partition correct, mistaken and unscorable calls. Test whether recovery reaches 0.5. |
| Residual core, one particle | Compare a lower force with the maximum force compatible with a saturating old-core envelope and background. Test for at least 1 nN excess. |
| Site memory, a crossed material/site pair | Compare all four cells and propagate a per-cell error bound. Test a 2 nN absolute site-effect ceiling. |
| Descendant trait, two descendant steps | Test whether the same signed family contrast exceeds residual-core and site bounds in both steps by at least 1 nN. |
| Source attribution, one observed first appearance | Update competing local assembly, influx and secretion weights with one observation. Test for at least 0.8 conditional local support. |
| Onset history, a negative-to-positive interval | Combine source attribution with imperfect pre-event detection. Test for at least 0.8 support for a local transition under the stated alternatives. |
| Effective exposure, one defined event class | Thin volume-time by conditional recovery and calculate Poisson detection power at a proposed rate. Test for at least 0.95 power. Zero sensitivity gives zero power. |
| Preservation, one intersected reference inclusion | Model a second section intercept, registration and joint classification for biological and mineral controls. Test for at most 0.05 false calls per eligible mineral inclusion. |

Run each model with explicit assumed inputs and report the resulting criterion and missing observation. Check analytic limits, invalid probabilities, zero signal or attribution support, parameter sensitivity and connected versus literal inputs. Report the FR2 data comparison separately from hypothetical demonstrations. Simulations do not constitute independent empirical replications.
