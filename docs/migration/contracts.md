# Record contracts for implementation

## Parsing and common rules

Use UTF-8 Markdown with one YAML front-matter block at the start of each record. The body is ordinary Markdown. Use `PyYAML.safe_load` through a loader that explicitly rejects duplicate mapping keys; do not use unsafe YAML object constructors. Validate metadata with JSON Schema. Keep human-facing error messages in `path: field: problem` form.

M02 must implement schemas and templates from this contract before bulk records are written. Use JSON Schema draft 2020-12 and reject unknown fields with `additionalProperties: false` at each defined object level. Permit JSON-compatible values only. Quote ISO dates in YAML. Empty arrays are allowed where explicitly stated; `null` means unknown, not zero or false. Do not fill missing scientific values with plausible guesses.

Every record requires `schema_version: 1`, `kind`, `id`, `title`, `introduced_in`, `origin`, and `review_state`. `introduced_in` is the migration task ID until a release assigns it a release version. `review_state` is `imported`, `checked_against_legacy`, or `audited_against_source`. Checking legacy text does not count as a source audit. An audited claim can still be contradicted by its source.

`origin` is an array of provenance objects. Each has `repository` (URL), `commit` (full immutable hash), `path`, and `locator` (heading, question, table row, or figure label). Optional `line_start` and `line_end` are integers providing navigation. Each referenced path must exist at that commit. For new work, use the already committed question or plan that prompted it as origin; link the new handoff or decision in the body. Do not invent a future commit hash or cite an uncommitted file at an earlier commit. Source evidence and record-creation provenance are separate fields.

Dates describe actions actually performed. A historical manuscript date is not a new reading date. Each scientific change must leave a decision or handoff entry with the old assessment, new assessment, reason, and affected records. Git preserves exact wording; do not overwrite historical tags.

## IDs and filenames

| Kind | Pattern | File or location |
| --- | --- | --- |
| Source | `SRC-<existing-bib-key>` | `sources/<existing-bib-key>.md` |
| Case | `C-001` and increasing three-digit numbers | `cases/C-001-nanobes.md` |
| Claim | `CL-0001` and increasing four-digit numbers | `claims/CL-0001.md` |
| Historical question | `Q-V03-01` … `Q-V03-20`, `Q-V05-01` … `Q-V05-20` | `questions/<id>.md` |
| New question | `Q-0001` and increasing four-digit numbers | `questions/<id>.md` |
| Decision | `D-0001` and increasing four-digit numbers | `decisions/<id>.md` |
| Dataset | `DATA-001` and increasing three-digit numbers | Entry in `data/manifest.json` |
| Analysis | `A-001` and increasing three-digit numbers | `analyses/records/<id>.md` |

Never reuse a withdrawn ID. Maintain `migration/id-map.json` with `schema_version` and a `records` array containing `id`, `kind`, `path`, `legacy_identity`, `reserved_by`, and `state` (`reserved`, `created`, `withdrawn`). Only the coordinator writes reservations when multiple agents are assigned. A reserved ID may have no file during work; a release requires each reservation to be created or explicitly withdrawn. Foreign keys to withdrawn or merely reserved records fail release validation.

Do not silently merge similarly named objects, rename bibliographic keys, or merge publications solely because their titles are similar. Record aliases and possible relationships until provenance establishes identity.

## Source record

Required additional fields:

- `bib_key`: one exact key in `references.bib`.
- `source_type`: `primary_paper`, `review`, `dataset`, `conference_abstract`, `announcement`, `repository`, or `other`.
- `url`: canonical public URL or `null` pending resolution.
- `availability`: `not_checked`, `accessible`, `partly_accessible`, or `unavailable`.
- `read_depth`: `legacy_only`, `metadata`, `abstract`, `selected_sections`, or `full_text`. Supplements and data have separate coverage below.
- `reading_log`: array of `{date, reader, component, extent, locator, outcome}`. `reader` identifies an actual human or agent task. `component` is `metadata`, `abstract`, `main_text`, `supplement`, or `data`. `extent` is `partial` or `complete`. `outcome` states the action and limitation. An empty array is allowed for imported entries.
- `linked_data`: dataset IDs, possibly empty.
- `identity_notes`: string, possibly empty, describing unresolved versions, duplicates, corrections, or retractions when known.

