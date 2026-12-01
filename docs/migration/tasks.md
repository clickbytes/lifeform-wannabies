# Executable migration packets

## Execution protocol

This document assigns work; it does not report completed work. Mark completion only in `migration/handoffs/` after running the acceptance checks. Use [the contracts](contracts.md) and [verification guide](verification.md) as normative references.

For every packet: inspect the working tree; read the previous handoff; record the starting commit; change only the listed outputs and explicitly required shared files; run the specified checks; inspect the diff; write a handoff. If unrelated edits appear, preserve them and report the overlap. Do not reset the working tree or replace another worker's output.

Commands below are the intended portable commands. In the current user's environment, prefix shell commands with `rtk` or `rtk proxy` as required by the supplied RTK instructions. Read applicable AGENTS instructions at execution time. Before commits or authenticated pushes, run the prescribed repository identity guard. A migration packet does not override account checks.

## M00 — Capture the exact starting state

**Depends on:** nothing. **Inputs:** this plan and current Git tree. **Outputs:** `migration/baseline.json`, `migration/handoffs/M00.md`, a local baseline build under ignored `build/` or a temporary directory.

1. Record `git status --short`, current branch, `git rev-parse HEAD`, origin URL, and existing tags. Compare HEAD with the baseline in this plan. Explain intervening commits if it differs.
2. Read current repository instructions and check for `.codegraph/`. Do not create an index. The inspected baseline had none.
3. Inventory all tracked paths with Git. Record blob hashes, not credentials or machine-specific environment dumps.
4. Record Python and Pandoc versions. Check `PATH` first. If Pandoc is absent there, search the user-local tools/cache locations and the documented temporary build cache before declaring M00 blocked. Use the discovered executable by absolute path for this baseline run, but record that path only in the local handoff, never in tracked instructions. If no executable exists, identify the tested installation route and resume after installation; continue the inventory steps that do not depend on Pandoc.
5. Build the unchanged manuscript with the discovered executable, for example `& "$env:LOCALAPPDATA\Temp\life-pandoc-1.17\pandoc.exe" --defaults=pandoc.yaml life.md -o build/baseline.html` on the current Windows checkout. Create the ignored output directory first. Record the portable equivalent `pandoc --defaults=pandoc.yaml life.md -o build/baseline.html` for a clean environment.
6. Obtain a Pandoc JSON AST of `life.md` without citeproc and a CSL JSON export of `references.bib`. Save summary statistics and a baseline citation sequence. Retain the full raw baseline through the pinned Git commit.
7. Record the 12 heading boundaries, figure paths, table and math counts, citation keys, explicit and generated anchors, and question numbers in both plans. Use the discovered executable for Pandoc AST and bibliography exports.
8. Reconcile any difference from the architecture's provisional counts before proceeding.

**Accept when:** unchanged text builds; the complete original input set can be recovered; counts and their methods are recorded. **If blocked:** a missing Pandoc install prevents publication parity, but inventory work can continue. Do not report a successful baseline build without one.

## M01 — Reserve identities and record architecture decisions

**Depends on:** M00. **Inputs:** baseline and architecture. **Outputs:** `migration/id-map.json`, `decisions/D-0001.md`, `migration/handoffs/M01.md`.

1. Reserve C-001 through C-020 as specified in the architecture. Reserve source IDs from exact bibliography keys and all 40 historical question IDs.
2. Reserve A-001 through A-005. Reserve additional IDs only for a named input or explicit task, not speculative future content.
3. Record an accepted structural decision covering Pandoc, record types, tracked generated `life.md`, immutable historical plans, and the difference between migration and re-audit. Cite the user's requested migration format and this plan as the basis.
4. Record the four independent evidence axes. State that legacy wording will be preserved before scientific correction.
5. Add the expected output path for each reserved ID. Use `state: reserved` until the file exists.

