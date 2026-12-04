# Can ten depth channels identify a buried coating?

4 December 2026. A one-percentage-point error allowance per channel still separated frozen solution from buried coating in the closest of 100,000 additional comparisons. The margin fell from 0.08091 to **0.03140 percentage points**. The continuous guarantee remains open. A held-out synthetic depth standard detected a directional response error, and 37 of 40 synthetic buried grains had no compatible profile in the training batches. The [dated protocol and baseline checksums](plan-ice-depth-validation.md) and [evidence review](ice-depth-validation-sources.md) give the assumptions and empirical access limits.

## Between grid points

The search reconstructed the original discrete minimum, 0.02161822308 in recovered fraction. Of the 100,000 new comparisons, 20,000 probed its neighborhood, including displaced layer boundaries and their immediate neighbors. The remaining 80,000 sampled across the protocol ranges. Depth coordinates used units of 0.0001 R. This procedure emphasizes one neighborhood and samples only a small fraction of a nine-parameter domain.

The closest pair had a common width of 0.0189 R and zero blur. The liquid was uniform, with surface offset +0.009 R and relative outer recovery 0.9719609358. The buried coating was 90% redistributed, with depth 0.20 R, offset −0.01 R and recovery 0.9. Direct integration of each spherical shell intersecting each detector interval reproduced both profiles to absolute tolerance 1e-13. Each summed to one within rounding. The largest difference was in the second channel from the surface, **0.2414024711 − 0.2207744208 = 0.0206280502**. Half that difference gives the strict error ceiling of 1.03140251 percentage points for this pair. No tested pair admitted a shared readout at the proposed allowance. The saved record includes both ten-channel profiles and both parameter vectors. [Search and independent integral](../simulations/ice-grain/between_grid.py) · [Full numerical record](../simulations/ice-grain/between-grid.json)

## Calibration against a withheld thickness

These are synthetic standards. The symmetric response library fitted the uniform sphere, exposed point layer and a layer buried at 0.18 R. The withheld layer lay at 0.32 R. On exact symmetric readings the sole grid minimizer recovered blur 0.04 R, zero offset and relative outer recovery 0.95. All ten holdout residuals were zero. Identification applies to the prescribed finite library.

The inward-skewed generator put 12.5% and 87.5% in channels 3 and 4 of the withheld standard. Its best symmetric training loss was already 12.5 points. The 288 equally good fits collectively spanned the entire grid along each parameter axis. Every fit missed both holdout channels by 12.5 points, with opposite signs in the two channels. All other residuals were zero. Combining channel-wise error ranges would obscure that every individual prediction failed. [Exact fit parameter tuples and channel errors](../simulations/ice-grain/standard-calibration.json)

Each noisy trial refitted the three training standards and scored one independent holdout at the same fixed recovered count. An exceedance means a maximum absolute difference above one point from the observed withheld profile. The last two columns instead measure systematic error against its noiseless generator mean. They give the repeat-averaged lower and upper signed bias across tied fits, in percentage points. Other channels had zero bias.

| Generator | Recovered counts per standard | All tied fits exceeded / 200 | At least one exceeded / 200 | Channel 3 bias range | Channel 4 bias range |
|---|---:|---:|---:|---:|---:|
| Symmetric | 1,000 | 104 | 138 | −10.875 to −2.750 | +2.750 to +10.875 |
| Symmetric | 10,000 | 59 | 111 | −13.500 to −6.875 | +6.875 to +13.500 |
| Inward-skewed | 1,000 | 200 | 200 | −12.500 to +12.500 | −12.500 to +12.500 |
| Inward-skewed | 10,000 | 200 | 200 | −12.500 to +12.500 | −12.500 to +12.500 |

Even the correct response family often missed the noisy holdout. The training standards can give tied or nearly indistinguishable responses at parameter settings that move a point layer across a channel edge. The skewed family was detected at both count levels, but exceeding one point on a single noisy grain is also common with the symmetric family.

The [standard readings](../simulations/ice-grain/standard-readings.tsv) retain the raw ten-channel counts, total counts, relative total response and normalized shares for each repeat. Exact rows use expected counts per 10,000 input units. For example, the symmetric uniform standard gives 9,563.1 expected counts, versus 9,500 for the withheld layer. The noisy runs condition on collected counts. Their total response column is generator truth. Measuring absolute loss would require an independently known input dose and exposure.

## Mechanism and batch test

Let two preparation histories have the same initial concentration profile and retained mass. If a common overgrowth and thermal cycle applies the same evolution operator to each state, the two resulting states are equal. Applying the same depth response preserves that equality, including equality in distribution under count noise. Two more overlayer thicknesses alone therefore cannot recover the history. A distinguishing experiment could measure preparation-specific retention under the same temperature cycle while recording growth rate and transport. The review found no matched constraints for fitting that kinetic comparison.

The frozen classifier assigned 33/40 frozen, 30/40 exposed and 3/40 buried grains correctly. All other calls were indeterminate. All 37 unresolved buried grains fell outside their calibrated libraries, while three frozen grains matched multiple histories. The two identical controls, anonymous IDs 43 and 55, each matched frozen and exposed. Their shared endpoint was explicitly included in both libraries. Four holdout batches per preparation give limited precision. [Blind design, 3 × 4 matrix and batch ranges](ice-depth-blind-batches.md)

## Reproduction

From the root on main at fa3a4bc09f28f653e7fd938947da940469518f98, with the local files and hashes in the protocol, use the virtual environment (Python 3.14.7, NumPy 2.5.5).

~~~sh
python -B simulations/ice-grain/depth_response.py --check
python -B simulations/ice-grain/between_grid.py --check
python -B simulations/ice-grain/calibrate_depth.py --check
python -B simulations/ice-grain/blind_batches.py --check
~~~

**Decision — obtain an independently measured depth standard.** Use a known input amount and independently measured burial thickness, reserve a second thickness before fitting, and retain counts by depth channel. This would test whether the small modeled margin survives real recovery error. The empirical status of ice uptake remains open at formation.