Body headings: `Bibliographic identity`, `Material inspected`, `Extracted observations`, `Limitations`, `Next verification`. Avoid copying a full paper into the record. Prefer paraphrase with locators and short quotations only where necessary.

Example of an honest initial import, **not an audited source record**:

```yaml
---
schema_version: 1
kind: source
id: SRC-chin
title: "Marine polymer gel assembly: source audit"
introduced_in: M07
origin:
  - repository: "https://github.com/clickbytes/lifeform-wannabies"
    commit: "9e08bd10463cbc5bad714b3582d657085e59e5cd"
    path: references.bib
    locator: "BibTeX key chin"
review_state: imported
bib_key: chin
source_type: primary_paper
url: "https://doi.org/10.1038/35345"
availability: not_checked
read_depth: legacy_only
reading_log: []
linked_data: []
identity_notes: ""
---
```

`read_depth: full_text` requires a reading-log entry for complete main text. It never means that every supplement, dataset, or claim was checked. The source validator must not infer claim support from reading depth.

## Claim record

Required additional fields:

- `statement`: one substantive claim, preserving the original meaning. Keep observation, inference, and proposed experiment in distinct claims if they assert different things.
- `claim_type`: `reported_observation`, `reanalysis_result`, `calculation`, `interpretation`, `hypothesis`, or `method_requirement`.
- `case_ids`: case IDs, possibly empty for a general method claim.
- `evaluation`: `unassessed`, `supported_in_scope`, `partly_supported`, `contradicted`, `unresolved`, or `superseded`.
- `source_checks`: array of objects with `bib_key`, `locator`, `comparison`, `checked_on`, and `notes`. `comparison` is `not_compared`, `found`, `found_in_part`, `differs`, or `not_found_in_inspected_material`. A new import uses `not_compared`, `checked_on: null`, and a null locator if the exact location has not been recovered.
- `analysis_ids`: array, possibly empty.
- `observation_unit`: string or `null`; e.g. a well, spectrum, specimen field, or model compartment.
- `environment`: `natural`, `field_manipulation`, `laboratory`, `simulation`, `fossil`, `mixed`, or `not_applicable`.
- `related_claims`: array of `{id, relation, reason}`; relation is `supports`, `challenges`, `depends_on`, or `same_primary_evidence`.
- `manuscript_locations`: section paths and anchor/paragraph locators, as `{path, locator}` objects.
- `superseded_by`: claim ID or `null`.

Body headings: `Statement in context`, `What was measured`, `Source comparison`, `Alternative explanations`, `Relevance to the hypothesis`, `Missing measurement`. For numerical claims, the measured section records value, units, numerator, denominator, uncertainty, time interval, and any threshold. Write `not reported in inspected material` for unknowns.

Rules:

1. Copying a sentence creates `evaluation: unassessed`; it cannot produce `supported_in_scope` by itself.
2. A supported observation needs at least one dated source comparison with a locator or a documented rerun of an analysis. An interpretation must identify the observations and assumptions it relies on.
3. `not_found_in_inspected_material` means exactly that. It is not a universal proof that the property does not exist.
4. A question proposed in a paper is not a measured result. A figure caption describing a model is not a natural observation.
5. Claims sharing a dataset must identify that relationship. A count of claims is not a count of independent experiments.
6. Updating a claim's scientific status requires a handoff or decision entry. A parser can check fields, but a reviewer must judge whether the source supports the statement.

An imported claim about spontaneous gel assembly can point to `SRC-chin` through `bib_key: chin`, with `comparison: not_compared`. Do not invent a figure number from the title or abstract.

## Case record

Required additional fields:

- `case_type`: `object_class`, `specimen`, `study_system`, or `comparison_group`.
- `aliases`: strings, possibly empty.
- `legacy_catalog_rows`: integers, possibly empty; original row 15 can map to a comparison group plus separate member cases.
- `setting`: descriptive string.
- `material_ids`: known specimen, sample, accession, or experiment identifiers, possibly empty.
- `member_case_ids`: case IDs, empty except for a group or a broad record with explicit members.
- `claim_ids`, `source_keys`, `question_ids`: arrays of IDs or keys, possibly empty during import.
- `assessment`: object with exactly `persistence`, `heredity`, `independent_origin`, and `contemporary_origin`. Each axis has `state`, `claim_ids`, and `reason`.