**Accept when:** no duplicate reservation exists; legacy identities map unambiguously; D-0001 contains no new claim that abiogenesis has occurred. **If ambiguous:** reserve a comparison group and document the proposed split; do not merge specimens based on names.

## M02 — Implement schemas, templates, and a safe record reader

**Depends on:** M01. **Inputs:** contracts. **Outputs:** `schemas/`, `templates/`, `tools/records.py`, `requirements-build.txt`, focused tests, handoff.

1. Create build dependencies for PyYAML and jsonschema, then pin versions actually installed and tested. Keep NumPy, Pillow, openpyxl, and Matplotlib out of the minimal publication environment.
2. Implement front-matter parsing, duplicate-key rejection, UTF-8 handling, JSON-compatible value checks, and clear file/field errors. A malformed record must not become an empty object.
3. Implement a shared schema and schemas for sources, cases, claims, questions, decisions, analyses, manifests, and migration ledgers.
4. Implement all enum values, required fields, conditional requirements, nullability, and unknown-field rejection in the contracts. Document any necessary correction to the contract before using it.
5. Produce one complete template per Markdown record type. Put templates under `templates/`, with obviously nonproduction example IDs; exclude them from record enumeration.
6. Test one valid minimal record and representative invalid records, including duplicate YAML keys, unknown fields, wrong types, malformed front matter, and an impossible date string. Validate calendar dates as well as their pattern.

**Accept when:** each type has a usable template; invalid fixtures fail with the right file/field; templates are never counted as research records. **Do not:** implement natural-language grading or infer a claim's truth from keywords.

## M03 — Map every original unit to a destination

**Depends on:** M00–M02. **Inputs:** pinned baseline files. **Outputs:** `tools/inventory.py`, `migration/coverage.json`, updated ID reservations, handoff.

1. Enumerate manuscript paragraphs, tables, display equations, images, front matter, and bibliography placement. Preserve nested table content and captions.
2. Assign stable U-IDs in document order. Record source locators, canonical content hashes, and initial planned destinations from the split map.
3. Add units for each historical question including its explanatory text and citations. Do not capture only the bold question sentence.
4. Inventory all 85 bibliography keys, three analysis scripts, figure, TSV export, and existing reproduction instructions.
5. Mark narrative-only units as retained in the intended section. Mark empirical statements needing claims as extraction work. Do not require a separate claim for a transitional sentence with no substantive assertion.
6. Reserve additional case IDs for distinct material uncovered in this pass. Record the identity decision and avoid duplicating one study under different aliases.

**Accept when:** a reader can trace every source unit to a planned destination; none disappears because it is inconvenient or speculative. The inventory includes fossil, terrestrial, marine, molecular, and detection-method threads.

## M04 — Build a deterministic assembly shell

**Depends on:** M02–M03. **Inputs:** baseline front matter and ordered split map. **Outputs:** `build.py`, `tools/assemble.py`, `manuscript/metadata.yaml`, `manuscript/manifest.json`, `VERSION`, ignore updates, tests, handoff.

1. Implement root-relative paths, ordered assembly, metadata serialization, and a version banner from `VERSION`, initially 0.6.0.
2. Support `python build.py`, `python build.py --migration`, `python build.py --check`, `python build.py --check --migration`, and `python build.py --format docx`. Follow the staged validation modes in verification.md. The ordinary command validates before writing. The check command produces differences and exit status without modifying tracked files.
3. Call Pandoc through an argument list. Support a documented executable option or PATH lookup. Fail clearly if Pandoc is absent or returns warnings/errors.
4. Keep publication output in ignored `build/`. Prepare replacement of tracked generated files only after all validation and rendering steps succeed; a failed build must not leave a half-updated manuscript.
5. Do not yet introduce generated scientific tables. The manifest's generated block list is empty.
6. Test deterministic ordering, missing input, missing Pandoc, render failure, stale output detection, and read-only check behavior.

**Accept when:** the shell operates on test fixture sections and emits actionable errors. **Do not:** overwrite `life.md` until M05's split is ready and M06 can compare it against the immutable baseline.

