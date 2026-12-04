# How precisely must one grain be measured?

At nominal burial 0.25 R, ten radial channels separated a frozen droplet from a buried coating at a bounded error of one percentage point per channel throughout the tested grid. The strict ceiling was 1.08091 percentage points of total recovered acetaldehyde. At five points every tested width admitted ambiguity. These are design limits conditional on the [prespecified profiles and responses](plan-ice-depth-response.md). A candidate impact spectrum supplies chemical evidence, while this calculation needs a fraction recovered by depth in a single grain.

## What survives a change in coating position?

The [placement table](../simulations/ice-grain/placement.tsv) gives before/on/after probes and the exact extremes for each pair across a full bin of placement, clipped at the grain boundaries. For a sharp, unmixed deposit and a five-point error per channel, all three routes were distinguishable at the following coarsest tested widths. One whole-grain channel gave zero in every comparison.

| Nominal burial | At the exact nominal position | Across the placement interval | Why the nominal width fails |
|---|---|---|---|
| 0.02 R | R/50 | None | A shallower coating still occupies the surface channel at R/50. |
| 0.10 R | R/10 | R/50 | At R/10 both coatings can occupy the surface channel. |
| 0.25 R | R/4 | R/10 | At R/4 both coatings can occupy the surface channel. |

With 90% redistribution the primary pair at 0.10 R and R/10 fell from a nominal 7.83 to a worst-case 7.29 percentage points of contrast. The exposed and buried controls can coincide, giving zero three-way margin. Complete redistribution makes all three uniform, and zero overgrowth makes the two coatings identical. At an illustrative R of 1,000 nm the three tested multichannel widths are 250, 100 and 20 nm.

## Measurement requirements with finite response

For a physical layer from depths a to b (in units of R), the mass in any overlapping interval [u,v] is proportional to (1−u)³ − (1−v)³. The physical profile is a mass-weighted mixture of a uniform grain and one such layer, including the point-layer limit. The readout moves each depth by its registration offset and a blur displacement, assigns it to a channel, and keeps any signal displaced beyond the grain in the nearest terminal channel. These operations conserve mass. Finally the readout multiplies the outer-channel signals by their relative recovery and divides every channel by the recovered total. A gain of 1.1 is relative to inner-channel sensitivity. It does not represent recovery of more material than the grain contains.

The [response map](../simulations/ice-grain/response.tsv) gives all three pairwise minima and both strict error ceilings for each combination of channel width, coating width, blur, nominal burial and droplet family. Within each row the coating width and blur are shared. Position, redistribution, registration and relative recovery vary across individual grains. We minimized over whole profile pairs, then over the tested common settings. Larger errors, additional physical profiles or untested intermediate settings require a new comparison.

| Nominal burial | Coarsest width passing 1 point, primary pair with segregation allowed | Highest primary ceiling over tested widths, percentage points | Coarsest width passing 1 point, all three with segregation allowed |
|---|---|---:|---|
| 0.02 R | None | 0 | None |
| 0.10 R | None | 0.92757 (R/50) | None |
| 0.25 R | R/10 | 1.08091 (R/10) | None |

A fully surface-enriched droplet and an exposed coating can have exactly the same profile at **every** nominal burial, even with perfect readout. This pair rules out guaranteed three-way classification. At 0.02 R the primary pair can also give identical readings even at R/50. For example, with a point layer, zero blur, actual burial 0.01 R and registration error -0.01 R, the buried material reads at the surface. Other zero margins in the map depend on the specified measurement channels. At 0.25 R and R/10, imposing a uniform droplet gives a three-way ceiling of 0.96764 points. The combined blur, recovery, placement and mixing allowances consume the remaining margin at a one-point error. More channels alone do not guarantee a larger margin.

To reproduce, use the repository virtual environment (Python 3.14.7, NumPy 2.5.5) from the root:

```sh
python -B simulations/ice-grain/depth_response.py --check
python -B simulations/ice-grain/depth_response.py --profiles profiles.tsv
python -B -m unittest tests.test_ice_depth -v
```

The first command compares the 120 placement rows and 144 response rows byte for byte. Omit the option to regenerate both. The second writes all 7,128 individual readouts, including their settings, relative total recovery and fractions from surface to centre. The original [scenario and three outputs](ice-grain-result.md) remain reproducible. An independent integration of the inverse image of each channel, using rational shell volumes for the R/10, 0.25 R primary comparison, gave a half-contrast of 0.010809111540013655. Both calculations integrate the profiles analytically.

## Blind measurement specification

The [Cassini event trace](ice-depth-cda.md) narrows Fig. 2a to an oxygen-bearing E5 subgroup. The public figure and event list leave the individual grain ambiguous. The [laboratory evidence table](ice-depth-lab.md) separates adsorption and desorption measurements, freezing studies, and buried-film readouts. It includes a sequential acetaldehyde/water film with an integrated infrared measurement. The screened studies supply neither the calibrated channel response nor the matched known-history grain batches needed here. The formation question therefore remains open. The following specification is the validation deliverable until suitable samples are available.

Use three preparations with matched final radius distributions and retained acetaldehyde amounts. Freeze a solution, coat preformed ice from vapor, and coat then overgrow with a measured thickness of clean ice. Prepare aldehyde-free ice blanks for each handling sequence. Include a depth standard with independently measured layer and overlayer thicknesses, and quantify recovery against a matched whole-grain assay with calibrated added amounts. Measure blanks, outer-to-inner carryover and recovery across depth, temperature and radius. Record grain and batch IDs, temperature and time histories, ice phase, pressure, dose, final radius and its uncertainty, overgrowth thickness, raw counts, blanks, recovered total, losses, detection limits and the uncertainty and covariance of the normalized fractions.

Assign whole independent preparation batches from every route to calibration or validation before inspecting their profiles. Keep at least two held-out batches per route so between-batch variation is observable; use pilot batch variation to size the study for the required precision. Blind route and batch identities to the scorer. Estimate blur, registration, recovery and admissible profile families on calibration batches. Fix these quantities, bin edges, blank and low-recovery exclusions, simultaneous error bounds and the classification rule before the validation labels are opened. The rule scores each eligible grain against all three predicted profile sets. Exactly one compatible route yields that call; multiple or zero compatible routes yield an indeterminate call, with the reason recorded.

Score the held-out batches once. For each true route report counts in four columns (frozen, exposed, buried, indeterminate), the eligible and excluded grain and batch counts, error and indeterminate rates, and intervals resampling whole batches within route. Report small batch counts explicitly. For physical overlap, split the same preparation series before applying two independently measured overgrowth thicknesses and compare the resulting band displacement against paired freezing controls, keeping track of independently added material. A matched displacement in both controls would leave the route unresolved. Rate-based growth simulations require measured front motion, transport and retention under those preparations.
