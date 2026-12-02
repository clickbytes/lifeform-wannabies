# Research programme and repository structure

Implementation instructions are in the [full migration plan](docs/migration/README.md), including the exact section map, record schemas, 24 task packets, and acceptance checks. The plan describes future work; its proposed commands and records are not yet implemented.

## Purpose and relationship to the companion repository

Project LIFE asks whether contemporary natural environments produce new systems with heritable organization, and whether such systems could be missed, transient, or recognized only through preserved structures. The current [manuscript](life.md) is a versioned synthesis and remains the citable account of what this repository actually supports.

[Recurrent Abiogenesis on Earth](https://github.com/clickbytes/recurrent-abiogenesis) is a broader research compendium on the same hypothesis. Its separate claims, entities, questions, source records, decisions, and generated paper provide a useful organizational model. This repository should develop a complementary, **case-led audit** of natural objects, ancient structures, and the methods that detect them. A finding already assessed in the companion repository should be linked and compared, not silently copied or counted as independent confirmation. Conflicts between the two repositories should be documented with the exact source, version, and reason for disagreement.

The proposed structure below is a target for gradual migration, not a claim that the corresponding evidence has already been audited. Existing text and version tags remain the record of earlier interpretations.

## The argument each case must carry

Keep these four propositions separate for every object:

1. **Persistence:** organization or function survives material turnover under measured conditions.
2. **Heredity:** descendants retain a specific parental difference across at least one further generation, beyond a shape imposed by the environment.
3. **Independent origin:** the hereditary mechanism did not descend from an already competent biological lineage.
4. **Contemporary origin:** the establishment of that mechanism occurred during the observed interval, rather than before sampling.

A result at one level does not establish a later level. Record both positive and negative evidence, and distinguish an unmeasured property from a measured absence.

## Target structure

| Location | Role | First migration step |
| --- | --- | --- |
| `life.md` | Versioned synthesis, interpretations, limitations, and explicit conclusions. | Keep as the current manuscript while case records are built. |
| `references.bib` and future `sources/` | Bibliographic identity and source-level audit. | Record the exact paper, supplement, figure, dataset, access date, and how much was read. |
| Future `cases/` | One file per natural object or fossil candidate. | Start with marine microgels, nanobes, and one fossil case. |
| Future `claims/` | Atomic, testable statements and their evidentiary status. | Extract consequential claims from the three pilot cases. |
| Future `questions/` | Open questions with closure criteria, dependencies, and owner of the next action. | Convert the next 20-question iteration into individual records. |
| Future `decisions/` | Dated changes in definitions, scope, grades, and interpretation. | Record the first migration decision and any later revisions. |
| `analyses/` and `figures/` | Reproducible calculations and their outputs. | Add input provenance and expected outputs for existing scripts. |
| `iterations/` | Historical plans and audit snapshots. | Preserve them as dated snapshots; link their questions to live records. |

Avoid moving the full manuscript into many files before the record format has passed a pilot audit. A split can otherwise reproduce the same assertion in several places without a way to detect disagreement.

## Minimum case record

Each case should answer the following in a stable Markdown template:

- **Identity:** name, aliases, environment, material, and specimen or dataset identifiers.
- **Primary observation:** exactly what was measured, with the method, spatial and temporal resolution, and source location.
- **Source provenance:** sampling, transport, preparation, controls, raw data, supplements, accessions, and whether the full text or only the abstract was checked.
- **Observed history:** the same object's states through time, if available; otherwise state that the data are cross-sectional.
- **Four evidence levels:** direct observation, indirect inference, negative test, or no measurement for persistence, heredity, independence, and timing.
- **Alternative explanations:** known life, biological products, contamination, mineral growth, physical self-organization, transport, and pre-existing undetected lineages where relevant.
- **Discriminating test:** predicted results under the working hypothesis and at least one competing explanation, including a result that would lower confidence in the hypothesis.
- **Assessment:** current conclusion, uncertainty, source keys, and date of review.

An observation is not promoted because it is unusual, difficult to culture, small, or absent from a database. Any grade must describe what the evidence discriminates between, not the object's visual similarity to life.

## Source and claim rules

Use the bibliographic key in `references.bib` as the stable link to a publication. Keep the published title and author spelling. A claim record should point to a precise page, figure, table, supplement, or data field; it should state whether the source was read in full. An abstract-only audit must remain visibly abstract-only. Quote sparingly and preserve the original measurement units, denominators, controls, and uncertainty.

When a claim changes, retain the prior wording in version history or a decision record, identify the new evidence, and state whether it moved the interpretation toward, away from, or neither toward nor away from contemporary independent origin. Do not equate repeated reporting of the same original observation with independent replication.

## Proposed first three case pilots

1. **Marine microgels.** Track individual-object identity, material turnover, function before and after turnover, and whether daughter structures inherit a parent-specific difference. Separate the gel's chemistry from the behavior of colonizing cells.
2. **Australian sandstone nanobes.** Reconstruct the original sample path, the claimed staining and growth observations, later work on the same material, and contamination or mineral alternatives. Mark any inaccessible primary material explicitly.
3. **One disputed early fossil structure.** Choose a specimen with archived images or physical material. Record the rock's age separately from the structure's biological interpretation and test whether the same spatial field supports the competing explanations.

For each pilot, begin with a source inventory before writing a verdict. The first deliverable is a one-page case record with a source-to-claim map, missing measurements, and a single next test or reanalysis.

## Questions that should drive the next iteration

Prioritize questions whose answers change what the project can infer:

- Can one natural object be followed through material replacement while its function is measured?
- Can an object-specific difference be transmitted through two descendant steps in a controlled environment?
- What observation rules out formation from products of an existing organism?
- What observation rules out arrival or activation of a previously present lineage?
- Which historical candidate has original samples or raw data available for a fresh test?
- Which fossil interpretation can be tested on the same specimen and coordinates under biological and abiotic models?
- For a stated search volume and interval, what fraction of qualifying events would the preparation and detection pipeline retain?

The event definition, exposure, survival, and detection probability must be specified before a null result can bound an origination rate. An upper bound from first detection alone includes immigration, activation, and detection-floor effects unless those mechanisms are measured separately.

The [two-transfer analysis](life.md#transfer-conditions) does not close the descendant-step question. It measures predictive association for well populations, not the fate or material history of a natural object. Measuring the amount and composition transferred remains an open way to distinguish predictive carryover from other explanations.

The [microgel evidence audit](life.md#natural-microgel-history) leaves the first question open. A record of free-gel appearance would need a calibrated pre-appearance volume and reliable identity through later frames before it could be used to address material replacement. The provenance and complete recording for Bar-Zeev Movie S1 remain worth recovering, but attachment or passage through the field is not an onset observation.

## Validation and release criteria

The existing Pandoc build remains the publication path. Before each release, check that every citation key resolves, local links and figure paths exist, analysis inputs and outputs are documented, numerical claims match the cited data, and the manuscript's conclusion agrees with the current case records. Tag the release and cite the tag. A later structured build should generate case tables and question indexes from records rather than maintaining their counts by hand.

The immediate next release should introduce the three pilot records and a small validator for their required fields and citation keys. It should not claim a new origin unless the four evidence levels above are separately supported.