## M05 — Perform the faithful section split

**Depends on:** M04. **Inputs:** baseline `life.md` and exact heading map. **Outputs:** 12 section files, completed manifest, generated `life.md`, coverage updates, handoff.

1. Extract the exact ranges specified in architecture.md. Keep all subheadings, blank-line-sensitive Markdown, table cells, citations, math, and image links.
2. Move metadata without changing its values. Preserve the version banner's text in the first assembly.
3. Assemble to a temporary file before replacing `life.md`.
4. Compare the scientific body with baseline. Differences caused by metadata serialization must be listed separately; narrative differences are not allowed in this packet.
5. Update coverage destinations. Mark the split only as a mechanical transformation.

**Accept when:** the assembled body is identical after the explicitly documented newline normalization. Any scientifically meaningful difference sends this packet back for repair. **Do not:** simplify prose, fix alleged factual errors, improve English, or deduplicate repeated explanations here.

## M06 — Prove publication parity and preserve reader links

**Depends on:** M05. **Inputs:** old and new assembled text. **Outputs:** `tools/check_parity.py`, `migration/parity-report.json`, focused regression tests, handoff.

1. Compare Pandoc AST block sequence, citation objects and order, math expressions, tables and cell contents, image references, and heading identifiers. Compare metadata separately.
2. Confirm all 85 original citation keys still resolve and that the bibliography contains the original entries.
3. Render baseline and assembled HTML using the same Pandoc version and settings. Inspect the abstract, original catalog, one numerical table, the figure, fossil section, terrestrial section, and reference list.
4. Verify the three named anchors and all original README fragment links. Preserve generated identifiers or add explicit aliases if required, with a documented reason.
5. Verify the historical plans still compile with the shared bibliography.
6. Add the generated-file header only after parity passes; exclude only that exact known header from later parity comparisons.

**Accept when:** the parity report has zero unexplained differences and all original content is readable. This is the first major gate. Bulk extraction waits for it.

## M07 — Create the complete source inventory

**Depends on:** M02, M06. **Inputs:** bibliography and legacy source usage. **Outputs:** 85 source records in batches, ID updates, batch handoffs.

1. Work in deterministic bibliography-key order, at most five records per batch.
2. Copy the key, canonical URL or DOI, and identifiable publication type from the existing entry. Preserve accents and original-language titles.
3. Set `review_state: imported`, `read_depth: legacy_only`, and an empty reading log. Describe previous manuscript use as inherited information.
4. Link known dataset accessions without claiming to have downloaded them.
5. Note uncertain metadata, possible duplicate versions, or missing URLs explicitly. Use `source_type: other` with notes if classification is unresolved.
6. Validate each batch and update ledger entries to created.

**Accept when:** every baseline key has exactly one source file, and no fabricated reading date or verification claim has been introduced. Full source reading is assigned in later packets.

## M08 — Pilot marine microgel evidence

**Depends on:** M07. **Inputs:** C-002 legacy passages and source records including `chin`, `verdugo`, `passowform`, `barzeev`, and `taylorc`. **Outputs:** C-002, relevant claims and live question records, scoped source-audit updates, handoff.

1. Extract claims for spontaneous assembly, observational continuity, material transfer, and microbial uptake separately. Allocate only the claims actually present.
2. For each primary source, inspect available full text, figures, supplements, or data. Record exactly what was accessible and read. Use primary publications for scientific verification.
3. Record whether the unit is one tracked gel, sequential fixed samples, a bulk signal, or a different experiment. Do not connect separate experiments as a continuous object's history.
4. Compare each claim with a precise source locator. Keep unresolved access as an explicit limitation.
5. Assess all four axes with cited claims and scope. State what is missing for material renewal and inheritance.
6. Create a live next question about the most discriminating missing measurement, with closure criteria and alternate outcomes.