Allowed axis states: `unassessed`, `not_measured_in_reviewed_material`, `reported_support`, `reported_counterevidence`, `mixed`, `not_applicable`. These are scoped assessments, not numerical levels or probabilities. `reported_support` must identify a supported claim that actually addresses that axis. Use the reason to state the scope and remaining alternatives. A group cannot inherit positive status just because one member has it; each assessed member must be identifiable.

Body headings: `Identity and boundaries`, `Sampling and preparation`, `Observational history`, `Competing explanations`, `Four evidence axes`, `Most useful next test`, `Current assessment`. The next test states predicted outcomes under at least two explanations, the required controls, and an outcome that would reduce support for the working hypothesis.

Example of initial assessment metadata:

```yaml
assessment:
  persistence:
    state: unassessed
    claim_ids: []
    reason: "Legacy material has been located but not independently reassessed."
  heredity:
    state: unassessed
    claim_ids: []
    reason: "No new source comparison has been completed in this migration."
  independent_origin:
    state: unassessed
    claim_ids: []
    reason: "No new source comparison has been completed in this migration."
  contemporary_origin:
    state: unassessed
    claim_ids: []
    reason: "No new source comparison has been completed in this migration."
```

The legacy manuscript can state that no measurement was found while the new record is still unassessed. Preserve that legacy statement in the body with its provenance. Change the structured assessment only after a scoped audit.

## Question record

Required additional fields:

- `question`: full question wording, preserving historical wording for historical IDs.
- `series`: `v0.3.0`, `v0.5.0`, or `new`.
- `legacy_number`: integer 1–20 for historical records, otherwise `null`.
- `status`: `untriaged`, `open`, `in_progress`, `blocked`, `answered`, or `superseded`.
- `case_ids`, `claim_ids`, `source_keys`: arrays, possibly empty.
- `depends_on`: question IDs that must be resolved first; no self-dependency or cycle.
- `needs`: any of `literature`, `raw_data`, `analysis`, `specimen`, `laboratory`, `decision`, `external_response`.
- `closure_criteria`: nonempty list of observable deliverables. An unsuccessful search can close a bounded source-availability question; it cannot establish a scientific absence.
- `next_action`: concrete string; cannot be blank for open or blocked work.
- `blocker`: string required when blocked, otherwise `null`.
- `answer_claim_ids`: claim IDs required for `answered`, otherwise possibly empty.
- `superseded_by`: question ID required for `superseded`, otherwise `null`.

Body headings: `Original scope`, `Existing answer locations`, `What would close the question`, `Work completed`, `Next action`, `Limits of an answer`.

Import every historical question as `untriaged`. Link the corresponding answer paragraphs in the manuscript. A second pass may mark it answered only if the stated closure criteria are satisfied. If wording needs narrowing, create a new question, link it, and retain the original. Do not mechanically infer status from the presence of a paragraph beginning with the question number.

Store only `depends_on` as the authoritative dependency direction. Generate the inverse list of questions unblocked by an answer. Historical textual dependencies can be recorded in the body until their necessity is checked; do not automatically turn every conceptual relationship into a blocking edge.

## Decision record

Additional required fields: `date` (ISO date), `status` (`proposed`, `accepted`, `superseded`), `decision_type` (`structure`, `definition`, `assessment`, `scope`, `publication`), `affected_ids` (array), `supersedes` (decision IDs), and `superseded_by` (decision ID or null).

Body headings: `Problem`, `Decision`, `Reason and evidence`, `Consequences`, `Reversal condition`. Accepted decisions require a named basis of authorization or documented scientific reasoning. A scientific decision identifies the old and new assessment. Validate reciprocal supersession links and reject cycles.

## Dataset manifest

Use JSON with `schema_version: 1` and `datasets: []`. Each entry requires:

