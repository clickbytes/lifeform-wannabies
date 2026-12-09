# Full migration plan for Project LIFE

Status: implementation plan, not an executed migration. All repository content and implementation reports are to be written in English. Prepared on 1 December 2026 against commit `9e08bd10463cbc5bad714b3582d657085e59e5cd`.

## Start here

This plan turns the current manuscript and research scripts into a traceable research compendium. It is designed for agents that need small, explicit assignments. Execute one task packet at a time. Never interpret a task to create a template as permission to claim that the template's evidence has been verified.

Read these documents in order:

1. [Architecture and migration map](architecture.md): exact destination of existing material and the decisions already made.
2. [Record contracts](contracts.md): identifiers, fields, allowed values, examples, and scientific safeguards.
3. [Task packets](tasks.md): dependencies, permitted changes, execution steps, and acceptance conditions.
4. [Verification and handoff](verification.md): commands to implement, failure cases, release gates, and a copyable assignment prompt.

These are instructions for a future implementation. Commands involving `build.py`, `tools/`, `schemas/`, or records do not exist yet unless their creation task has been completed. Do not report them as checks already run.

## Outcome

A reader should be able to follow a consequential sentence in the manuscript to its claim record, source locator, available data, calculation, competing explanation, and current open question. A later agent should be able to revise one finding and identify the dependent cases and manuscript passages.

Full migration means all current content has an explicit destination, all bibliography entries and both historical question sets are accounted for, all existing calculations have reproduction instructions, and the publication can be built and checked from a clean checkout. It does not mean every cited source has been read again or every scientific question has been answered. Those gaps must become explicit records.

## Decisions fixed for implementation

- Continue with Markdown, BibTeX, Pandoc, Python, and Git. Add structured records with YAML front matter. Do not introduce a second publication framework.
- Preserve existing citation keys, published names, scientific units, numbers, historical tags, and original iteration plans.
- Preserve `life.md` as the public entry point. After the split it becomes a tracked, generated document. Its editable sources live in `manuscript/`.
- Keep `analyses/` and `figures/` at their present paths. Record data provenance explicitly.
- Use one shared bibliography, one canonical source record per bibliographic key, and globally unique IDs for cases, claims, questions, decisions, datasets, and analyses.
- Record evidence for persistence, heredity, independent origin, and contemporary origin separately. Do not calculate an overall probability of abiogenesis from them.
- Use the companion repository as a structural reference and comparison source. Its findings require their own provenance before adoption here. A result appearing in both repositories is still one result if it rests on the same primary evidence.
- Keep mechanical migration and scientific correction in separate commits. Establish a faithful first build before changing a scientific statement.
- Do not add a license, DOI, affiliation, additional author, or claim of peer review during migration. Record any desired publication-policy change as a decision requiring the author's choice. (2026-12-09: the author chose to dedicate the project to the public domain, CC0 1.0; see LICENSE and CREDITS.md. This is that decision, recorded here.)

The structural reference is [recurrent-abiogenesis](https://github.com/clickbytes/recurrent-abiogenesis/tree/f5a5cec9507191f10ba36106db30d30857e72716), as inspected during the preceding repository comparison. Adopt its useful separation of records and narrative; implement the smaller contracts defined here.

## Work order

| Stage | Packets | Deliverable | Gate |
| --- | --- | --- | --- |
| Baseline and contracts | M00–M03 | Snapshot, coverage map, schemas, record reader. | Every existing file is accounted for; invalid records fail clearly. |
| Faithful publication | M04–M06 | Section files, assembly, citation rendering, parity report. | Original content, citations, tables, equations, and anchors survive. |
| Three pilots | M07–M11 | Source register, marine microgel, nanobe, and fossil records. | A complete source → claim → case → question path works for each pilot. |
| Full migration | M12–M16 | Remaining cases and claims, all 40 historical questions, data and analysis records. | No unassigned source unit, question, citation, or analysis. |
| Generated navigation | M17–M20 | Tables, indexes, query commands, integration checks, CI. | Generated output is reproducible and stale copies are detected without rewriting them. |
| Review and release | M21–M23 | Honest provenance review, documentation, release report. | Structural checks pass and scientific gaps are explicitly reported. |

Run the tasks sequentially by default. If multiple workers are explicitly assigned later, the coordinator reserves disjoint IDs and files first. Shared files such as the bibliography, manifest, ID ledger, and root README have one writer at a time.

## How to supervise a smaller agent

Give the agent the task ID, baseline commit, permitted files, relevant contract sections, and acceptance conditions. Limit a content assignment to at most five source records, ten claims, five questions, or three case records. These are batch limits, not scientific quotas. Divide a larger task into numbered batches.

Require a handoff after each batch, including files changed, checks run, unresolved evidence, and exact next action. Review the diff before assigning the dependent packet. When the evidence does not fit the contract, record the problem and propose a narrow amendment instead of inventing a grade or silently extending an enum.

## Completion reports

Report two separate outcomes at the end:

- **Structural completion:** migration coverage, references, builds, reproducibility documentation, validation, and release status.
- **Scientific audit coverage:** which sources were read to what depth, which claims were actually compared with them, which calculations were rerun, and what remains inaccessible or unmeasured.

A missing full text can remain an explicit scientific limitation after structural migration. A missing case file, broken citation, unexplained lost paragraph, or falsely closed question prevents structural completion.
