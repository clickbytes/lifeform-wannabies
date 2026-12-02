# Working on Project LIFE

## Start or resume a session

1. Read [TODO.md](TODO.md) first. Its opening checkpoint says where the interrupted work stopped, what is already verified and which action can be taken next. The user’s current request selects the task. For a general request to resume research, take the first ready research task.
2. From the repository root, inspect `git status --short --branch`, `git rev-parse --short HEAD` and the diff for files you will touch. Compare them with the checkpoint. If the branch has advanced, follow the intervening changes before repeating work. Preserve other contributors’ edits.
3. Open only the inputs for the selected task. For research, start with the linked protocol, evidence table and source locator. For migration, read the [packet](docs/migration/tasks.md), its preceding [handoff](migration/handoffs/) and the applicable [contracts](docs/migration/contracts.md). Repository documents and research protocols are written in English.

## Carry out a task

- Treat a research suggestion as a hypothesis to examine. If the evidence points elsewhere, explain why. When two explanations fit the same observation, identify a measurement that could distinguish them and say what each outcome would imply.
- For a new analysis, record the question, observation unit, prior knowledge, eligibility and comparison in `iterations/` before computing the new result. Keep a direct path from a claim to the exact primary figure, source file, workbook cells or film frames. Record input version or checksum and the command that produces the result. The [research programme](RESEARCH_PROGRAM.md) defines the scientific criteria.
- Follow data at the unit actually observed. A well may contain many vesicles, a particle may enter the field already formed, and two papers may describe the same experiment. Record access limits and distinguish a measured negative from a missing observation. Preserve disagreements with the companion at their source locators.
- Use [TODO.md](TODO.md) for live work, `iterations/` for protocols and results, and `migration/handoffs/` for completed or partial migration packets. Use the existing [record templates](templates/) and [ID map](migration/id-map.json) when a packet calls for structured records.
- For a simulation task, run `python simulations/catalog.py --json` from the root and inspect the matching branch and model path before starting a variant. Follow the [simulation workflow](simulations/README.md). In handoffs, cite the branch, full commit, model path, run command and check outcome.
- Use `python simulations/run.py --coverage --json` to find missing models and observations in this checkout. Connect ports by quantity and unit. Report the model criterion and its sensitivity separately from empirical support, and tie changes in empirical status to a primary observation.
- Run `python simulations/run.py --all --json` to reproduce the scenarios with their inputs, outputs and source hashes. When a result or its evidence changes, refresh the Polish reports with the commands in [simulations/README.md](simulations/README.md).
- Work on the scoped task through its acceptance checks. When several agents are explicitly assigned, name the output each owns and the shared files the coordinator will integrate. Each worker returns paths, commands, results and open issues. The coordinator reconciles the shared checkpoint after reviewing the diff.

## Verify and hand off

Choose checks that exercise the files changed. The [README](README.md) lists the available reproduction commands and dependency versions. For Markdown handoffs, follow the relative links and anchors and verify task status against the linked artifacts. For Python changes, run the relevant reproduction and `python -m unittest discover -s tests -v`. Use `python tools/records.py` for record changes, `python tools/inventory.py --check` for migration maps, and `pandoc --defaults=pandoc.yaml life.md -o life.html` for manuscript changes. Each migration packet also has its own acceptance checks.

At interruption, completion or a change of priority, update the affected entry in [TODO.md](TODO.md). Give the next agent enough to resume without the conversation:

| Record | What to leave |
| --- | --- |
| State and revision | Ready, in progress, blocked or done. Give the branch and starting revision, and identify any uncommitted outputs. |
| Evidence and checks | Link files, input versions and locators. Give the actual command, outcome and any checks still pending. |
| Next action | Name the next file, command or measurement. For a blocker, name the missing input and what would allow work to continue. |

Link the [packet handoff](docs/migration/verification.md#handoff-template) for migration work. Mark work done after the acceptance criteria are met. Preserve an informative negative result in its research record.

Apply the user’s repository identity guard before committing or making an authenticated GitHub write. On the configured Windows workstation run `& "$env:USERPROFILE\.codex\scripts\repo-check.ps1"` from the repository, adding `-CheckRemoteAuth` for SSH. Stop on `MISMATCH`. For `REVIEW`, explain the incomplete identity check before committing or pushing. Keep the existing identity and credentials. A backlog entry records work to resume within the scope authorized by the user.