```json
{
  "id": "DATA-001",
  "title": "BA3A Raman spectra input",
  "source_keys": ["kashyap"],
  "accession": "S-MBRS23",
  "url": "https://www.ebi.ac.uk/biostudies/studies/S-MBRS23",
  "version": null,
  "retrieved_on": null,
  "files": [
    {
      "path": "data/raw/ba3a/Raman_spectra_tidy.csv",
      "sha256": null,
      "bytes": null,
      "availability": "not_retrieved"
    }
  ],
  "redistribution_status": "not_assessed",
  "notes": "Import the previously documented checksum separately, then verify retrieved bytes before marking available."
}
```

The exact field contract for a file also permits `expected_sha256` (string or null), preserving a checksum already documented without pretending that current bytes were retrieved. Required `sha256` describes bytes actually verified now. `availability` is `not_retrieved`, `available_local`, `unavailable`, or `metadata_only`. `redistribution_status` is `not_assessed`, `permitted`, or `external_only`; document the basis if permitted. Never commit large source files automatically.

An available local file requires a matching SHA-256 and byte count. Missing external input must be distinguished from an analysis failure. Offline structural checks validate metadata; reproduction checks additionally require the bytes.

## Analysis record

Required additional fields: `script` (repository path or null for a manual calculation), `mode`, `command` (argument array, no shell interpolation), `dataset_ids`, `claim_ids`, `dependencies`, `observational_unit`, `expected_results`, `reproduction_status`, `last_run`, and `limitations`.

`expected_results` is an array of `{name, value, units, tolerance, source_locator}`. Values may be numbers, strings, or numeric arrays. `tolerance` is an absolute numeric tolerance or null for exact nonnumeric comparisons. Specify tolerances from rounding or numerical method, not after inspecting a failing rerun. Populate values by reviewing the existing output and manuscript before rerunning.

`reproduction_status` is `not_run`, `reproduced`, `partial`, `blocked_input`, or `failed`. `last_run` is null or `{date, environment, exit_code, report_path}`. Only a recorded execution can establish reproduced status. `script: null` requires a body showing inputs, units, formula, and an independently checkable worked example.

Body headings: `Purpose`, `Inputs and provenance`, `How to run`, `Expected outputs`, `Observed rerun`, `Interpretation limits`. Capture environment versions. Use separate records for the five modes in the architecture map even when they share one script.

## Coverage and manuscript manifest

`migration/coverage.json` has `schema_version`, `baseline_commit`, and `units`. Each unit requires `id` (`U-0001` etc.), `source_path`, `locator`, `content_sha256`, `unit_type`, `destinations`, and `disposition`. `unit_type` is `paragraph`, `table`, `equation`, `figure`, `question`, `metadata`, or `other`. `disposition` is `pending`, `retained`, `extracted_and_retained`, or `superseded_with_decision`. A disposition other than pending requires a destination path, and supersession requires a decision ID. Count prose units and table content, not only headings.

Hash canonical UTF-8 unit content with LF line endings and no other whitespace normalization. Preserve the exact baseline raw content separately through Git. A new interpretation must not overwrite the baseline unit hash.

`manuscript/manifest.json` requires `schema_version`, `metadata`, `sections` (ordered unique paths), and `generated_blocks` (initially empty). Each later generated block has `id`, `section`, `marker`, `renderer`, and `record_ids`. Only known renderer names are allowed; never execute arbitrary code from a manifest. A marker must occur exactly once and a generated block must have a nonempty explicit record selection.

## Minimum semantic validation

Implement these after structural schemas:

- Global uniqueness, record type, filename/ID agreement, foreign-key existence, and bibliography membership.
- Claimed source audits have dated, scoped reading records; imported prose cannot silently elevate review state.
- Positive case-axis assessments cite applicable supported claims; a case cannot treat a laboratory result as its own natural observation without an explicit explanation and review.
- Answered and superseded questions meet their field requirements; dependency and supersession graphs are acyclic.
- Analysis claims name their data and execution status; an unrun analysis cannot be counted as reproduced.
- Source-to-claim comparisons remain distinct from source reading depth.
- All baseline units and historical questions have destinations, including withdrawn interpretations.
- Generated summaries count statuses from records and label missing assessments honestly.

These are consistency checks. They do not prove that the interpretation of a source is scientifically correct. M21 requires a human-readable audit sample specifically for that reason.
