# What the existing records measure

4 December 2026. A real calibration requires a known ice cap and the recovered acetaldehyde in each depth channel. A real classification test also requires independently prepared batches, their histories, and a grain identifier, radius and retained amount. The screened records supply pieces of this design. None supplies the joint observation needed to replace either synthetic test. No eligible validation outcomes were opened.

## What this iteration adds

| Deliverable | Prior coverage | Remaining work |
|---|---|---|
| Between-grid test | The original [response table](../simulations/ice-grain/response.tsv) evaluates the specified discrete settings. The placement sweep varies position for an ideal detector. | Check intermediate physical and detector settings jointly at ten channels and nominal burial 0.25 R. |
| Withheld-standard calibration | The [laboratory table](ice-depth-lab.md) includes a known cap and a different-analyte thickness series. | Predict recovered fractions at an independently withheld thickness and compare against a deliberately asymmetric response. |
| Mechanism comparison | The [prior result](ice-depth-result.md) already exhibits identical surface deposits and proposes measuring their subsequent behavior. | Derive the consequence of a common evolution and specify the measured difference that could justify kinetics. |
| Withheld-batch classification | The [measurement specification](ice-depth-result.md#blind-measurement-specification) gives an experimental design. The [E5 event trace](ice-depth-cda.md) has individual impacts and unknown preparation. | Score anonymous reads once on separately generated whole batches, with indistinguishable controls. |

The starting LIFE revision was `fa3a4bc09f28f653e7fd938947da940469518f98` on local `main`. These uncommitted inputs are identified by their SHA-256 digest.

| Input under `simulations/ice-grain/` unless indicated | SHA-256 |
|---|---|
| model.py | `9274aa6105d7552d361b71023618ca0713def68f672a30f81b79d3bbf833b64d` |
| example.json | `9f81a3127b9a3b38078b33b2e2b26afbddc1059f85c8ff6cda6fec56f565b003` |
| sweep.py | `58eb490bfb94ec0d9d19e560d6cdc7dfe7fc6355872719c7365982eaecce0e13` |
| depth_response.py | `c2563ad96fab651bf7433fa2cb9faf2b164526860c32265cf2afdf3bd65e1d72` |
| placement.tsv | `adbe46c6794b771b32c188bbb79214dd989603b4ae523a79dc89151ee04af6f1` |
| response.tsv | `ef6e4226ae4a71f3b2ce1eeb0e9d5566354caf6b503bacd9d9bbf1a26e45e9cb` |
| iterations/ice-depth-result.md | `ed81b3ec1ec5a6d761263d09adfc92655426d2cfc1add0b35be930a95c563941` |

In the five [programme checkouts](cross-project-status-2026-12-04.md), the review searched working-tree Markdown for acetaldehyde, ice-depth and ice grain, and checked filenames at each distinct local and remote-tracking branch tip for those terms and Enceladus. LIFE, Origins, Recurrent, the Recurrent supplement and Fate respectively had 5, 9, 11, 4 and 11 distinct tips. Only LIFE's working files returned relevant measurements. For the same projects the public GitHub pulls API (`state=all&per_page=100`) returned 10, 8, 9, 1 and 3 pull requests. None mentioned these subjects in its title or body. This scope leaves unnamed datasets and code paths outside the search.

## Measurements, interpretations and predictions

The [seven earlier rows](ice-depth-lab.md) supply the adsorption enthalpy, desorption energies, bulk vapor uptake, freeze-drying retention, spatial maps of other solutes, a known-order acetaldehyde film and a calibrated pyrene damage depth. Each retains its original unit and access limit. The earlier freeze-drying record is abstract-only. None of the seven gives a validated ten-channel error. The rows below report the closest new evidence and the additional reading of the known-order film.

| Study and locator | Authors' prediction or interpretation | Measured result and observation unit | Missing column for LIFE |
|---|---|---|---|
| [Enceladus brine Raman maps, Table 1 and Figs. 2 and 5](https://doi.org/10.3847/PSJ/aced90) | Spatial partitioning was the question. Association of charged groups with salt ions was offered to interpret the observations. | Raman intensity at surface pixels of frozen, annealed brine. Glycine and aspartic acid occur preferentially with salt hydrates. Fig. 2 covers a 20 × 20 μm field. | Acetaldehyde mass by radial shell after freezing a solution. |
| [Europa brine Raman volume, Fig. 2 and Table 1 sample 1](https://doi.org/10.3847/PSJ/adb62b) | The paper interprets partitioning from the maps. No prospective acetaldehyde prediction was located. | A 3D Raman map at 100 K resolves glycine and epsomite apart from water-rich regions in a slowly frozen brine. The voxel belongs to one mapped sample. | Acetaldehyde-specific signal with radial registration and recovery. |
| [Postberg et al., elemental maps and discussion, pp. 8–11](https://oro.open.ac.uk/112371/1/sciadv.aee7256.pdf#page=8) | The authors predict that fragmentation after segregation can concentrate a rare solute into a subset of daughter grains. This predicts variation **among** ejected grains. | Top-down elemental intensities on flattened, freeze-dried brine droplets show larger salt patches at slower cooling. The beam integrates a depth range. The authors also varied beam voltage to probe a shallow and a deeper range as described on p. 21. | Calibrated layers of retained aldehyde **within** an intact grain. |
| [Acetaldehyde hydrate supplement, Fig. S8](https://doi.org/10.1021/acs.jpclett.3c01181.s001) | Following the measurement, the authors attributed the spectral changes to loss of most aldehyde and entrapment of a smaller fraction as hydrate. | Reflection IR spectra of a whole planar film during warming after deposition of 75 monolayers of acetaldehyde and 150 of water at 10 K. A carbonyl feature at 1734 cm⁻¹ appears. | Raw channel counts and total recovery at known depth and temperature. Film-integrated absorbance alone gives neither. |
| [Molpeceres et al., Fig. 8](https://doi.org/10.1051/0004-6361/202243489) | Trapping and release during ice crystallization interpret the measured desorption signal. | Temperature-programmed desorption of films at different initial acetaldehyde coverages on amorphous water ice. The selected coverage is an input for each film. | A calibrated overlayer thickness paired with recovered mass in each channel. |
| [Laboratory impact study, Fig. 3, SI Table S1 and Fig. S3](https://doi.org/10.1073/pnas.2313447120) | Earlier calculations and analogue experiments predicted survival of detectable amino acids in hypervelocity impacts. | A mass spectrum per impact of a laboratory-generated ice grain. Fig. 3 pools 230 or 214 impacts by pH. Preparing different solutions changes the spectra, including histidine detectability. | Batch-labelled acetaldehyde preparations with grain-specific depth channels. Many impacts on the same condition do not establish independently prepared batches. |

## Search boundary

Queries combined acetaldehyde with frozen aqueous droplet, radial concentration profile, water overlayer, thickness, recovery and thermal desorption. The batch search combined Enceladus, controlled preparation, single ice grain, composition and impact. Search results were screened by measurement unit before considering numerical outcomes. For each gap we queried the OpenAlex work by DOI, retrieved the titles and DOIs for its indexed `referenced_works`, then retrieved one page of citing titles with `filter=cites:WORK&per_page=100`. The table gives counts for this search date. This is one citation hop without recursive expansion.

| Gap and seed | Indexed references / citing works | Nearby records and stopping point |
|---|---:|---|
| Frozen-solution profile, [amino-acid mapping](https://api.openalex.org/works/W4386258082) | 41 / 14 | The backward pass includes [frozen phase partitioning](https://doi.org/10.1029/2020JE006628). The forward pass leads to the Europa 3D glycine map above. It adds a spatial coordinate but the tracer is glycine. |
| Droplet segregation, [fragmentation study](https://api.openalex.org/works/W7204199638) | 79 / 4 | The references include [salty-grain freezing and mineral assemblages](https://doi.org/10.3847/PSJ/adb305). The citing set includes a study of spore detection. Neither title describes acetaldehyde shell recovery. |
| Known burial and same analyte, [clathrate film](https://api.openalex.org/works/W4379376109) and [desorption study](https://api.openalex.org/works/W4284712616) | 48 / 14 and 66 / 24 | Backward links include hydration thermodynamics and [volatile diffusion](https://doi.org/10.3847/1538-4357/aad227). Forward links include [clathrate photolysis](https://doi.org/10.1021/acs.jpclett.6c00885) and the [Ferrero binding-energy series](https://doi.org/10.1093/mnras/stac2358) already reviewed. No retrieved record supplied measured acetaldehyde counts per channel for an independently calibrated cap. |
| Independent grain batches, [impact study](https://api.openalex.org/works/W4389326520) | 41 / 16 | Backward links include [production and impact characterization of grain analogues](https://doi.org/10.1021/acsearthspacechem.2c00087). Forward links include [single-grain biosignature analogues](https://doi.org/10.1126/sciadv.adl0849). The observers return impact or ion-desorption spectra. The search did not identify batch IDs crossed with the three target histories and radial aldehyde counts. |

The next experimental record that would change this assessment is a temperature-tracked, known-cap standard with radius, retained amount and raw channel counts for each grain. Classifier validation additionally needs independent preparation IDs and concealed histories. Until such records are identified, the held-out tests measure properties of a synthetic observer.
