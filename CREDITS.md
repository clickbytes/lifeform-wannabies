# Credits

This project is in the public domain (CC0 1.0, see [`LICENSE`](LICENSE)). It stands on the work of others, listed here with the licence under which their material is used. Their material is **not** in the public domain: it keeps its own licence, and the files that hold it are marked in [`REUSE.toml`](REUSE.toml).

## Material held in this repository

| Who | What | Where in this repository | Licence |
|---|---|---|---|
| Sokolskyi and Baum (2026), Dryad dataset [doi:10.5061/dryad.fbg79cp99](https://doi.org/10.5061/dryad.fbg79cp99), version 422652 | Extract of the FR2 transfer log: 2112 rows, both arms, generations 0 to 10, 96 wells each, with parent, endpoint and pre-feed absorbance. Made by `prepare.py` from the Dryad workbook. | `simulations/well-carryover/fr2.csv` | CC0-1.0 (Dryad) |

The full Dryad dataset is not in this repository. Fetch it from [version 422652](https://datadryad.org/api/v2/versions/422652/download) as described in the [README](README.md).

## Works this project builds on (cited, not copied)

- Sokolskyi and Baum (2026), "Simple case of prebiotic evolution: vesicle populations can respond to selection for greater turbidity via emergent cooperative dynamics", Dryad, DOI 10.5061/dryad.fbg79cp99 (`vesdryad`).
- Sokolskyi and Baum (2026), "Prebiotically Plausible Vesicle Populations Can Respond to Selection for Greater Turbidity via Emergent Cooperative Dynamics", *Langmuir* 42, DOI 10.1021/acs.langmuir.6c00275 (`vesselect`).
- Sokolskyi, Ganju, Montgomery-Taylor and Baum (2024), "Evidence of Heritability in Prebiotically Realistic Membrane-Bound Systems", *Life*, DOI 10.3390/life14030284 (`vesinherit`).
- Li, Fang, Fan et al. (2025), "Migration and structural implication of cyanobacteria in biological soil crusts in response to water and particle burial", *The Innovation*, DOI 10.1016/j.xinn.2025.100947 (`crustwet`).
- Song, Burd and Rau (2023), "The deformation of marine snow enables its disaggregation in simulated oceanic shear", *Frontiers in Marine Science*, DOI 10.3389/fmars.2023.1224518 (`songbreakup`).
- Bar-Zeev, Berman-Frank, Girshevitz and Berman (2012), "Revised paradigm of aquatic biofilm formation facilitated by microgel transparent exopolymer particles", *PNAS*, DOI 10.1073/pnas.1203708109 (`barzeev`).
- Alcolombri, Nissan, Słomka et al. (2025), "Biogel scavenging slows the sinking of organic particles to the ocean depths", *Nature Communications*, DOI 10.1038/s41467-025-57982-5 (`alcolombri`).
- Hickman-Lewis, Garwood, Withers and Wacey (2016), "X-ray microtomography as a tool for investigating the petrological context of Precambrian cellular remains", Zenodo, DOI 10.5281/zenodo.58161 (`archivevol`).
- Inman, Humphries and Azam (2026), "Data from: Viscosity voxel counts in mucus aggregates from diatom cultures and coastal samples", Dryad, DOI 10.5061/dryad.x0k6djj26 (`inmanviscosity`).
- Chen, Anaya, Chen, Farr and Chin (2015), "Ocean Warming–Acidification Synergism Undermines Dissolved Organic Matter Assembly", *PLOS ONE*, DOI 10.1371/journal.pone.0118300 (`chensize`; the 32 means in `simulations/microgel-chamber/chen-size.tsv` are read from its Fig. 2).
- Kashyap, Caro and Templeton (2026), "Microbial growth rates captured using Raman-SIP reveal a highly active subsurface biosphere fueled by serpentinization", *Nature Communications*, DOI 10.1038/s41467-026-70622-w (`kashyap`).
- Kashyap, Caro and Templeton (2025), "Oman 2023 Raman-2H-SIP", Open Science Framework, https://osf.io/drm26/ (`omanarch`).
- Yamada, Mochizuki, Fukuda, Nagata and Mitarai (2026), "Measurements of the Size and Physical Properties of Marine Particles Using Atomic Force Microscopy: Implications for Marine Biogeochemical Cycles", *Geophysical Research Letters*, DOI 10.1029/2026GL122474 (`yamadaadhesion`).
- Jaqaman, Loerke, Mettlen et al. (2008), "Robust single-particle tracking in live-cell time-lapse sequences", *Nature Methods*, DOI 10.1038/nmeth.1237 (`jaqamantracking`).
- Hansell and Orellana (2021), "Dissolved Organic Matter in the Global Ocean: A Primer", *Gels*, https://pmc.ncbi.nlm.nih.gov/articles/PMC8482078 (`domprimer`).
- Engel, Endres, Galgani and Schartau (2020), "Marvelous Marine Microgels: On the Distribution and Impact of Gel-Like Particles in the Oceanic Water-Column", *Frontiers in Marine Science*, DOI 10.3389/fmars.2020.00405 (`marvelgel`).
- Marine gels, microgels, transparent exopolymer particles and dissolved organic matter, 14 works: `shiuestuary`, `lakereche`, `kernerriver`, `chin`, `chinsecret`, `uvgel`, `arcticgel`, `taylorc`, `pletikapicgel`, `tep`, `csp`, `micrograd`, `passowform`, `verdugo`. Authors, year, title and DOI for each are in [`references.bib`](references.bib).
- Protocells, coacervates, and prebiotic chemistry in hydrothermal, rock-pore and mineral settings, 20 works: `faresdry`, `rockfission`, `raincoac`, `jiadrops`, `zhu`, `lincoln`, `kurihara`, `segre`, `vasas`, `muchowska`, `formate`, `heatflow`, `vent2d`, `pores`, `springs`, `garcia`, `carbonsulfur`, `sforna`, `nims` and `cisar`. Details in [`references.bib`](references.bib).
- Early-Earth and Precambrian microfossil and organic-structure claims, and their critics, 23 works: `gsc24380`, `dresserland`, `gunflint`, `schopf93`, `schopf18`, `brasier02`, `brasier15`, `dodd`, `mcmahon`, `sole`, `papineau`, `botryoid`, `aspidella`, `wacey`, `mink`, `romanruins`, `coutant`, `gloves`, `epsnano`, `nanon`, `uwins`, `uwinsconf`, `uq`. Details in [`references.bib`](references.bib).
- Deep and extreme-environment microbiology, archaea, Borg elements, viroid-like agents and vesicles, 18 works: `lost`, `luef`, `lomstein`, `morono`, `boom`, `borg`, `borgcore`, `borgconvergence`, `obelisk`, `oceanrna`, `asgard`, `huber`, `tm7`, `prions`, `moody`, `jahn`, `diffusion`, `vesicles`. Details in [`references.bib`](references.bib).
- Theory of origins and of universal common ancestry, 3 works: `martins`, `theobald`, `shadow`. Details in [`references.bib`](references.bib).
