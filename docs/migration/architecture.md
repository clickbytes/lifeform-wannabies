# Architecture and migration map

## Baseline to preserve

Baseline commit: `9e08bd10463cbc5bad714b3582d657085e59e5cd`. The manuscript edition is `0.6.0`; later documentation at the baseline commit does not represent a new scientific edition.

The inspected checkout has 14 tracked files: `README.md`, `RESEARCH_PROGRAM.md`, `CITATION.cff`, `life.md`, `references.bib`, `pandoc.yaml`, `.gitignore`, three analysis scripts, one figure, and three iteration files. There is no existing CodeGraph index or repository validation framework in the inspected tree. Check again at M00 because the checkout may have changed.

Baseline landmarks:

| Item | Observed value | Use |
| --- | --- | --- |
| Manuscript lines | 476 | Navigation only; line endings and later edits can change this. |
| Level-two headings | 12 | Exact first split boundaries below. |
| Markdown tables | 15 | Confirm using Pandoc's parsed document at M00. |
| Citation groups in manuscript | 143 | Preliminary text count; capture parsed citation objects for parity. |
| Distinct manuscript citation keys | 85 | Preserve the complete set in the faithful split. |
| Bibliographic entries | 85 | Capture keys and entry contents, not only the count. |
| Historical plans | 2 × 20 questions | Import both series with their original identities. |
| Analysis entry points | 3 scripts, 5 documented modes | Inventory below. |

Do not treat these counts as expected permanent counts after adding records or new evidence. They are migration checks against the pinned baseline. Compute Git blob hashes and parsed content at M00. Avoid hard-coding working-tree byte hashes across platforms, where CRLF and LF may differ.

## Final layout

```text
README.md                       Reader entry point and verified commands
RESEARCH_PROGRAM.md             Research scope and methodology
CITATION.cff                    Citation metadata
CHANGELOG.md                    Changes by release, with evidence implications
VERSION                         Single current release version after migration
life.md                         Tracked generated manuscript; never edit directly
references.bib                  Canonical bibliography
pandoc.yaml                     Shared publication defaults
build.py                        Validate, assemble, and render entry point
requirements-build.txt          Tested build dependencies
requirements-analysis.txt       Tested optional analysis dependencies
manuscript/
  metadata.yaml                 Title, subtitle, date, language; version from VERSION
  manifest.json                 Ordered section paths and generated-table bindings
  sections/                     Narrative source, split by headings below
cases/                          Object and specimen dossiers
claims/                         Atomic claims and their source comparisons
sources/                        One source audit per BibTeX key
questions/                      Historical identities and live research questions
decisions/                      Dated scientific and structural decisions
data/
  manifest.json                 Dataset records; access, checksums, and availability
  raw/                          Ignored external inputs unless deliberately archived
  derived/                      Ignored calculated outputs unless approved for tracking
analyses/
  README.md                     Reproduction guide, including limits
  records/                      Records for each calculation or analysis mode
  ba3a.py                       Existing script
  vesicles.py                   Existing script
  droplet_film.py                Existing script
figures/                        Current and later published figures
iterations/                     Preserved historical plans and citation export
schemas/                        JSON Schemas for YAML metadata and JSON manifests
templates/                      Non-authoritative record templates
tools/                          Parsing, validation, inventory, query, and rendering
tests/                          Focused contract and migration regression tests
docs/
  migration/                    This plan
  records.md                    Human guide to implemented contracts
  reproducibility.md            Tested build and data acquisition instructions
  status.md                     Generated project state, tracked
migration/
  baseline.json                 Immutable snapshot metadata
  coverage.json                 Source units and destinations
  id-map.json                   Reserved IDs and legacy identity mapping
  handoffs/                     Task reports
  parity-report.json            Migration content comparisons
build/                          Ignored HTML, DOCX, temporary ASTs, and reports
.github/workflows/check.yml     Validation and build workflow
```