**Accept when:** at least one complete trace from legacy passage through source, claim, case, and next question is inspectable. This is a workflow acceptance condition, not a required positive finding.

## M09 — Pilot Australian nanobe evidence

**Depends on:** M08's contract feedback. **Inputs:** C-001 passages, `uwins`, `uwinsconf`, `uq`, `boom`, and the citation export. **Outputs:** C-001, scoped claims and questions, source updates, handoff.

1. Trace the original report, follow-up claims, and specimen identifiers. Keep an announcement or conference abstract labeled as such.
2. Separate observed morphology, staining signal, reported growth, molecular identity, metabolism, and reproduction into claims only where the manuscript makes them.
3. Audit whether the same material or filament is involved across observations. Record gaps instead of inferring continuity.
4. Use the citation TSV as a search lead list. Record search terms, date, and coverage when assessing later work. Do not call citation count a replication count.
5. Link medical nanobacteria only as a comparison/control case. Do not transfer a conclusion about that material to sandstone nanobes automatically.
6. End with the strongest unresolved observation and one executable next action, or a documented reason the material cannot currently be reassessed.

**Accept when:** the record distinguishes original observations, later interpretations, and unknown sample continuity. Absence of a discovered explanation must not be presented as evidence of new life.

## M10 — Pilot one fossil specimen and its imaging history

**Depends on:** M09. **Inputs:** C-020/WF4-1 passages, `coutant`, `mink`, `brasier15`, relevant archive metadata. **Outputs:** C-020 and necessary contextual cases, claims, next question, source/data updates, handoff.

1. Verify the exact specimen identity and formation from the sources. If WF4-1 and a cited Mink Mountain figure are different material, explicitly preserve that distinction.
2. Link images and methods only where common coordinates or specimen IDs justify it. Record optical, tomographic, and chemical-map resolution separately.
3. Distinguish rock age, mineralization history, biological interpretation, taxonomic affinity, and independent evolutionary origin.
4. Map alternative explanations and the additional measurement that could discriminate them on the same field.
5. Record whether archived data are raw volumes, rendered views, selected figures, or metadata only.
6. Assess axes independently. A fossil shape does not establish a contemporary hereditary transition.

**Accept when:** the specimen chain is explicit and each claim can be checked against its own material. If identity cannot be verified, the honest result is an unresolved identity record and a precise access question.

## M11 — Review and freeze the pilot contracts

**Depends on:** M08–M10. **Inputs:** three pilot traces and all validation output. **Outputs:** narrowly amended schemas/docs if needed, D-0002 or next available decision, handoff.

1. Review one complete trace per pilot without relying on the agent's narrative summary.
2. Verify that unknowns, negative results, source limitations, comparison groups, and proposed experiments can be represented without ad hoc fields.
3. Check that full-text reading is not being confused with validation of every claim.
4. Resolve schema defects now. Update templates, tests, and all pilot records in the same change if a field changes.
5. Freeze schema version 1 for the bulk migration, unless a documented defect later requires a versioned amendment.

**Accept when:** all three pilots satisfy the same contract without suppressing their scientific differences. Record explicitly which source audits remain partial. Do not begin bulk records with a known ambiguous schema.

## M12 — Migrate all remaining cases and substantive claims

**Depends on:** M11. **Inputs:** coverage map and remaining manuscript sections. **Outputs:** case/claim records, source links, updated coverage and ID ledger, batch handoffs.

1. Work in section order, at most three cases or ten claims per batch.
2. Identify each substantive empirical, calculated, or inferential assertion. Split compound statements where they rely on different observations or mechanisms.
3. Preserve the statement and original locator. Assign unassessed status unless a documented source comparison is performed in this packet.
4. Map the original 15 catalog slots and all additional natural, laboratory, fossil, and terrestrial systems. Keep broad comparison groups and specific samples distinguishable.
5. Link common sources and datasets. Record shared primary evidence to prevent double counting across claims or repositories.
6. Mark coverage units as extracted and retained. Explain any unit kept solely as narrative.
7. Review conclusions and definitions too: their empirical dependencies must be findable even when the sentence itself is a synthesis.

