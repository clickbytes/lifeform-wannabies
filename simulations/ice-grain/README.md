# When does an ice grain acquire its organic molecules?

Enceladus and Saturn's E ring · Supplement to the LIFE interaction catalogue

An impact spectrum from one freshly ejected plume grain contains features consistent with acetaldehyde. Cassini recorded the ions released by the impact. Their mass spectrum leaves the original depth of the material within the grain unresolved. A droplet can carry dissolved solute into the ice as it freezes. Vapor can also deposit solute on an existing grain, and subsequent ice growth can bury that coating. Both routes can carry ocean-derived material. [Fresh plume grain and laboratory comparison, Fig. 2a–b](https://doi.org/10.1038/s41550-025-02655-y) · [Growing grains in the vent, Fig. 8](https://doi.org/10.1093/mnras/stz2280)

## What we can calculate

The [protocol](../../iterations/plan-ice-grain.md) compares one spherical grain per history at equal final radius R and equal total retained solute. In the liquid case the solute follows ice volume. In the vapor cases a coating lies at the surface or at depth h. A tunable fraction of that coating redistributes uniformly. For each radial interval the model integrates shell volume exactly. It reports the largest difference between the two predicted fractions of total acetaldehyde in any measured layer. Unitless bin fractions sum to one per grain. This observable assumes equal recovery and an exactly known radius.

Run from the repository root with Python's standard library:

~~~sh
python -B simulations/run.py --scenario simulations/ice-grain/example.json --json
python -B simulations/ice-grain/sweep.py
~~~

The sweep prints 24 combinations and the maximum allowable absolute error for distinguishing all three pairs (the error must be strictly smaller). With one bin, all histories give the same total. Finer bins are ideal measurement channels. Their width is independent of numerical error because the shell integrals have a closed form.

## Data to collect for a calibrated supplement

The [numerical results and resolution table](../../iterations/ice-grain-result.md) translate fractional layer widths into example nanometres and quantify sensitivity to mixing.

| Input and source | What it constrains | What to keep |
|---|---|---|
| Cassini E5, Khawaja et al. Fig. 2a and EI reference Fig. 2b, linked above. [NASA instrument archive and SPICE pointers](https://pds-atmospheres.nmsu.edu/data_and_services/atmospheres_data/Cassini_PDS3/cda.html) | Candidate chemical identity and encounter context. A flight event has no known uptake history. | Match the published event to the archive by spacecraft clock, product label and flyby. Save calibration version, impact speed, spectrum, units and checksum. The current calculation uses no event-level data. |
| [Acetaldehyde adsorption on ice, Darvas et al.](https://doi.org/10.1021/la204472k) | IR measurements and molecular simulation motivate a surface coating under the studied conditions. | Extract isotherms with temperature, pressure, ice structure and uncertainty before fitting surface uptake. |
| [Measured and calculated binding energies](https://doi.org/10.1093/mnras/stac2358) | Retention and desorption depend on the ice surface. | Preserve amorphous and crystalline ice separately. A binding energy alone gives neither a growth rate nor a diffusion coefficient. |
| Known-history laboratory grains, still needed | Actual profiles, segregation during freezing, redistribution during burial, and instrumental broadening. | Prepare dissolved, coated and overgrown batches. Match final sizes and retained amounts, include blanks, and calibrate depth response with independently measured ice overlayers. Record temperature histories, layer thickness, radius, recovery and depth uncertainty per grain. Reserve whole batches for blind scoring. |

For the next calculation, use those lab profiles to replace the uniform-liquid and thin-coating assumptions. Convolve both predictions with the measured depth response before comparing them. If kinetic data become available, add radial growth, diffusion and desorption. Refine the time step and radial mesh until changing either moves the predicted bin fractions by less than the measured uncertainty. A lateral map would be needed to justify modelling patchy deposition in three dimensions.

## Placement, depth response and the blind assay

The [follow-up calculation and measurement specification](../../iterations/ice-depth-result.md) tests the sensitivity of the primary frozen-versus-buried comparison to segregation, layer width, instrument blur, surface registration and differential recovery. Reproduce the saved error map with `python -B simulations/ice-grain/depth_response.py --check`. The [dated protocol](../../iterations/plan-ice-depth-response.md) gives the assumed grid.

The [between-grid search and blind validation](../../iterations/ice-depth-validation.md) extends the ten-channel case at nominal burial 0.25 R. It includes a shell-volume cross-check, synthetic calibration with a reserved thickness, and 12 held-out preparation batches.