Do not create empty directories or misleading placeholder records solely to match the tree. Each directory is created by the packet that supplies its first meaningful contents. Templates live outside record directories so they cannot inflate counts.

## Exact manuscript split

Keep the heading and every paragraph, table, citation, equation, and figure in each range. Line numbers are hints for the pinned baseline only. Select ranges by heading text and verify against the blob.

| Baseline heading | Approximate lines | Destination |
| --- | --- | --- |
| Abstract | 11–20 | `manuscript/sections/01-abstract.md` |
| Research question and scope of inference | 21–28 | `02-question-and-scope.md` |
| Materials and review method | 29–43 | `03-methods.md` |
| What has been observed on Earth? | 44–123 | `04-catalog.md` |
| Could unrecognized forms already be in collections? | 124–167 | `05-fossils.md` |
| How many events could escape observation? | 168–183 | `06-detection-model.md` |
| Which measurements connect the findings? | 184–201 | `07-connections.md` |
| Findings from the 20-question audit | 202–282 | `08-audit-v03.md` |
| New measurements and controls | 283–357 | `09-measurements-v04.md` |
| What persists between rainfall events? | 358–458 | `10-terrestrial-v05.md` |
| Conclusions and material availability | 459–472 | `11-conclusions.md` |
| References | 473–476 | `12-references.md` |

All abbreviated destinations in the table are under `manuscript/sections/`. YAML front matter moves to `manuscript/metadata.yaml`. The introductory version banner becomes a template populated from `VERSION`, initially `0.6.0`. Establish parity before changing it.

Preserve `#new-measurements-and-controls`, `#between-rainfall-events`, and `#refs`. Capture all automatically generated heading identifiers from the original Pandoc AST and compare them after assembly. Build from the repository root so `figures/turbidity-fr.png` continues to resolve. Individual section files are inputs to assembly, not independent publication entry points.

## Other existing files

| Input | Treatment |
| --- | --- |
| `references.bib` | Preserve keys and entries byte-for-byte during mechanical migration. Correct metadata only in separate, sourced changes. |
| `iterations/plan-v0.3.0.md` | Preserve historical prose and numbering. Map question 1 to `Q-V03-01`, through `Q-V03-20`. |
| `iterations/plan-v0.5.0.md` | Preserve historical prose and numbering. Map question 1 to `Q-V05-01`, through `Q-V05-20`. |
| `iterations/uwins-citations-v0.4.0.tsv` | Preserve original titles, rows, header, and source URLs. Treat it as a search export, not 110 independent replications. |
| `figures/turbidity-fr.png` | Preserve original image during migration; link its source analysis. Regenerate only with documented inputs and plotting environment. |
| `README.md` | Update navigation and commands after the corresponding files exist. Preserve historical reproduction information until replacement coverage is checked. |
| `RESEARCH_PROGRAM.md` | Link the implementation plan, then update future-tense statements only when the corresponding gates pass. |
| `CITATION.cff` | Preserve authorship; add synchronized version and release date at release. Validate its format. |
| `pandoc.yaml` | Preserve bibliography, citeproc, table of contents, and fail-on-warning behavior. Extend only for needed output paths. |
| `.gitignore` | Retain `/life.html` compatibility; ignore build outputs, caches, virtual environments, and external data. Never ignore record directories. |

The plans' current links named after an old version resolve to the current `life.md`. A separately reviewed documentation fix may point them to the historical tag. Record that adjustment; do not silently rewrite the historical question wording.

## Case identity map

Reserve `C-001` through `C-015` for the fifteen original catalog rows, in existing order. The source row label is a legacy identity, not proof that every row is one physical specimen.

