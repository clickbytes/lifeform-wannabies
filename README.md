# Project LIFE

The [findings](findings/README.md) bring together the project's tested observations, the evidence for each result and the measurements that could settle the remaining questions.

**Research status:** working hypothesis and evidence audit; unpublished and not peer reviewed. No contemporary natural origin of an independent hereditary lineage has been established here. Work was paused on 3 December 2026; the [checkpoint](TODO.md#resume-here) says where it stands and how to resume.

The [research programme](RESEARCH_PROGRAM.md) defines how case records, source audits, open questions, and decisions will be added to this manuscript. It also explains the relationship to the broader [Recurrent Abiogenesis on Earth](https://github.com/clickbytes/recurrent-abiogenesis) compendium. For citation metadata, see [CITATION.cff](CITATION.cff) and cite the version tag you read.

To resume interrupted work, open the [current checkpoint and research queue](TODO.md). The [agent guide](AGENTS.md) explains how to verify a result and leave the next session a reproducible handoff. What only the owner can decide or do, such as writing to a study's authors, is collected in [WAITING.md](WAITING.md).

Models live under [simulations/](simulations/README.md). Run `python simulations/catalog.py` from the repository root to see which simulations are committed on each local or remote-tracking branch. You can inspect another branch while staying on `main`.

Open the [research status](simulations/STATUS.md) to see which questions have evidence and which observations are missing. Run `python simulations/run.py --all` for all eleven scenarios across twelve models. The [results](simulations/RESULTS.md) include a PM-adjusted FR2 data comparison. Launch the interactive [2D microgel chamber](simulations/microgel-chamber/README.md) with `python simulations/microgel-chamber/app.py` to explore how water conditions and material replacement affect two particle families. The same chamber also builds as a [native window](simulations/microgel-chamber/README.md#run-the-native-chamber) with Go 1.27, Ebitengine 2.10.6 and debugui 0.3.1. The [simulation guide](simulations/README.md#what-have-we-found) includes the report and JSON commands.

The [full migration plan](docs/migration/README.md) provides 24 ordered implementation packets, exact content destinations, record contracts, validation gates, and handoff instructions for future agents. The [M01 handoff](migration/handoffs/M01.md) records the first identity reservations and the accepted architecture.

The [chamber accuracy audit](simulations/microgel-chamber/ACCURACY.md) checks the camera's size estimates against published measurements at different temperatures and pH values. Could a small patch of old polymer still hold a gel to a surface after most of its material has been replaced? The [manuscript](life.md#adhesion-after-exchange) explains the comparison. The [source review](simulations/microgel-chamber/ACCURACY.md#which-materials-and-data-could-distinguish-the-explanations) identifies which measurements exist and which still need to be made on the same gel.

The [English manuscript](life.md) is a working draft based on v0.6.10. It examines observations that could reveal contemporary abiogenesis and the evidence available from unrecognized fossil structures. Its [terrestrial chapter](life.md#between-rainfall-events) addresses 20 questions about land environments. The [microgel audit](life.md#natural-microgel-history) separates population time courses, cultured-cell release and already-formed gels in flowing seawater. The new [chapter on missing evidence](life.md#missing-particle-evidence) follows one example particle from first sighting to its fragments and outlines a [proposed study of how reliably readers recognize breakup](life.md#particle-tracking-study). The [earlier-donor test across transfer conditions](life.md#transfer-conditions) remains a separate analysis of well populations.

[Version 0.4.0](life.md#new-measurements-and-controls) contains earlier analyses of vesicle selection and activity in the BA3A borehole. It connects those results with microgel formation and consumption, imaging of the same field in Gunflint chert, and the [citation records for the original nanobe report](iterations/uwins-citations-v0.4.0.tsv).

The [v0.3.0 plan](iterations/plan-v0.3.0.md) preserves the questions and assessment criteria recorded before the audit. Question numbers link the plan to the findings. Run `git show v0.2.0:life.md` to recover the manuscript as it stood at the start of that audit.

## Open threads

What is unfinished, in one place: decisions only the owner can take, leads that closed without an answer, and questions the register still marks open or partial. The list is generated from [WAITING.md](WAITING.md), the [cards](cards/README.md) and the [question register](simulations/questions.json) by `python tools/threads.py`, and `--check` fails if this section has drifted from them.

<!-- open-threads:begin (generated by tools/threads.py; do not edit by hand) -->
Every entry carries a rating from 0 to 3 on three separate axes, fixed in [the rating protocol](iterations/plan-question-ratings.md): F, how firmly it is founded; D, whether what it names could settle it; L, what settling it would change. Each group is ordered by D and then L, the order in which work can be started.

**Waiting on the owner** ([WAITING.md](WAITING.md)). Nothing here is done on anyone's behalf.

- W-01 (F3 D2 L2): Write to the corresponding author of the soil crust study, Yuanming Zhang, using [the draft](correspondence/crust-authors.md), addressed from the article's own correspondence line.
- W-02 (F3 D2 L2): Write to the corresponding author of the marine snow film, Matthew J. Rau, using [the draft](correspondence/song-authors.md), and optionally to the data repository about two linked datasets that read "Data not available".
- W-06 (F2 D2 L2): Ask the authors of the vesicle-population study (Sokolskyi and Baum, Langmuir 2026) how the pre-feed reading was taken and whether repeated optical readings of the same well exist.

**Trails and incomplete investigations** ([cards](cards/README.md)): histories that left the same trace and were not separated.

- [OC-0001](cards/OC-0001.md), A bright structure appears in rewetted soil crust where the dry panel shows none (F3 D2 L1): closed as no record; the card names the record that would settle it.
- [OC-0003](cards/OC-0003.md), Three FR2 windows exceed a null whose four parameters nobody measured (F2 D1 L2): closed as no record; the card names the record that would settle it.
- [OC-0002](cards/OC-0002.md), One aggregate becomes two in a display film, and the film is the only record of the moment between (F3 D1 L1): closed as does not distinguish; the card names the record that would settle it.

**Research questions not yet answered** ([register](simulations/STATUS.md)). The register gives the basis and sources of each rating.

- identity (partial; F3 D3 L1, partly answered elsewhere): Do we still follow the same object after it is hidden, and can we name its parts when it splits or disappears? Next: Compare blinded calls with known events.
- carryover (partial; F3 D2 L2, partly answered elsewhere): Can transferred material alone explain resemblance between wells? Next: Calibrate optical measurement error and transfer variability, then test on an independent series with paired endpoint and pre-feed readings.
- ice-uptake (open; F2 D2 L1, partly answered elsewhere): Can the depth profile of an organic molecule identify how an ice grain acquired it? Next: Measure depth response and held-out freezing, coating and overgrowth batches at matched retained amounts.
- arrival (partial; F3 D2 L1): Can the camera see a particle on its way into view? Next: Count known arrivals with a visible path in one timestamped sequence.
- preservation (partial; F3 D2 L1): Could preparation, sectioning or minerals produce a fossil-like image? Next: Test blinded classifications of known biological and abiotic structures at matched coordinates across imaging methods.
- persistence (open; F1 D1 L3): After a gel has exchanged its polymers with the surrounding water, does its adhesion still differ from that of a freshl… Next: Compare a lower bound on post-exchange adhesion with the upper force compatible with the residual active core on that particle.
- heredity (open; F3 D1 L3, partly answered elsewhere): Do physically separate descendants rebuild a parent's distinctive property when they receive new material? Next: Follow two families through two generations in shared water.
- independence (open; F2 D1 L3, partly answered elsewhere): Where the material of an object comes from existing organisms, could its capacity to transmit a trait still have arisen… Next: Link object, producer history and material provenance in the same record.
- timing (open; F2 D1 L3): Did the capacity to transmit a trait arise during observation, or was it first noticed then? Next: Compare the same particle before and after the change.
- frequency (open; F3 D1 L2): What event frequency could our search have missed? Next: Define the event and independent opportunities.
- site (partial; F3 D1 L1, partly answered elsewhere): Does a recurring property return with transferred material, or in the same place after rewetting? Next: Swap residues of material between sites and test what the property follows.
<!-- open-threads:end -->

## Build

The [v0.5.0 plan](iterations/plan-v0.5.0.md) contains 20 questions about contemporary terrestrial environments and their fossil record. Version v0.4.0 is its starting point. Build the plan and its references with `pandoc --defaults=pandoc.yaml iterations/plan-v0.5.0.md -o iterations/plan-v0.5.0.html`.

The project uses Pandoc's built-in citation processor. Pandoc 3.9 suffices to reproduce this edition. Run the following command in the project directory after installation. It produces `life.html` for a web browser. The build uses the local bibliography and works offline. [Pandoc installation](https://pandoc.org/installing.html) · [Manual](https://pandoc.org/MANUAL.html)

```sh
pandoc --defaults=pandoc.yaml life.md -o life.html
```

A PDF can be saved from the browser's print view. To exchange the manuscript with an editor, change the output option to `-o life.docx`.

## Citations and further work

The text and metadata are in [life.md](life.md), BibTeX records in [references.bib](references.bib), and shared settings in [pandoc.yaml](pandoc.yaml). Each new paper can be a separate Markdown file with its own title, language, and date. Change the input and output filenames in the build command. Pandoc includes only cited references.

Article titles and author names in the bibliography and citation export retain their published spelling, including original-language titles, so that source records remain identifiable.

Cite a single work as `[@uwins]` or multiple works as `[@dodd; @mcmahon]`. Use keys from the BibTeX file and place citations beside the claims they support. The “References” heading and empty `refs` block in the manuscript mark the bibliography position. An unknown citation key fails the build.

## Reproduce the v0.4.0 calculations

Only Pandoc, the bibliography, and the `figures` directory are required to build the text. The following steps independently reproduce the analyses. The paths in the commands indicate where the downloaded data should be saved.

1. Download `Raman_spectra_tidy.csv` from [BioStudies S-MBRS23](https://www.ebi.ac.uk/biostudies/studies/S-MBRS23). The SHA-256 checksum of the version used is `a42f6606bcd0f1cda9406632d65005d23f23101941ed90ad258fc3341f1a4a82`. With Python and NumPy 2, run `python analyses/ba3a.py /path/to/Raman_spectra_tidy.csv`. The output gives counts at each time point, the H₂O control threshold, repeated profiles, and a label consistency check.
2. Download and unpack [Dryad dataset version 422652](https://datadryad.org/api/v2/versions/422652/download). With Python 3.10 or later and openpyxl, run `python analyses/vesicles.py /path/to/spreadsheets`. The script compares the FR1–FR3 series in `FR1_log.xlsx`, `FR2_log.xlsx`, and `FR3_log.xlsx`. Absorbance readings come from rows 2–97 of `drdata` and `seldata`. Donor–recipient pairs come from `drcode` and `selcode`. Add `--figure figures/turbidity-fr.png` with Matplotlib installed to reproduce the plot. [Dataset and measurement units](https://doi.org/10.5061/dryad.fbg79cp99)

## Reproduce the v0.5.0 calculations

1. Download [Supplementary Video 2](https://pmc-oa-opendata.s3.amazonaws.com/PMC8755537.1/41557_2021_830_MOESM3_ESM.avi). Run `python analyses/droplet_film.py 41557_2021_830_MOESM3_ESM.avi` with Python 3, Pillow, and NumPy. The script checks the SHA-256 checksum, reads 192 frames at their original size, and reports the number of sampling offsets that retain each of two observed sequences. An offset within this one film is the unit of analysis.
2. Run `python analyses/vesicles.py /path/to/spreadsheets --founders` on the FR1–FR3 Dryad files above. The result is the number of founding wells still represented in each generation of both arms. Without this option, the script produces the v0.4.0 outputs.
3. Reproduce the two spring-water bounds by dividing the DOC values in Table 1 by 12. The distance changes in the soil crust come from the labels in Fig. 4P–Q and use `100 × (wet − dry) / dry`. [Spring water](https://doi.org/10.3390/life8020011) · [Soil crust](https://doi.org/10.1016/j.xinn.2025.100947)
4. Download the G15 Nikon, G15 Versa, and DR1 files from deposit 58161. The `gridsize`, `voxelunit`, and `voxelsize` fields in the headers named in the manuscript reproduce the scale comparison. Multiply millimetres by 1000 to obtain micrometres. [Tomography data](https://doi.org/10.5281/zenodo.58161)

## Reproduce the soil crust registration

Download the full [Figure 4 JPEG](https://pmc-oa-opendata.s3.amazonaws.com/PMC12447652.1/gr4.jpg). With NumPy and Pillow installed, run `python analyses/soil_crust_registration.py gr4.jpg`. The [coordinates and image checksum](analyses/soil_crust_points.json) identify the exact input and the three points withheld from fitting.

The default comparison uses a minimum channel intensity of 210 and a search radius of four pixels. To reproduce the sensitivity table, repeat the command with each combination of `--threshold` (190, 210, 230) and `--radius` (2, 4, 6), counting the wet rows marked unique.

Use `--trace-cutoffs` with the same JPEG to follow components by exact pixel containment within each panel. Each output row gives the low-cutoff centre and size, boundary status, retained component sizes, and the total remaining pixels including small or boundary components.

## Reproduce the four follow-up tests

Run `python analyses/four_questions.py MODE INPUT`. Use `readers gr4.jpg build/reader-packet` to create a fresh reader packet (send only the four PNGs to readers), `displaced gr4.jpg` for coordinate controls, `stacks ARTICLE.xml` for the Li article caption and supplement inventory, `film VIDEO.avi` for sustained bands, or `transfers FR_FOLDER` for the held-out well predictions. Use the same Li figure, Ianeselli AVI and Dryad workbooks described above. The stack inventory uses the JATS XML for PMC12447652. The transfers calculation additionally requires openpyxl.

For the next iteration use `python analyses/film_tracks.py VIDEO.avi` for two-dimensional tracks, `python analyses/transfer_controls.py FR_FOLDER` for all ten rounds and the 999 within-round permutations (fixed seed 20261202), and `python analyses/boundary_controls.py projection gr4.jpg` for the two constructed stacks. To score independently returned masks, run `python analyses/boundary_controls.py score PACKET FIRST.json SECOND.json`. Each response maps the four displayed filenames to objects containing `image_sha256`, `category` (one, multiple, unreadable) and, for readable fields, `mask` (a relative path to a black-and-white 264 × 264 PNG with the region of interest in white).

## Reproduce the v0.6.7 calculations

The [protocol](iterations/plan-v0.6.7.md) was committed before the calculations. Use the three FR workbooks from Dryad version 422652 and the original Supplementary Video 2 linked above. The transfer script requires Python 3.10 or later, NumPy and openpyxl. The film script uses NumPy and Pillow. Generating the optional figure also requires Matplotlib 3.7 or later.

```sh
python analyses/transfer_controls.py FR_FOLDER
python analyses/transfer_history.py FR_FOLDER iterations/v0.6.7
python analyses/relative_motion.py VIDEO.avi iterations/v0.6.7 --figure figures/relative-droplet-motion.png
pandoc --defaults=pandoc.yaml life.md -o life.html
```

The first command reproduces the v0.6.6 one-transfer benchmark. The second joins generations by well ID, checks both links against the source map cells, and writes the [54 family-held-out comparisons](iterations/v0.6.7/two-transfers.tsv) and [60 spatial controls](iterations/v0.6.7/spatial-shuffles.tsv). D denotes drift and S denotes selection. RMSE is in absorbance units at 400 nm. In the two-transfer table a positive reduction favours adding the earlier donor. In the shuffle table, each rank counts draws whose error was at or below the recorded donor's error.

The third command writes [36 frame measurements](iterations/v0.6.7/relative-frames.tsv) and [six endpoint comparisons](iterations/v0.6.7/relative-endpoints.tsv). Frame numbers start at zero. Displacements are in original pixels and angles are clockwise from the rightward image axis. The [manuscript](life.md#does-well-history-improve-prediction-across-two-transfers) reports the answers and their limitations.

| Source file | SHA-256 |
|---|---|
| `FR1_log.xlsx` | `40abcad0cf41b02c7fa2ea1d0ba36a8666fb0e5942b7edd62abbc2e59d706610` |
| `FR2_log.xlsx` | `fddf328c71d8b8f5afd3f4836c6923c6fcce3693ae2a6efeeb63cf8be870666b` |
| `FR3_log.xlsx` | `8263937ca6f465b0e0d859316d2aa4be6cb7105b79ee38c24c44f2ab97e3599a` |
| `41557_2021_830_MOESM3_ESM.avi` | `a63bead5319dcb3148aab72a5ce080fa7b16bfb314c73e64d0cf0793e9065dac` |

## Reproduce the v0.6.8 calculations

Use the original `FR1_log.xlsx` from Dryad version 422652 and the checksum above. With Python 3.10 or later, NumPy and openpyxl, run:

```sh
python analyses/late_fr1.py FR_FOLDER/FR1_log.xlsx iterations/v0.6.8/two-transfers.tsv
```

The [protocol](iterations/plan-v0.6.8.md) was committed before fitting. The [table](iterations/v0.6.8/two-transfers.tsv) separates the 18 main comparisons from the two G9–G11 transition comparisons. A positive RMSE reduction favours adding the earlier donor. The `g0_founders` column counts the founders represented among intermediate branches, not the families withheld during fitting. To run the worksheet-boundary, auxiliary-column and family-fold tests, install the record-reader dependencies below and run `python -m unittest discover -s tests -v` with NumPy and openpyxl available.

## Reproduce the v0.6.9 calculations

Download and unpack all 16 transfer logs from [Dryad version 422652](https://datadryad.org/api/v2/versions/422652/download). With Python 3.10 or later, NumPy and openpyxl, run:

```sh
python analyses/transfer_conditions.py FR_FOLDER iterations/v0.6.9
```

The [log inventory](iterations/v0.6.9/log-inventory.tsv) gives checksums, sheet names, used columns (asterisks indicate position-inferred headers), map checks and exclusions for both arms of each workbook. The [window table](iterations/v0.6.9/two-transfers.tsv) distinguishes new comparisons, the earlier FR references and the FR1 transitions. It flags windows using inferred headers or syntax-only map corrections. The [condition summary](iterations/v0.6.9/condition-summary.tsv) includes RMSE ranges and a check using only labelled reading columns. See the [protocol and amendment](iterations/plan-v0.6.9.md) for the source-based eligibility rules.

## Verify the v0.6.10 microgel audit

Follow the [prespecified criteria](iterations/plan-v0.6.10.md) and open the figures, methods and archive links in the [evidence table](iterations/v0.6.10/microgel-evidence.tsv). For each row, check whether the material preserves the same imaged volume before appearance, brackets first visibility, and follows that particular boundary afterward. Compare published video fields and bulk time series separately. No source met the criteria for a new free-gel track, so there is no tracking command or series of estimated coordinates.

The table gives the checksum for the downloaded Verdugo Fig. 6 image. For Bar-Zeev Movie S1, the cited article and archive metadata identify the supplement, but the PNAS and PMC supplement routes did not provide the movie, and the Europe PMC supplementary endpoint did not return the file. The paper describes the acquisition interval. The audit does not claim movie playback or assign frame numbers. Article pages and title/DOI searches targeting Dryad, Figshare, Zenodo and PANGAEA did not locate a qualifying original recording. A DataCite search on the five primary papers' exact DOIs in `relatedIdentifiers.relatedIdentifier` returned no matching records. That search does not cover unregistered or unlinked deposits.

## Research records

Install the metadata reader dependencies with `python -m pip install -r requirements-build.txt` and run `python tools/records.py`. Use the [record templates](templates/) to create a record. The [M02 handoff](migration/handoffs/M02.md) describes the checks implemented for the migration record kinds; the card kind came later and its rules are listed in [cards/README.md](cards/README.md).

Run `python tools/threads.py` after changing `WAITING.md`, a card or `simulations/questions.json`; it rewrites the generated “Open threads” section above, and `--check` reports drift. Run `python tools/consistency.py` after changing any document. It walks the tracked Markdown and reports, all at once rather than stopping at the first, every relative link that does not resolve, every heading anchor that matches no heading, every `[@key]` absent from [references.bib](references.bib), and every `bib_key` in [sources/](sources/) that names no entry there. Headings are matched by both the GitHub and the Pandoc rule, because these documents are read in both. A SHA-256 written in prose is checked against a file only when a `<!-- sha256:path -->` comment binds it to one; every other hash is reported as unverified, and two hashes differing in one or two characters are reported as a likely typo. A link that resolves only because the file system ignores case is an error too, since a path that works on a Windows workstation can still be broken on GitHub. It exits 1 on an error, prints notes only with `--notes`, and never writes anything. `tests/test_consistency.py` keeps it pointed at this checkout.

[Decision D-0002](decisions/D-0002.md) adds the overlooked-observation card, one file per card under [cards/](cards/README.md), which names two histories that leave the same trace, the measurement that would separate them and whether the deciding record exists. [OC-0001](cards/OC-0001.md) is the first. The schedule arithmetic a card cites is in `tools/observer.py`; run `python tools/observer.py` for its three reference cases, and `python -m unittest tests.test_observer` to check them.

[OC-0002](cards/OC-0002.md) scores the Song supplement. With NumPy and FFmpeg installed and the pinned MP4 downloaded, run `python analyses/film_breakup.py PATH/video_1.mp4 --ffmpeg PATH/ffmpeg --json`; the [saved output](analyses/film_breakup.json) is what the card reports. The film is not in the repository, so the saved checksum is what proves these reproduce; `tests/test_film_components.py` covers the part that can be tested without it, the connected-component labeller, against an independent flood fill. The [second measurement](analyses/film_intensity.py), total brightness with no threshold, runs the same way and checks itself first with `python analyses/film_intensity.py --check`, which needs no film.

### Versions used for the current checks

Reproductions were last run on a Windows workstation with Pandoc 3.9, FFmpeg N-129461 (2 December 2026), and Python 3.14.7 in a virtual environment holding [requirements-build.txt](requirements-build.txt) (PyYAML and jsonschema), NumPy 2.5.5 and openpyxl. Pillow is needed by `analyses/boundary_controls.py`, `droplet_film.py`, `four_questions.py` and `soil_crust_registration.py`; nothing here needs SciPy or scikit-image. Without NumPy or openpyxl, `tests/test_transfer_history.py` is skipped as a whole, and the two tests in `tests/test_simulation_suite.py` that run the FR2 `well-carryover` model error rather than skip. Without `jsonschema` or PyYAML, `tests/test_records.py` cannot be imported and reports an error. The native-chamber tests that build Go skip when `go` is not on the path. The ice-depth response tests skip when NumPy is unavailable. The current suite has 125 tests.

The [M03 handoff](migration/handoffs/M03.md) explains the [baseline coverage map](migration/coverage.json) and the separate [v0.6.1–v0.6.7 provenance map](migration/later-releases.json). Run `python tools/inventory.py --check` to verify both against the pinned Git history and local release tags.

## Version history

| Release | Date | Scope |
|---|---|---|
| `v0.6.10` | 2 December 2026 | Source and figure audit of the visible history of individual natural microgels. |
| `v0.6.9` | 2 December 2026 | All 16 transfer logs inventoried, with two-transfer comparisons by protocol, nominal duration and arm. |
| `v0.6.8` | 2 December 2026 | Late FR1 two-transfer prediction, G13 continuation checks and G0 founder dependence. |
| `v0.6.7` | 2 December 2026 | Family-held-out prediction across two transfers, local donor shuffles and threshold sensitivity of relative droplet motion. |
| `v0.6.6` | 2 December 2026 | Spatial tracks, depth ambiguity, reader-mask scoring and donor-label controls across ten transfers. |
| `v0.6.5` | 2 December 2026 | Local reader packet, displaced-coordinate control, slice inventory, droplet trajectories and donor-well prediction. |
| `v0.6.4` | 2 December 2026 | Traced individual patches across cutoffs and identified which objects account for complete matching. |
| `v0.6.3` | 2 December 2026 | Soil crust matching at nine combinations of intensity and radius, and M02 record validation. |
| `v0.6.2` | 2 December 2026 | Local registration of dry and wet soil crust, bright patch counts, and M01 identity ledger. |
| `v0.6.1` | 1 December 2026 | [Local object identity audit](life.md#object-identity-audit) across marine series, rehydrated soil crust, and fossil specimen WF4-1. [Migration baseline](migration/handoffs/M00.md) captured before the revision. |
| `v0.6.0` | 1 December 2026 | English edition of the complete manuscript, iteration plans, documentation, scripts, and figure labels. |
| `v0.5.0` | 1 December 2026 | Twenty terrestrial questions, concentration bounds for two springs, four matched soil-crust structures, 192 film frames, six well genealogies, and three archived tomograms. |
| `v0.4.0` | 1 December 2026 | Reanalysis of 1,337 BA3A spectra and three vesicle series, TEP after dialysis and in consumers' RNA, optical versus tomographic imaging at Mink Mountain, and 110 Uwins citation records. |
| `v0.3.0` | 1 December 2026 | Findings for 20 questions, Fig. S3C and the BA3A file inventory, individual gel histories, wall controls, and specimen WF4-1. |
| `v0.2.0` | 1 December 2026 | Links between stages, empirical controls, metadata audit, and the effects of observation intervals. |
| `v0.1.0` | 1 December 2026 | Catalog of 15 cases, four fossil studies, and the first compilable manuscript. |

Use `git diff v0.5.0 v0.6.0 -- life.md` to inspect the English edition. Update the version and date in the manuscript, build it, and tag the corresponding commit for each later release.
