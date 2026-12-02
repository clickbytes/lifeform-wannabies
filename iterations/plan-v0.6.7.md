# Transfer history and relative droplet motion

Protocol for v0.6.7, 2 December 2026. Recorded before calculating the results of this iteration. The one-transfer result and the two film sequences were known when the questions were chosen.

## Does an earlier donor improve prediction?

Use FR1, FR2 and FR3 from [Dryad version 422652](https://doi.org/10.5061/dryad.fbg79cp99). Analyse drift (D) and selection (S) separately. For each of nine windows, G0–G2 through G8–G10, join consecutive transfer maps on the intermediate donor well. A row is one intermediate donor that supplied two final wells. Its family is its donor in the first generation of this window. Two intermediate donors may therefore belong to the same family. Include every mapped intermediate donor, even if its sibling did not supply a later pair.

The outcome is the arithmetic mean of the final pair's absorbance at 400 nm (A₄₀₀). Fit ordinary least squares with an intercept, intermediate absorbance, and numeric intermediate row (A=1 to H=8) and column (1 to 12) as additive linear terms. Add just the earlier donor's absorbance in the second model. In each fold hold out every row with the same earlier donor and refit both models on the other families. Pool the squared held-out residuals over intermediate donors before taking the square root. A positive change, RMSE(base) minus RMSE(extended), favours the earlier measurement. Give both RMSEs, the signed change, the number of families and the number of branches for each of the 54 comparisons. A missing measurement or a rank-deficient training fit makes that window unevaluable. Keep its row and record the reason.

Summarize the distribution of changes with the median and range, and count improvements secondarily. Round only for display. Check each arm and generation against the source map (48 unique donors, 96 unique recipients). Reconcile both links of every joined row with the workbook's donor and paired-recipient cells, including complete coverage of the final plate. Reproduce the published one-transfer count out of 60 with the previous method.

## How much does donor position explain?

Use the one-transfer leave-one-donor-out RMSE from v0.6.6 and keep the two recipients of each donor together. Repeat the unrestricted shuffles in the previous order with NumPy's seed 20261202. For the local control, partition donor wells into blocks of two rows by three columns anchored at A1 (AB/CD/EF/GH and 1–3/4–6/7–9/10–12). Independently permute the donor absorbances among donor positions in each occupied block. Singletons stay fixed. Only wells supplying a recipient pair are eligible. Count donors in blocks containing at least two donors and report that count out of 48.

Use a separate NumPy generator with seed 20261202 for local draws. Visit series FR1 to FR3, drift then selection, G0 to G9, alphabetically sorted well labels and blocks in plate order. Draw 999 permutations per round for each control, allowing identity draws and tied values. Compare actual RMSE with the median for each control using a strict inequality. Give both medians, counts of shuffled errors at or below actual RMSE and the number of unrestricted wins retained or lost under local shuffling. A nearby surrogate can preserve aspects of plate position. Sample quantity and noisy measurements of sample composition remain possible explanations for a predictive association.

## Do the two spots move relative to one another?

Use the checksum-verified original Supplementary Video 2 and zero-based inclusive frames 158–164 and 187–191. Use the existing crop, eight-connected interior component definition, minimum 12 pixels and six columns, left-to-right labeling, nested footprints at cutoffs 160, 190 and 220 and unambiguous consecutive-frame overlap at 220. Flag any failed frame or link in the stated sequences. Use unweighted pixel centroids and preserve image axes (+x right, +y down). For each frame and cutoff report the right-minus-left vector, its length in pixels and its angle in degrees clockwise from +x.

For each cutoff take the last relative vector minus the first. Call the net directions consistent if all three nonzero changes have pairwise positive dot products (all pairs are less than 90° apart). Also report the signed change in separation. Compare net displacement magnitudes with the largest distance between relative vectors obtained at different cutoffs on any single frame of the sequence. Use that spread as a sensitivity scale in pixels. Publish both complete sequences, including intermediate reversals. Common translation cancels in the vector. Rotation, deformation and threshold-dependent centroid shifts can still contribute.

These are descriptive comparisons. Overlapping windows, shared well ancestry and repeated measurements of the same film limit independence. Independent boundary scores and the original ten optical sections remain outstanding.
