# Project LIFE work in progress

## Resume here

**Paused after the companion-project investigation on 2 December 2026.** The previous research plan ended at LIFE `v0.6.10` (`390c018`, branch `main`). The investigation below identified the next questions and reproduced one existing result. No new LIFE model has been fitted and no new film has been scored. The next research action is to **write the FR2 protocol** in [Task 1](#1-test-the-earlier-donor-after-measuring-transferred-material). Someone resuming structural migration can pick up **M04** from the [M03 handoff](migration/handoffs/M03.md) and [packet instructions](docs/migration/tasks.md#m04--build-a-deterministic-assembly-shell).

| Work already closed | Result to carry forward |
| --- | --- |
| [M03](migration/handoffs/M03.md) | 350 baseline units mapped. Later additions through v0.6.7 have a separate provenance map. |
| [Late FR1, v0.6.8](iterations/v0.6.8/two-transfers.tsv) | The earlier donor improved prediction in 1 of 18 primary comparisons. Two transition comparisons were reported separately. |
| [Other transfer conditions, v0.6.9](iterations/v0.6.9/condition-summary.tsv) | Improvement in 36 of 191 evaluable new comparisons. Every group median was negative. The [window table](iterations/v0.6.9/two-transfers.tsv) records three exclusions for UR3 selection. |
| [Natural microgels, v0.6.10](iterations/v0.6.10/microgel-evidence.tsv) | Ten material records from four study groups. The accessible records did not follow one free gel in natural water from before first visibility to its later fate. Bar-Zeev Movie S1 remained an access gap. |

The companion checkout used in the investigation was `D:\Git\life`. The [reviewed revision](https://github.com/clickbytes/recurrent-abiogenesis/tree/4621a86e2fb3a9dd4c0e20fc80ba7355136f5b2b) and the [separate sampling and imaging branch](https://github.com/clickbytes/recurrent-abiogenesis/tree/8807684d9550e469434dc9af8e24899b2783ed0a) are available from other machines. Both projects use some of the same primary data.

For simulation work, the [coverage register and runner](simulations/README.md#what-have-we-found) track missing models and field observations. The first pair computes transit duration and the probability of one or two camera frames during transit. Next for images is recovery of identity in known films (Task 2), followed by comparison with real timestamps and known arrivals (Task 3). The passive-carryover model is the next simulation for FR2. The empirical FR2 protocol remains the first research task.

## 1. Test the earlier donor after measuring transferred material

**Ready · first research task.** Does an earlier donor improve prediction once both models know the material already received by the final wells?

- **Verified at the pause.** Rerunning the companion’s `python analysis/vesicle_memory.py --fifth <workbook-directory>` on the FR2 and FR3 workbooks reproduced its saved output. In FR2 drift, across nine transfers, the mean donor–recipient correlation fell from 0.288 to 0.032 after accounting for the recipient’s pre-feed absorbance. LIFE’s strongest earlier-donor improvement was in a different comparison, FR2 selection G5–G7. Its held-out RMSE fell from 0.12044 to 0.11052 A₄₀₀. [Companion result](https://github.com/clickbytes/recurrent-abiogenesis/blob/4621a86e2fb3a9dd4c0e20fc80ba7355136f5b2b/analysis/vesicle-memory-fifth.txt) · [LIFE window results](iterations/v0.6.7/two-transfers.tsv)
- **Resume with the input map.** Use `FR2_log.xlsx` from Dryad version 422652 and its [published checksum](README.md#reproduce-the-v067-calculations). Both arms have recipient readings taken after transfer and before feeding (`PM`) for G1–G9. Drift G7 has header `24G7SPM` on `drdata`. Check the exact sheet, header, well IDs and both donor maps. Record how missing final-generation PM readings affect eligibility. [Dryad archive](https://datadryad.org/api/v2/versions/422652/download) · [Prior eligibility rules](iterations/plan-v0.6.9.md)
- **Before fitting**, write an English protocol under `iterations/`. Specify how the two final recipients’ PM readings pair with their mean endpoint, which windows enter each arm, and what constitutes a missing result. Include the same PM covariate in both models. Retain the intermediate-well absorbance, plate position, earlier-family holdout and signed RMSE change used in [the reference implementation](analyses/transfer_history.py). State that the G5–G7 result was already known.
- **Done when** every expected window in both arms has both errors and their difference, or an explicit exclusion. Compare against the original models on the same eligible rows and report G5–G7 alongside all others. Loss of the gain would support prediction by material already present. A residual gain would motivate replication. The readings describe populations in wells and PM is an optical proxy for transferred material.

## 2. Test what a shortened film reveals about a known breakup

**Ready for film inventory.** Song, Burd and Rau show aggregates deforming and breaking under shear. The companion compared a final image, a short sequence and the full displayed series with the study identity known. The open question is which histories independent readers can recover at each window length. [Companion comparison](https://github.com/clickbytes/recurrent-abiogenesis/blob/8807684d9550e469434dc9af8e24899b2783ed0a/research/functional-memory/reports/programme-synthesis-2026-12-01.md) · [Primary article, Fig. 5](https://doi.org/10.3389/fmars.2023.1224518)

- The [publisher MP4](https://public-pages-files-2025.frontiersin.org/articles/1224518/file/video_1.mp4/1224518_supplementary-materials_videos_1_mp4/2) was retrieved. SHA-256 `61187555a5caea7bf3f46e7b59ab30182006c578c0833c87d5ff33b7b8c56033`. The container plays for 53.92 s. Establish experimental timing from the source before quoting a physical duration. The paper’s 205 breakup events cover the study as a whole.
- First inventory distinct events in the MP4, with frame ranges, reused views and identifying overlays. Define the answer key and window lengths before scoring. Prepare anonymized clips, assign windows so prior viewing cannot reveal an answer, and keep the key separate from reader material. The [existing reader workflow](README.md#reproduce-the-four-follow-up-tests) is a starting point.
- **Done when** the packet identifies its denominator and frame locators, and reader results report correct, incorrect and indeterminate calls by window length. If independent readings are pending, leave the packet location and scoring command for the next session. Inferring inheritance would require later measurements on descendants.

## 3. Use GelCam to test how arrival looks in a field record

**Ready for a one-deployment pilot.** GelCam images sinking particles accumulating on a polyacrylamide sediment trap at nominal intervals of about 20 min. The collection mechanism provides a field example of first visibility through arrival. The deposited tables contain processed morphology measurements. The investigation checked the deposit inventory and the listing for Video S1. It did not score particles. [Study and Video S1](https://doi.org/10.1002/lom3.10724) · [Data and protocol](https://zenodo.org/records/20397192)

- Choose one deployment with a retrievable image sequence. Check original timestamps, scale, field continuity and whether the same particle can be linked across frames. Define eligibility before selecting examples. For each eligible first appearance, record the last clear frame without the particle, the first with it and whether its incoming path is visible. Flag overlap, focus changes and interruptions.
- **Done when** a table links calls to frames and reports how many arrivals have an unresolved path out of all eligible arrivals in that sequence. If only processed measurements are accessible, record the missing image series and leave the fraction unestimated. This measures detectability of arrival at the trap. Natural free-gel formation requires its own observations.

## 4. Reconcile four shared cases at the level of the actual observation

**Ready for source review.** Start with Bar-Zeev. The older [object-identity table](life.md#object-identity-audit) says surface contact can be scored. The later [evidence table](iterations/v0.6.10/microgel-evidence.tsv) records what the authors described and that Movie S1 was unavailable for frame-level inspection. Use rows `barzeev12-movie` and `barzeev12-surfaces` to qualify the earlier wording. Check the original [article and methods](https://doi.org/10.1073/pnas.1203708109) before any revision.

Use the companion’s [independent review worksheet](https://github.com/clickbytes/recurrent-abiogenesis/blob/4621a86e2fb3a9dd4c0e20fc80ba7355136f5b2b/review/steps/worksheet.md) for cases 01 (marine microgels), 07 (rewetted soil crust), 13 (heated-pore droplet) and 14 (vesicle wells). **Done when** each case links the two manuscript passages to a primary figure, table or frame, states the measured unit, the last defensible observation and the measurement missing for the next claim. Record disagreements and correct supported wording in LIFE. Link shared evidence once when evaluating support.

## 5. Find a natural gel with measured function across material exchange

**Longer-term search.** The target is a single identifiable particle with adhesion measured before and after exchange, an estimate of old active polymer remaining, and a defensible upper bound on the force that residue could supply under the measured conditions. A small persistent core could account for the force even after substantial mass replacement. [Companion FM-007 criteria](https://github.com/clickbytes/recurrent-abiogenesis/blob/4621a86e2fb3a9dd4c0e20fc80ba7355136f5b2b/research/functional-memory/reports/fm007-linked-renewal.md)

Start by checking whether specimen IDs join these measurements across time. Save the source, locator, time, identity link and uncertainties for each candidate. **A positive result** would require the lower bound on measured force to exceed the upper bound attributable to the old active material and specified environmental support. **A useful partial result** records co-observed exchange and force on one particle even if a residual core still suffices. Where the records cannot be joined, identify the missing measurement and the scope searched.

## Handoff for the next session

**2 December, documentation handoff.** The session guide, Claude entry point, this queue and the README link were prepared on `main` at `390c018` as local documentation changes. The relative links, heading anchors and both Claude imports resolved. `python tools/records.py`, `python tools/inventory.py --check` and `python -m unittest discover -s tests -v` passed (350 mapped baseline units and 12 tests). The research frontier is the unwritten FR2 protocol in Task 1.

**Simulation workspace handoff.** Built from `e883ffe` on `main`. Run `python simulations/catalog.py --json` to discover current branch variants. The workspace began with a catalog and a template. The branch-discovery test used a temporary repository with a shared model, a branch-specific model, a tag and uncommitted edits. All 13 tests passed. The proposed arrival-window pilot above is available for a future simulation task.

**Connected models handoff.** Built from `ff550d9`. The arrival pilot now runs. Use `python simulations/run.py --lang pl` and the [research status](simulations/STATUS.pl.md). At the assumed 30-minute transit and nominal 20-minute cadence, the two-frame probability is 0.5 against an illustrative minimum of 0.8. The next image-model task is to specify how occlusion, field exit and mistaken identity affect recovery on clips with known histories. The next empirical action is still the FR2 protocol in Task 1. Maintain the [coverage register](simulations/questions.json) when a new alternative, model or primary observation changes the assessment.

Update the checkpoint at the top and the affected task when work resumes. Leave the starting revision, files or outputs, command and observed result, outstanding dependency, and the next executable step. Link detailed protocols or migration handoffs here. The [agent instructions](AGENTS.md) describe how to choose checks and hand work on.
