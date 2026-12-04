# Resolution of an ideal ice-grain depth measurement

The [prespecified sweep](plan-ice-grain.md) ran on 4 December 2026 on main from fa3a4bc09f28f653e7fd938947da940469518f98, with the local [model](../simulations/ice-grain/model.py) and [input scenario](../simulations/ice-grain/example.json). Run `python -B simulations/ice-grain/sweep.py` for all 24 rows. The scenario runner with `--json` also emits the model's source hash.

At equal total uptake the whole-grain integral gave zero contrast in every pair. Under sharp layering the coarsest tested bin width that distinguished all three histories depended on burial depth. Values below assume an absolute uncertainty of five percentage points of total solute per bin and a sharp instrumental boundary.

| Burial depth / final radius | Coarsest successful bin width tested | At an illustrative radius of 1 µm | Limiting absolute error per bin at that width |
|---:|---:|---:|---:|
| 0.25 | R/4 | 250 nm | <21.09 percentage points |
| 0.10 | R/10 | 100 nm | <36.45 percentage points |
| 0.02 | R/50 | 20 nm | <47.06 percentage points |

With 90% redistribution **none** of the tested bin widths separated all pairs at the same five-point uncertainty. At h/R = 0.10 and ten bins, the liquid–buried contrast fell from 78.30 to 7.83 percentage points. Separating that pair requires errors below 3.915 points per bin under the assumed criterion. The smallest pairwise contrast across the three histories requires errors below 3.645 points. Precision here refers to a fraction of all recovered acetaldehyde per grain.

This is a best-case depth response. The tabulated coating sits exactly on a bin boundary, assigned to the deeper bin. Any shallower burial at the same width puts it back into the surface bin. With a finite-width response, placement uncertainty, or fewer detected molecules per thinner layer, effective contrast can fall further. Freezing may itself concentrate solute near a surface. If freezing and deposition produce the same final profile, finer depth sampling alone cannot identify the route.

The model distinguishes specified end states under the stated assumptions. Classification accuracy for actual grains remains unmeasured. The most informative next input is the measured profile of a frozen droplet paired with a deliberately buried coating at matched retained amount and radius. Measure the instrument response on a depth standard before fixing bin width. See the [supplement and data sources](../simulations/ice-grain/README.md).