| ID | Legacy catalog row | Required distinction |
| --- | --- | --- |
| C-001 | Australian nanobes | Separate cores, subsequent cultures, and medical nanobacteria. |
| C-002 | Marine microgels | Distinguish individual gels from population measurements and different studies. |
| C-003 | RNA obelisks | Distinguish sequence class, individual element, and host. |
| C-004 | Organic matter in serpentinites | Separate Sforna's material from contamination controls in other specimens. |
| C-005 | Lost City | Separate environmental setting from a measured pore or compartment. |
| C-006 | Medical nanobacteria | Keep mineral-propagation controls distinct from C-001. |
| C-007 | Borgs | Separate assembled element from inferred host association. |
| C-008 | Mineral biomorphs | Identify preparation and known origin of each control. |
| C-009 | CPR / Patescibacteria | Separate filter passage from an organism's genealogy. |
| C-010 | Nanoarchaeum equitans | Do not generalize every observation to all DPANN. |
| C-011 | Asgard archaeon MK-D1 | Separate culture duration, lag, and doubling time. |
| C-012 | Extracellular vesicles | Separate a biological product from an autonomous lineage. |
| C-013 | Yeast prions | Identify the existing cellular mechanism on which propagation depends. |
| C-014 | Deep biosphere | Separate sediment age, modeled turnover, and observed activity. |
| C-015 | Nuvvuagittuq and Apex comparison | A group record with separate member cases, not a pooled origin verdict. |

Reserve `C-016` for Nuvvuagittuq, `C-017` for Apex, `C-018` for Aspidella, `C-019` for Gunflint/Eosphaera, and `C-020` for the WF4-1 specimen comparison. Verify identifiers against the sources before asserting that records refer to the same physical material. Use C-020 for the fossil pilot because the manuscript already selects WF4-1 for comparison of methods.

Allocate further IDs during coverage mapping for terrestrial springs, biological soil crust, inland microgels, BA3A observations, laboratory vesicle controls, droplet films, and other distinct material discussed in the manuscript. A broad case can contain a study index, but claim locators must still name the actual unit. Do not force every new study into an unrelated original case.

## Existing analyses and inputs

| Analysis ID | Command after data acquisition | Units and caution |
| --- | --- | --- |
| A-001 | `python analyses/ba3a.py data/raw/ba3a/Raman_spectra_tidy.csv` | Spectral records and condition labels; activity does not establish division. |
| A-002 | `python analyses/vesicles.py data/raw/vesicles` | Selected and control populations in wells, not pedigrees of individual vesicles. |
| A-003 | `python analyses/vesicles.py data/raw/vesicles --founders` | Founding well families across transfer rounds. |
| A-004 | `python analyses/vesicles.py data/raw/vesicles --figure build/turbidity-fr.png` | Reproduces the quantitative output and adds the figure. |
| A-005 | `python analyses/droplet_film.py data/raw/droplets/41557_2021_830_MOESM3_ESM.avi` | Sampling offsets within one movie, not independent natural trials. |

Also create explicit calculation records for the two DOC-derived concentration bounds, soil-crust distance changes, and tomography header conversion. They are currently described in prose; classify them as manual calculations until a reproducible extraction or script exists.

Current external input families are BioStudies S-MBRS23, Dryad version 422652 (`FR1_log.xlsx`, `FR2_log.xlsx`, `FR3_log.xlsx`), the supplementary AVI named above, and Zenodo deposit 58161. Preserve URLs and checksums already documented; recompute checksums for bytes actually retrieved. Unretrieved data must have a null local hash, with an explicit reason.

## Build ownership and outputs

`manuscript/sections/` owns narrative text. Records own their status, evidence links, and structured fields. `references.bib` owns bibliographic metadata. The manifest owns section order. `VERSION` owns the current version string. No script may infer a scientific grade from the shape of the prose.

`python build.py` validates, assembles, updates tracked generated files, and renders HTML to `build/life.html`. `python build.py --check` validates and compares expected generated content in memory or a temporary directory, exits nonzero on stale files, and never modifies tracked files. `--format docx` is an optional additional renderer. Browser print can remain the PDF route.

Use deterministic ordering and UTF-8. Do not embed build timestamps or absolute local paths in generated tracked outputs. Generated files receive a short header naming the owning sources and rebuild command after initial parity is established. Tests compare that known header separately from scientific content.
