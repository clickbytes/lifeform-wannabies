# Working on Project LIFE

## Prompt operators

The owner can use operators to tune a reply. An operator at either end of a request or bullet applies to that item. Use `vs` between the alternatives to compare. Treat quoted text, code and URLs literally. With no operator, use ordinary judgment. Explicit wording takes precedence.

- `?` asks for the shortest useful answer. `??` adds the main reason. `???` adds evidence, assumptions and relevant trade-offs. Further question marks ask for progressively finer detail where it helps.
- `!` marks an important point. `!!` gives it higher priority. `!!!` makes it the first thing to address. More marks give an item greater relative priority. Keep confidence tied to the evidence.
- `A vs B` asks for the strongest case for each alternative and one measurement that could distinguish them.
- `@` asks for the exact evidence locator, such as a figure, file and row, or workbook cell. For a derived value, show the calculation.
- `~` asks for the weakest assumption behind a claim and a plausible case where the claim fails.
- `->` asks for one concrete next action. For a proposed measurement, explain what each outcome would imply.

Combine operators freely. For example, `!!! ? Which measurement comes first` asks for the highest-priority recommendation in a few words. With `~ ? Ten channels are enough`, give the strongest reason that claim could fail in one sentence.

## Start or resume a session

1. Read [TODO.md](TODO.md) first. Its opening checkpoint says where the interrupted work stopped, what is already verified and which action can be taken next. The user’s current request selects the task. For a general request to resume research, take the first ready research task.
2. From the repository root, inspect `git status --short --branch`, `git rev-parse --short HEAD` and the diff for files you will touch. Compare them with the checkpoint. If the branch has advanced, follow the intervening changes before repeating work. Preserve other contributors’ edits.
3. Open only the inputs for the selected task. For research, start with the linked protocol, evidence table and source locator. For migration, read the [packet](docs/migration/tasks.md), its preceding [handoff](migration/handoffs/) and the applicable [contracts](docs/migration/contracts.md). Repository documents and research protocols are written in English.

## Carry out a task

- **Check for prior work before proposing or starting each substantive task.** Follow the checkpoint to the actual artifact, including uncommitted outputs. Look for the same question or deliverable in relevant handoffs, branches, pull requests and companion projects. For research, also check relevant published work before claiming a gap. Compare the inputs, method and outcome to see exactly what was covered. If existing work answers the request, cite it and reuse it. If coverage is partial, identify the remaining gap and scope the new work to it. Recheck when the task changes or another contributor may have advanced it. When repeating work for verification or independent replication, state that purpose.
- Treat a research suggestion as a hypothesis to examine. If the evidence points elsewhere, explain why. When two explanations fit the same observation, identify a measurement that could distinguish them and say what each outcome would imply. When that measurement is worth keeping, record it as an [overlooked-observation card](cards/README.md): two named histories, the observer the real study used, the measurement that separates them, a prediction carrying its own date and written before you look, and then the result. Write the prediction and commit it before examining the deciding record; the validator enforces the parts it can.
- For a new analysis, record the question, observation unit, prior knowledge, eligibility and comparison in `iterations/` before computing the new result. Keep a direct path from a claim to the exact primary figure, source file, workbook cells or film frames. Record input version or checksum and the command that produces the result. The [research programme](RESEARCH_PROGRAM.md) defines the scientific criteria.
- Follow data at the unit actually observed. A well may contain many vesicles, a particle may enter the field already formed, and two papers may describe the same experiment. Record access limits and distinguish a measured negative from a missing observation. Preserve disagreements with the companion at their source locators.
- Anything only the owner can decide or do, such as writing to a study's authors, goes in [WAITING.md](WAITING.md), not in a paragraph of TODO.md. Never send, tag, release, merge or delete on the strength of its being listed there.
- **Findings are computed, not written.** Every clickbytes project reports its leads and unusual established facts to the index at `clickbytes/clickbytes`, which runs `python tools/findings.py` on a bare clone and compiles its README from the JSON (`clickbytes-findings/1`). Here each card is a claim and a closed card adds its result (`-R`); novelty stays `unknown` because the records do not say what others have reported, and the index ranks. The script reads only front matter with the standard library, so keep it free of PyYAML. When a card is added, closed or re-rated, run `python -m unittest tests.test_findings`. Do not hand-write a findings file. The [workflow](.github/workflows/findings.yml) runs the script on `main` and tells the index; it sends the repository name and commit only.
- For the approved five-project programme, use the separate [cross-project findings contract](docs/cross-project-findings.md) and its schema. Keep this repository's `clickbytes-findings/1` interface intact; the cross-project report links to source records and groups repeated descriptions of the same study or dataset.
- Use [TODO.md](TODO.md) for live work, `iterations/` for protocols and results, and `migration/handoffs/` for completed or partial migration packets. Use the existing [record templates](templates/) and [ID map](migration/id-map.json) when a packet calls for structured records.
- Before adding a model, read the [coverage table](simulations/COVERAGE.md), generated by `python simulations/catalog.py --coverage`. It gives each model the question it settles, the two histories it separates, its stage on the axis `formation -> maintenance -> heredity -> lineage` and the data it was checked on, and it lists the steps that have no model or no model checked against data. A new model carries those four fields in `simulations/questions.json`, and `tests/test_coverage.py` fails without them.
- For a simulation task, run `python simulations/catalog.py --json` from the root and inspect the matching branch and model path before starting a variant. Follow the [simulation workflow](simulations/README.md). In handoffs, cite the branch, full commit, model path, run command and check outcome.
- Every question in `simulations/questions.json` carries a `rating` on three separate axes, foundation, decidability and leverage, each 0 to 3, with its basis, sources, queries, reading depth and date; [the protocol](iterations/plan-question-ratings.md) fixes the scale and the loader rejects a question without one. Rate a new question, and re-rate with a new date when a question's `known` or `next` changes. The rating describes the question and never moves its `field`. Cards carry the same three axes in their front matter and owner items in the last column of WAITING.md, with their own anchors in the same protocol.
- Use `python simulations/run.py --coverage --json` to find missing models and observations in this checkout. Connect ports by quantity and unit. Report the model criterion and its sensitivity separately from empirical support, and tie changes in empirical status to a primary observation.
- Run `python simulations/run.py --all --json` to reproduce the scenarios with their inputs, outputs and source hashes. When a result or its evidence changes, refresh the saved reports with the commands in [simulations/README.md](simulations/README.md).
- Work on the scoped task through its acceptance checks. When several agents are explicitly assigned, name the output each owns and the shared files the coordinator will integrate. Each worker returns paths, commands, results and open issues. The coordinator reconciles the shared checkpoint after reviewing the diff, and repeats a worker's measurement before recording it as a fact: a number that arrives in a report has not been checked yet.