**Accept when:** every original substantive assertion has a claim or an explicit narrative-only justification, every catalog row has a case mapping, and no thread is lost. This packet can require many small batches; its completion is coverage-based, not a quota of claims.

## M13 — Preserve and triage both historical question series

**Depends on:** M12. **Inputs:** both plans and their manuscript answer sections. **Outputs:** exactly 40 historical question records, live follow-ups where justified, coverage updates, handoffs.

1. Import five questions per batch with exact question and explanatory text, source keys, series, and original number.
2. Use IDs Q-V03-01 through Q-V03-20 and Q-V05-01 through Q-V05-20. Do not renumber into one anonymous list of forty.
3. Record existing answer locations and the claims they discuss. Begin with untriaged status.
4. Write closure criteria from the original question's scope. If it is too broad, preserve it and create a narrower linked question.
5. Evaluate closure separately. A published proposal or incomplete calculation is not an answered empirical question.
6. Add only necessary dependency edges and run cycle detection. Record a precise next action and needs for each live question.

**Accept when:** all 40 originals are recoverable with their wording and citations; each is triaged or explicitly marked untriaged with a next action; no answered status lacks supporting claims. Triaging may remain open research after migration, but no question may disappear.

## M14 — Register external data and acquisition procedures

**Depends on:** M12. **Inputs:** README reproduction instructions, script constants, bibliography, specimen archives. **Outputs:** `data/manifest.json`, acquisition guide in `docs/reproducibility.md`, ignore updates, handoff.

1. Register the source families listed in architecture.md and any data actually used by migrated claims.
2. Preserve exact dataset versions, filenames, accession IDs, reported hashes, measurement units, and selection rules.
3. Retrieve inputs when available and authorized. Validate bytes against reported checksums; do not overwrite a mismatch or silently adopt the new bytes.
4. Distinguish an archive landing page from the exact downloaded file. Record retrieval dates and local hashes only for actual downloads.
5. Document manual retrieval where an automated download is unavailable. Use no account tokens or private paths in instructions.
6. Decide tracking per file from size and redistribution information. Default raw downloads to ignored local files; preserve stable external URLs and checksums.

**Accept when:** a new reader knows exactly which inputs are needed and how their identity is checked. An inaccessible file has a named blocker and downstream analyses marked accordingly.

## M15 — Document and rerun each existing analysis mode

**Depends on:** M14. **Inputs:** five reserved modes, available data, manuscript tables. **Outputs:** A-001–A-005, `analyses/README.md`, `requirements-analysis.txt`, rerun reports, handoff.

1. Read each script and document assumptions before execution. Preserve current algorithms during this packet.
2. Record expected numerical outputs from the manuscript and previous documentation before rerunning. Include denominators and units.
3. Install and record tested dependency versions in an isolated environment. The current imports require NumPy, openpyxl, Pillow, and optional Matplotlib.
4. Run all available modes, capture exit status and relevant output, and compare with declared tolerances.
5. For the image, compare numerical plotting inputs and inspect axes/legend; do not require byte-identical PNGs across unpinned plotting environments.
6. If a number disagrees, create a discrepancy question or decision and preserve both values. Do not edit the expected output to make a failing result pass.
7. If data are unavailable, mark blocked_input and describe acquisition steps. Structural migration can still finish with this explicitly disclosed limitation.

**Accept when:** all five modes have input provenance, commands, expected outputs, execution status, and interpretation limits. No blocked or partial mode is called reproduced.

## M16 — Account for calculations currently embedded in prose

**Depends on:** M15. **Inputs:** DOC bounds, soil-crust distance calculations, tomography header conversions, detection model. **Outputs:** additional analysis records, small scripts only where useful, claims links, handoff.

