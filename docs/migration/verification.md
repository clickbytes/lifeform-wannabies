# Verification, failure handling, and agent handoff

## Validation modes during migration

Early packets cannot satisfy gates for files that later packets have not created. Make this explicit in the implementation:

- `python build.py --check --migration` validates all existing records and publication inputs, checks faithful assembly, and reports incomplete reservations and coverage as outstanding work. It must still fail on malformed records, broken references between created records, invalid citations, or stale generated output. It does not certify full migration.
- `python build.py --migration` performs the corresponding staged validation and writes assembled outputs. Use this explicitly for builds before the full inventory is ready. Both migration commands must prominently report that the migration remains incomplete.
- `python build.py --check` is the release check. It requires the complete inventory, zero pending coverage, valid reservations, all required generated output, and complete reproduction documentation. It can pass with honestly documented scientific uncertainty or unavailable external data.
- `python tools/check.py --reproduce` additionally attempts analyses whose inputs are available. Report missing inputs separately. A failed available-data calculation must not be hidden as a skip. The report lists each mode as reproduced, partial, blocked, or failed.

Implement the migration mode in M04 and extend it as record validation is added. Use it through M18. Full release mode is mandatory from M19 onward and in CI. Do not silently downgrade a failing release check to migration mode.

## Command contract

These commands are targets to implement and test, not commands currently available at the planning baseline:

```sh
python -m pip install -r requirements-build.txt
python build.py --migration
python build.py --check --migration
python build.py
python build.py --check
python build.py --format docx
python -m unittest discover -s tests
python tools/query.py status
python tools/query.py show C-002
python tools/query.py cites chin
python tools/query.py blocked
python tools/query.py orphans
python tools/check.py --reproduce
```

The implementation must document the tested Python and Pandoc versions. The current vesicle script uses `statistics.correlation`, so the analysis environment requires Python 3.10 or later. Select one supported version for the tested environment rather than promising every possible version works.

Build outputs go under `build/` except explicitly tracked generated Markdown. A read-only check must never repair a tracked file. An ordinary build may update generated files only after successful validation. Run commands from the repository root or resolve that root in the entry point.

## Acceptance matrix

| Concern | Check | Pass condition | Limit of the check |
| --- | --- | --- | --- |
| Faithful migration | Compare pinned baseline, canonical source units, and Pandoc AST. | No unexplained lost or changed content. | Does not establish that the old science was correct. |
| Bibliography | Parse BibTeX through Pandoc and compare keys and entries. | Original 85 keys and contents preserved until separately justified changes. | A well-formed reference may still be an inadequate source. |
| Citations | Parse actual manuscript/record citations and metadata source keys. | Every cited key resolves; original citation sequence survives initial split. | Citation existence is not support. |
| Record format | Schema validation with duplicate-key rejection. | Required fields, enums, dates, and types are valid. | A valid field may contain a wrong interpretation. |
| Identity graph | Global IDs, filename agreement, links, dependency cycles. | Every active link resolves to the intended type. | Identical names do not prove physical identity. |
| Historical questions | Compare number, wording, explanation, and citations with both plans. | All 20 questions in each series are recoverable. | Answer quality requires separate review. |
| Source audit depth | Compare structured states to reading logs. | Scope and dates are internally consistent. | Full-text access is not a full replication. |
| Assessments | Check evidence links and review positive axes manually. | Every assessed axis has a scoped reason and relevant claims. | Automated checks cannot adjudicate independent origin. |
| Reproduction | Verify exact inputs, commands, environment, results, tolerances. | Available modes match declared expectations or expose a discrepancy. | One input dataset does not establish a general natural mechanism. |
| Data availability | Check manifest and local hashes when bytes exist. | Unknown, external-only, available, and failed retrieval are distinct. | Metadata-only availability is not raw-data availability. |
| Generated output | Regenerate in memory/temp and compare. | No stale tracked content; deterministic order. | Matching outputs can reproduce a bad assumption. |
| Reader links | `python tools/consistency.py` resolves local paths and fragments. | README, section navigation, images, and reference anchors work. | Do not fail an offline build because a publisher is temporarily down. |
| Build portability | Clean Windows build and Linux CI. | No private path, hidden package, or local-only executable dependency. | Optional external analyses may remain blocked on data. |
| Publication | Version, citation metadata, changelog, tag, remote refs. | The reported release corresponds to the verified commit. | A release is not peer review. |

## Deliberate failure cases

Use temporary fixture copies. Never corrupt a user's working file and rely on cleanup to restore it. Each test must assert the diagnostic category as well as a nonzero outcome.

1. Delete an original paragraph from one split section: parity or coverage comparison must fail and identify the missing unit.
2. Change a table value or a mathematical exponent while preserving counts: content comparison must fail. Counting rows alone is insufficient.
3. Replace one valid citation key with a nonexistent key: the citation check must fail. Implemented as `cite-unknown` in `tools/consistency.py`, outside the manuscript build.
4. Duplicate a YAML key: parsing must fail before schema validation can silently accept the later value.
5. Give two records the same ID: graph validation must fail with both paths.
6. Link a case to an absent claim: foreign-key validation must fail. A reserved ID is not a created record.
7. Mark a historical question answered with no answer claims: state validation must fail.
8. Add a cycle to question dependencies or decision supersession: graph validation must name the cycle.
9. Mark a source full_text with an empty reading log: provenance validation must fail.
10. Set a case axis to reported_support with no supporting claim IDs: assessment validation must fail.
11. Mark an analysis reproduced with no execution record: reproduction-state validation must fail.
12. Alter one byte in a registered available input: checksum verification must fail.
13. Delete an external input intentionally: reproduction must report blocked_input, while a properly documented offline structural check can pass.
14. Change a canonical record without rebuilding tracked summaries: --check must fail as stale and leave all tracked bytes unchanged.
15. Cause Pandoc to fail: build must exit unsuccessfully without replacing the existing tracked manuscript with partial output.
16. Insert a local link to an absent image or nonexistent section fragment: link validation must fail. Implemented as `link-missing` and `anchor-missing` in `tools/consistency.py`.
17. Remove one of the forty historical question records: full coverage must fail even if the remaining graph is internally valid.
18. Run the same build twice: tracked generated bytes must be identical and no machine path or current timestamp may appear.
19. Leave one reservation unexplained: release mode must fail; migration mode must report the outstanding item visibly.
20. Keep a valid unresolved claim with null locator and not_compared status: structural checks must pass. Honest missing evidence is allowed.