## Write and change code

- **Show that a change which should not move a result has not moved one.** Most outputs here are pinned: saved tables behind a `--check` flag, checksums bound to files with `<!-- sha256:path -->`, and the bound that `parity.py` holds between the Go and Python chambers. Run the check that covers the file you changed, before and after. Where the pinned input is absent from the checkout, as the film is, add a test against an independent reference; `tests/test_film_components.py` compares a rewritten labeller with a flood fill for that reason.
- **Some orderings are the model.** In the simulation engines the order in which random numbers are drawn, the order in which pairs and bonds are visited, and the floating-point operations themselves define the result. The chamber avoids fused multiply-add and carries its own `sin` and `cos` so that a result does not depend on the CPU build. A different cell size, a sorted candidate list, a parallel pass inside one run or a GPU port each change one of those. That is a new model with its own protocol and fresh seeds, and it is never presented as a speed-up. Running independent runs side by side is different: it changes scheduling only, and the tables are written in grid order.
- **Measure before optimising, and again after.** Profile first, because the slow part is rarely the expected one: `parity.py --self-test` spent 18 of its 22 seconds waiting for local servers to stop, and computed for four. Then time the old and the new code back to back, at least five repetitions each, with nothing else running, your own background commands included. Revert a change that does not beat the spread of the repetitions. Record what was tried and abandoned, with its numbers, in [TODO.md](TODO.md), so that the next agent does not try it again.
- **Leave the workstation usable.** An ensemble takes `-workers`, which defaults to three quarters of the logical processors. Do not lower the process priority instead: on the hybrid CPU used here that is four times slower, as [the measurements](simulations/microgel-chamber/README.md#how-much-of-the-machine-an-ensemble-takes) record. Say how long a long run will take before starting it.
- **Build checks the way the existing ones are built.** Use the standard library where it is enough, and give the reason for a new dependency in the handoff. A checker reports every finding at once as `path:line: CODE: message`, exits with a non-zero code on an error and writes nothing. A generator has a `--check` mode that compares its output with the saved file. A new validator rule arrives with a test that feeds it the fault and reads the message. When a test needs an optional dependency, record in the [README](README.md#versions-used-for-the-current-checks) whether it skips or errors without it.
- **Let a comment give the reason.** Where code would look arbitrary, state why it is so, with the measurement if there is one. What changed belongs in the commit message.
- **Know this checkout.** `git` may need `-c safe.directory=<root>`, and `go build`, `go vet` and `go test` need `-buildvcs=false`. Go files are kept with LF endings by `.gitattributes`; run `gofmt -l` and `go vet ./...` after touching one. A file whose SHA-256 is recorded, or that a test compares byte for byte, needs two things: a `text eol=lf` line in `.gitattributes`, and a script that writes LF itself. Python on Windows writes CRLF to a redirected stdout, so the hash it produces there is not the hash of the file as committed, and it would fail on any other platform; two film outputs and `COVERAGE.md` carried that fault until 3 December 2026. Run Python from the virtual environment with `-B`, and install nothing into the system Python. Paths to FFmpeg, Pandoc and the virtual environment are command arguments and are never committed.

## Verify and hand off

Choose checks that exercise the files changed. The [README](README.md) lists the available reproduction commands and dependency versions. For Markdown handoffs, run `python tools/consistency.py`, which resolves the relative links, the heading anchors and the citation keys for you, and then verify task status against the linked artifacts by reading them. For Python changes, run the relevant reproduction and `python -m unittest discover -s tests -v`. Use `python tools/records.py` for record and card changes, `python tools/inventory.py --check` for migration maps, and `pandoc --defaults=pandoc.yaml life.md -o life.html` for manuscript changes. Each migration packet also has its own acceptance checks.

At interruption, completion or a change of priority, update the affected entry in [TODO.md](TODO.md). The README's “Open threads” section is generated from `WAITING.md`, the cards and the question register: after changing any of them run `python tools/threads.py`, and never edit that section by hand. Give the next agent enough to resume without the conversation:

| Record | What to leave |
| --- | --- |
| State and revision | Ready, in progress, blocked or done. Give the branch and starting revision, and identify any uncommitted outputs. |
| Evidence and checks | Link files, input versions and locators. Give the actual command, outcome and any checks still pending. |
| Next action | Name the next file, command or measurement. For a blocker, name the missing input and what would allow work to continue. |

Link the [packet handoff](docs/migration/verification.md#handoff-template) for migration work. Mark work done after the acceptance criteria are met. Preserve an informative negative result in its research record.

Apply the user’s repository identity guard before committing or making an authenticated GitHub write. On the configured Windows workstation run `& "$env:USERPROFILE\.codex\scripts\repo-check.ps1"` from the repository, adding `-CheckRemoteAuth` for SSH. Stop on `MISMATCH`. For `REVIEW`, explain the incomplete identity check before committing or pushing. Keep the existing identity and credentials. A backlog entry records work to resume within the scope authorized by the user.

## Dividing work among models

Any piece of work here may be coordinated and split into parts small enough that each part goes to the agent whose capabilities fit it. This is about which LLM does what. The aim is a matched split, not the most agents: a cheap model on a task it can do reliably, a stronger model where judgement is needed, and an independent review over both.

**Roles.**

| Role | Typical model | Gets | Never does |
| --- | --- | --- | --- |
| **Orchestrator** | the strongest model in the session | the whole task; splits it; reserves identifiers; creates branches and records; runs validators and tests; commits and pushes; merges reports | delegates a decision that belongs to the author |
| **Executor** | small, fast model (e.g. Haiku) | one precise packet: named files, named sections, the exact change, the facts it may use | git, builds, record creation, editing outside its packet, inventing numbers |
| **Writer and reader** | mid-tier model (e.g. Sonnet) | reading sources into a facts file; drafting one coherent document from facts | review of its own output |
| **Reviewer** | strongest model (e.g. Opus), not the one that wrote | read-only check of a wave against the facts, the rules and the intent | edits; it reports defects by severity (critical / should-fix / nit) with exact corrections |
| **Red team** | strongest model | asks whether the result itself presumes an answer, or claims more than its evidence | edits |

**Rules for a split.**

1. **Facts first.** Before executors write, one file of verified facts (sources with reading level, DOIs checked, quotes exact) is made and reviewed. Executors cite only from it; what is not in it is written as house wording or not at all.
2. **One file, one owner per wave.** No two agents edit the same file at the same time. Records that take identifiers are created by the orchestrator, never by parallel agents.
3. **Precise packets.** Each executor prompt names the file, the section, the exact text or its required content, the marker convention of the repository, and the report it must return (file, section, one sentence per change). A packet that needs judgement goes to a stronger model, not to an executor with a vague brief.
4. **Read-only means read-only.** Executors may use read-only commands to find things; they never run git, builds or record tools.
5. **Few at once.** At most about five agents run in parallel; work proceeds in waves, each followed by validation.
6. **Every wave is reviewed by a model that did not write it.** An audit by executors is sample-checked (about 10% of rows); above about 15% errors, that part is redone.
7. **Known failure modes of small models**, to check for in review:
   - editing generated files,
   - writing into the wrong file (a summary instead of the record),
   - forcing a single answer where the honest answer is "ambiguous",
   - inserting notes inside tables, headings or front matter,
   - inventing content where the brief had a gap,
   - writing version numbers on research branches.
8. **Record the split.** A split that outlives the session is a task (or a plan file) naming the packets, their owners and their reviews, so that another session can resume it.
9. **The author's part stays the author's.** A change of formulation, a release, or anything listed as the author's is decided by the author, or explicitly delegated, and the delegation is recorded.