1. Extract the original values and exact locations in tables, labels, or headers. Preserve units and distinguish measured input from assumed carbon stoichiometry or model parameter.
2. Provide an explicit calculation for each reported derived number, including rounding and denominator.
3. Register external images or headers as source material; do not pretend manually transcribed values came from a raw dataset.
4. Identify the Poisson bound as a model result with stated assumptions, not an observed global bound on abiogenesis.
5. Link each calculation to its manuscript claim. If a source input cannot be recovered, record the missing provenance and retain the legacy number as unaudited.

**Accept when:** every numerical derivation in the current manuscript has a reproducible formula or an explicit missing-input status. Do not silently improve or recalibrate the science during mechanical accounting.

## M17 — Generate tables and navigation from canonical records

**Depends on:** M12–M16. **Inputs:** reviewed contracts and complete record inventory. **Outputs:** renderers, manifest generated blocks, `docs/status.md`, selected manuscript marker changes, handoff.

1. Generate a case index, source-audit depth summary, question list with statuses and dependencies, and analysis reproduction summary.
2. Label source reading depth separately from claim support. Show unknown and unassessed entries rather than excluding them from denominators.
3. Replace the original 15-row catalog table only after its complete cell content has a canonical representation. Add a dedicated schema field for faithful catalog prose if the existing fields cannot render it without loss, and document that amendment.
4. Preserve legacy row numbering and comparison-group semantics. New cases can appear in the case index without silently changing the meaning of the original 15-case cohort.
5. Keep narrative prose and numerical analysis tables as section content unless a tested renderer preserves their meaning. A table need not be generated merely because it can be.
6. Add explicit generated markers and stale-output checks. Generate count assertions from records wherever counts are presented as current summaries.

**Accept when:** editing one canonical status changes the intended summary on rebuild, stale tracked output fails --check, and no original table content has been lost without an explicit decision.

## M18 — Add a small repository query interface

**Depends on:** M17. **Inputs:** record loader and graph. **Outputs:** `tools/query.py`, documented commands, focused tests, handoff.

Implement only these initial commands: `status`, `show ID`, `cites KEY`, `blocked`, and `orphans`. Reuse the validated record loader. Status reports counts with denominators and distinct source/claim/reproduction states. Show includes incoming and outgoing links. Blocked shows dependencies and explicit access blockers. Orphans reports unlinked records for review, not automatic deletion.

**Accept when:** examples work against real migrated records and missing IDs return useful errors. Avoid a new database or an elaborate CLI framework at this stage.

## M19 — Complete integration validation and deliberate-failure tests

**Depends on:** M18. **Inputs:** verification.md failure matrix. **Outputs:** `tools/check.py`, integration tests, check report, handoff.

1. Integrate schema, foreign-key, bibliography, coverage, dependency, generated-file, and publication checks.
2. Add deliberate failures in temporary fixture copies for the specific risks listed in verification.md.
3. Confirm that each failure is detected by the intended check with a useful file/field message.
4. Confirm --check leaves every tracked file byte-for-byte unchanged on success and failure.
5. Distinguish a structural check failure, missing external data, and a failed numerical rerun in exit/report semantics.
6. Generate a report of remaining scientific unknowns without treating honest uncertainty as a schema error.

**Accept when:** all mandatory failure cases are caught and valid unresolved records pass. Do not add tests that merely repeat a getter's implementation.

## M20 — Verify a clean build and add CI

**Depends on:** M19. **Inputs:** tested commands and dependency files. **Outputs:** `.github/workflows/check.yml`, environment notes, handoff.

1. Test from a clean checkout or temporary copy using only committed files and documented dependencies.
2. Set up a pinned/tested Python and Pandoc version in CI. Use read-only repository permissions for checks and inspect action versions before adoption.
3. Run focused tests, `python build.py --check`, and an HTML render to temporary/ignored output. Upload the rendered document as an artifact if useful.
4. Do not require unavailable external datasets for the structural CI gate. Run small available reproduction checks separately and label skipped work.
5. Exercise the build on the current Windows environment and a Linux CI runner to catch path and newline assumptions.
6. Ensure no job commits repaired files, changes credentials, or publishes a release automatically.