Test semantic rules where they prevent a known error, not every incidental implementation detail. Once relevant tests and gates pass, do not expand testing without a concrete remaining risk.

## Human review questions

Before approving a content batch, inspect the source and record together:

- Is the observation attached to the same specimen, compartment, well, sample, or dataset as the claimed inference?
- Does the record preserve units, denominator, timing, detection threshold, and the original source's qualification?
- Does the word natural refer to a field observation, a natural material used in a laboratory, or the authors' extrapolation?
- Is a reported division also shown to transmit a variable trait, or has that extra conclusion been inserted?
- Does the source establish material replacement in the same object, or only assembly of another similar object?
- Does the fossil's date apply to its host rock, mineral alteration, or a proposed biological structure?
- Could an appearance be immigration, activation, growth through the detection threshold, or a preparation artifact?
- Are two cited papers describing independent observations or repeating the same primary evidence?
- Does an unsuccessful search state its search terms, scope, date, and access limitations?
- Are newly proposed experiments visibly proposals with possible outcomes, rather than discoveries?

## Failure handling

| Situation | Required action | Work that can continue |
| --- | --- | --- |
| Primary source unavailable | Record exact missing component, attempted location, access date, and bounded next action. | Mechanical extraction, bibliography, and unresolved case records. |
| Dataset checksum mismatch | Preserve both reported and retrieved identity information; investigate version and corruption. | Other independent analyses and data metadata work. |
| Numeric output differs | Record expected and observed result, units, environment, and input hash; open a discrepancy question. | Unrelated records; no claim of reproduction for that result. |
| Unclear object identity | Keep separate records or an unresolved relationship; request specimen/accession evidence. | Source inventory and clearly identified observations. |
| Schema cannot express evidence | Write a concrete example and propose one narrow schema change. | Other records already fitting the contract. |
| Shared file changes unexpectedly | Stop editing that file, inspect and coordinate the overlap, preserve both parties' work. | Disjoint files if authorized. |
| Git identity guard MISMATCH | Stop before committing or authenticated writes and report the mismatch. | Read-only review and permitted local edits. |
| Partial or failed CI | Report the actual job result and fix the identified issue. | No assertion of a successful published gate. |

Do not use a lack of new evidence to raise confidence in contemporary abiogenesis. Do not use a missing source as a reason to erase the historical claim. Preserve it as inherited and unresolved until assessed.

## Copyable assignment for one agent

```text
Task: <Mxx and batch number>
Repository: <local path>
Starting commit: <full hash>
Read first:
  - Applicable AGENTS.md / RTK instructions
  - docs/migration/README.md
  - Relevant architecture and contract sections
  - Exact packet in docs/migration/tasks.md
  - Previous task handoff

Allowed outputs: <explicit paths or reserved ID range>
Shared-file writer: <name/task, or none>
Required inputs: <source paths, pinned blobs, URLs if a source audit is assigned>
Acceptance conditions: <copy the packet's concrete conditions>
Checks to run: <commands that now exist at this stage>

Execute this packet only. Use English for repository content.
Do not silently expand scope or revise scientific claims during mechanical work.
Preserve existing unrelated changes. Use only actual reading and execution results
to populate audit dates, source comparison states, and reproduction outcomes.
If evidence is missing, record the exact gap and continue independent assigned work.
Do not create a commit or publish unless the coordinator assigns that action and
the required repository identity check passes under the current authorization.

Finish by writing migration/handoffs/<task-and-batch>.md using the handoff template.
Report complete, partial, or blocked against the actual acceptance conditions.
```

The coordinator retains responsibility for shared files, cumulative coverage, scientific changes crossing multiple cases, and release decisions. Parallel worker assignments require explicit authorization; this plan itself does not spawn workers.

## Handoff template

```markdown
# <Task ID and title>

Status: complete | partial | blocked
Starting commit: <hash>
Ending commit: <hash, or uncommitted>

## Scope completed

<Concrete deliverables and their paths.>

## Files and IDs

<Created/modified files, reserved IDs consumed, and shared files touched.>

## Evidence provenance

<Which primary materials were actually read and to what depth.
State "mechanical migration only" if none were re-audited.>

## Verification

<Exact commands, exit outcomes, relevant result comparisons, and report paths.
List checks not run and why.>

## Scientific changes

<Old wording or assessment, new wording or assessment, source and reason.
State "none" for a mechanical packet.>

## Unresolved items

<Missing inputs, uncertainties, failed checks, and affected downstream tasks.>

## Next executable action

<One concrete next step with file/record/input names.>
```

## Final report checklist

The final report must give the baseline and release commits, manuscript version, all coverage counts, source reading-depth distribution, claim-comparison distribution, number of each question status, case-axis distribution, analysis reproduction outcomes, remaining unavailable data, and CI/build results. Generate counts from records. Do not copy stale numbers from this plan into the final report.

Include the path to the migration parity report and a list of scientific corrections made after faithful migration. State whether publication was performed and verify the corresponding remote refs. End with the highest-value unresolved research action supported by the completed audit.
