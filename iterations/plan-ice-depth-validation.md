# Does one percentage point of error still separate the two preparations?

4 December 2026, before calculating the new profiles. On local main at fa3a4bc09f28f653e7fd938947da940469518f98, the uncommitted [original grid](ice-depth-result.md) allowed strictly less than 1.081 percentage points per channel. The original scenario, 24-case sweep and saved tables reproduced before this extension. SHA-256 of the baseline files in simulations/ice-grain follows.

| File | SHA-256 |
|---|---|
| model.py | 9274aa6105d7552d361b71023618ca0713def68f672a30f81b79d3bbf833b64d |
| example.json | 9f81a3127b9a3b38078b33b2e2b26afbddc1059f85c8ff6cda6fec56f565b003 |
| sweep.py | 58eb490bfb94ec0d9d19e560d6cdc7dfe7fc6355872719c7365982eaecce0e13 |
| depth_response.py | c2563ad96fab651bf7433fa2cb9faf2b164526860c32265cf2afdf3bd65e1d72 |
| placement.tsv | adbe46c6794b771b32c188bbb79214dd989603b4ae523a79dc89151ee04af6f1 |
| response.tsv | ef6e4226ae4a71f3b2ce1eeb0e9d5566354caf6b503bacd9d9bbf1a26e45e9cb |

Match final grain radius and retained acetaldehyde. Observe individual grains and replicate by separately prepared batch. Compare frozen solution with a buried vapor coating and use exposed coating as a control. I predict intermediate settings can reduce the strict error ceiling below one percentage point. I predict identical measured profiles from different preparations will be indeterminate.

At ten channels and nominal burial 0.25 R use the [previous response](plan-ice-depth-response.md), with common width and blur. Vary actual burial over 0.20–0.30 R, width over 0–0.02 R, blur over 0–0.05 R, independent grain offsets over ±0.01 R and outer recovery over 0.9–1.1. Allow uniform fractions from zero to one for solution and zero to 0.9 for coating. Minimize the largest absolute difference across corresponding channels. A single pair within 0.02 in every channel falsifies the proposed guarantee. Reconstruct the old minimum, refine near it including channel edges, then use a deterministic sample of up to 100,000 pairs across the ranges if needed. Stop on independent shell-integration confirmation. Preserve the midpoint as a compatible observation. A finite search without a witness leaves the continuous minimum open.

Only grain-resolved records with known preparations and independent batches qualify for the empirical holdout. In their absence use synthetic standards and batches. For calibration freeze a uniform sphere, exposed point layer, training overlayer at 0.18 R and withheld overlayer at 0.32 R. Use true blur 0.04 R, offset zero and outer recovery 0.95. Fit a finite symmetric response library with blur 0.02–0.05 R by 0.005, offset −0.01–0.01 R by 0.005 and outer recovery 0.90–1.10 by 0.025. Compare the symmetric and inward-skewed generators under exact fractions, then at 1,000 and 10,000 recovered counts (200 independent repeats each, seed 20261204). Minimize maximum training-channel absolute error and carry all tied minimizers to the holdout. Record the envelope, signed channel bias and frequency exceeding 0.01. Report raw counts and separate total response. Conditional counts alone cannot determine absolute recovery.

Freeze the batch rule and split before scoring, as recorded in the batch protocol. Four whole batches per class train the scorer and four per class test it once. Keep the two identical controls separate. A shared subsequent process acting on identical states predicts identical observations. A kinetic extension would require measured growth, transport and preparation-dependent retention under a common thermal cycle.