**Accept when:** a clean environment builds successfully or a concrete environment issue is documented and fixed. Report CI as pending until an actual workflow run has completed.

## M21 — Perform an explicit scientific-provenance review

**Depends on:** M19; can accompany M20 after structural checks pass. **Inputs:** complete record graph and pilot audits. **Outputs:** `migration/handoffs/M21-scientific-audit.md`, necessary corrections in separate commits, handoff.

1. Review every claim used to support a positive case-axis assessment, every numerical claim in the abstract, and the concluding claim about absence of an established contemporary origin in the reviewed material.
2. Sample at least one complete trace from each of the marine, terrestrial, fossil, molecular, and detection-method threads. Select by scientific importance, not convenience of source access.
3. Compare wording with exact sources and record whether only an abstract, main text, supplement, or data were available.
4. Check for changes from well-level to individual-level inference, activity to reproduction, rock age to organism age, and first detection to origin.
5. Compare reused companion-repository findings at a pinned commit. Trace them to primary evidence and explicitly mark shared evidence.
6. Record discrepancies and correct scientific content only with a documented reason. Update dependent records, narrative, and generated outputs together.

**Accept when:** the report states exactly what was audited and what remains unaudited. A large number of imported claims can remain unassessed, but must be visible. This packet must not certify the entire literature as reviewed unless that work actually happened.

## M22 — Update user documentation and agent instructions

**Depends on:** M20–M21. **Inputs:** actual implemented commands and remaining gaps. **Outputs:** README, research programme, citation metadata preparation, CHANGELOG, `docs/records.md`, reproduction guide, handoff.

1. Rewrite the README around the current manuscript, case index, live questions, source provenance, build, and reproduction guide.
2. Mark `life.md` as generated and give the exact editable source locations.
3. State supported versus optional build dependencies and the current data limitations.
4. Preserve historical release links and explain how to cite a tag.
5. Add concise agent guidance for one-record changes, source reading depth, identity guard, and required checks. Do not overwrite or weaken global instructions.
6. Update RESEARCH_PROGRAM.md only where work is complete. Keep unresolved roadmap items in future tense.
7. Record scientific and structural changes separately in CHANGELOG. Preserve authorship and source metadata.

**Accept when:** a new reader can build and inspect the evidence without the conversation history, and every documented command has been tested or explicitly marked optional/unavailable.

## M23 — Release the completed migration

**Depends on:** every preceding acceptance gate. **Inputs:** clean reviewable diff and final reports. **Outputs:** versioned commit, tag when release-ready, final migration report, verified remote state if publishing remains authorized.

1. Review coverage: zero pending legacy units, all 85 baseline sources mapped, all 40 historical questions present, all original analyses accounted for, and all IDs either created or explicitly withdrawn.
2. Report structural completion separately from scientific audit depth and reproduction success.
3. Choose the next unused version consistent with the existing tags; 0.7.0 is a proposed first migration release, not a pre-created tag. Update VERSION, citation version/date, and changelog together.
4. Rebuild, run mandatory checks, inspect the generated manuscript and final diff, and confirm the working tree contains only intended changes.
5. Run the required repository identity guard before commit and authenticated publication. Stop on MISMATCH; explain an incomplete REVIEW result as required by the repository instructions.
6. Commit with a description of the completed migration. Push and tag only under the user's existing authorization and current instructions. Never force-push or rewrite historical tags for this migration.
7. Verify remote branch/tag hashes and CI results. Report a failed or pending remote check accurately.
8. Deliver links to the manuscript, status page, source audits, case index, live questions, and migration report. Name any remaining blocked inputs and the next research action.

**Accept when:** the published or locally prepared release is reproducible, traceable, and honestly described. If a required structural gate fails, leave a precise handoff and continue resolving it; do not declare full migration complete.
