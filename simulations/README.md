# Simulations across branches

Each direct subdirectory of `simulations/` holds one model. Keep its folder name stable across branches so readers can compare variants. A branch may add a new model, change an existing one or omit it. The catalog on `main` reads each branch’s committed directory tree on demand.

## What have we found?

Open the [research status](STATUS.md) for a plain-language answer, scientific terms, available and missing models, and the next observation for each question. The four central claims are persistence, heredity, independent origin and contemporary origin. Each needs its own observation and all four must be linked to the same history to support the project's main claim. The [coverage register](questions.json) records the current reading and the manuscript revision assessed.

Run `python simulations/run.py --coverage` from the repository root to regenerate the report. Save its UTF-8 output to `simulations/STATUS.md` when the register or the set of implemented models changes. Add `--json` for agent consumption. The register covers the current programme and can grow as new alternative explanations are identified.

The first runnable example asks how often a camera could see two positions along an incoming particle's path. Run `python simulations/run.py`. An assumed 1,800 µm path and 1 µm/s speed give 1,800 s of visibility. For images spaced 1,200 s apart, 50% of random entry times yield two frames. The illustrative target is 80%. Keeping the path and speed fixed while shortening the interval to 600 s gives 100%. Calibration in natural water needs actual timestamps, visible path lengths, speeds and a count of identifiable arrivals. [Scenario](arrival-example.json) · [Transit model](path-transit/README.md) · [Camera model](frame-capture/README.md)

## Coverage by research step

The [coverage table](COVERAGE.md) places each model on the programme's four steps (formation, maintenance, heredity, lineage) and lists the steps with no model, or with no model run on data. Each model's stage, the two histories it separates and the data it was checked on are recorded under `models` in [questions.json](questions.json). Regenerate the table after editing that object with `python simulations/catalog.py --coverage > simulations/COVERAGE.md`; `tests/test_coverage.py` fails if the saved file differs. Models in the author's other repositories are listed by hand in [SIBLING-MODELS.md](SIBLING-MODELS.md).

## Run the full suite

Run `python simulations/run.py --all` from the repository root. Save its UTF-8 output to `simulations/RESULTS.md` when a result changes. Add `--json` for full values, units, upstream inputs, hashes and decision thresholds. Twelve models now have eleven example scenarios covering ten questions. The heredity question has a force-bound example and an interactive [microgel chamber](microgel-chamber/README.md). Launch the latter with `python simulations/microgel-chamber/app.py`, or build its [native Go window](microgel-chamber/README.md#run-the-native-chamber), which is checked against the Python model. [Result table](RESULTS.md) · [Design of the original suite](../iterations/plan-simulation-suite.md) · [Chamber comparisons](../iterations/plan-microgel-chamber.md)

The full suite needs Python 3.10+ and NumPy 1.22+ for the FR2 null. The other models use the standard library. The FR2 scenario uses a small versioned extract of the real well maps and readings. The other examples use hypothetical parameters with their sources and assumptions recorded in each scenario. Run one case with `python simulations/run.py --scenario simulations/NAME/example.json`; the original arrival example is at `simulations/arrival-example.json`.

## What to validate next

| Priority | Model family | Information the next model or test needs |
| --- | --- | --- |
| First, for images | Tracking recovery | Mark unique events in the inventoried film panels, account for repeated views, then measure independent readers' correct, mistaken and unscorable calls at each window length. |
| First, for the FR2 analysis | Well carryover | Estimate optical error and transfer variability from independent measurements. Repeat the adjusted family holdout on a second series with matched pre-feed and endpoint readings. |
| Next, for persistence and heredity | Residual core, site memory, descendant trait | Bound the force a residual core can supply. Use a material/site swap to estimate the contribution of the environment. Compare descendant traits across independent families with those bounds. |
| Next, for timing and origin | Source attribution and onset history | Compare local formation, incoming particles and activation of material already present. Identify records that can separate these histories and cases where the same observations fit several histories. |
| Once recovery is calibrated | Effective exposure | Combine event eligibility, duration, sampled volume and conditional detection efficiency. Test sensitivity to dependence and a detection efficiency approaching zero before interpreting a null count. |
| Fossil collections | Preservation and sectioning | Use co-registered observations of known mineral and biological material to estimate how frequently the preparation and imaging procedure gives the wrong classification. |

Transit duration feeds camera sampling, then tracking recovery and effective exposure. Residual core and site memory both supply bounds to the descendant-trait model. Source attribution supplies weights for the onset-history calculation. The FR2 calculation compares a passive null on the fixed well genealogy with observed held-out prediction errors. The preservation model reports false-positive and true-positive rates for matched sections. Each package README gives equations, boundary cases and the field controls needed for calibration. Add newly uncovered questions to the register even when no feasible model or field dataset exists.

## Connect model parameters

The runner works on the current checkout. Each participating folder contains a trusted Python `model.py` with `INPUTS` and `OUTPUTS` dictionaries mapping port names to `(scientific_quantity, unit)` pairs, and a `simulate(**inputs)` function returning a dictionary of finite scalar outputs. Keep observational units in the quantity name when they affect interpretation. Register the model folder under the relevant question in [questions.json](questions.json). One model can contribute to several questions.

Copy [arrival-example.json](arrival-example.json) to try a scenario. For a literal input, give its value, unit, source and basis (`assumed`, `nominal` or `measured`). For a connection, use an object such as `{"from": "path-transit.duration"}`. The runner resolves dependencies independent of file order and checks both quantity and unit. A camera interval and a transit duration are both in seconds but have different meanings. Model any required conversion explicitly.

Set the scenario question and one inclusive bound (`at_least` or `at_most`) before the run. Execute `python simulations/run.py --scenario PATH --json` to capture inputs, upstream references, output values, the choice of threshold, hashes of the scenario and model files, and the empirical assessment. Record the branch and full commit with the report. The human report answers whether the model meets the criterion. Updating the empirical verdict requires a source review of the relevant observation. The branch catalog remains available for locating variants before choosing a checkout.

## Find a simulation

Run these commands from the repository root with Python 3 and Git. The default listing covers local branches and locally available remote-tracking branches. It does not change the checkout or contact a remote.

```sh
python simulations/catalog.py
python simulations/catalog.py --json
python simulations/catalog.py --ref main
```

Use `git fetch origin` when you need newer remote branch tips. For a known tag or commit, pass it to `--ref`. For work still uncommitted in the current checkout, use `git status --short -- simulations/`. Branches created before the framework can use the same directory layout. Their models become visible from `main` as soon as the branch commits are available locally.

Each listing gives the branch and its commit, then the path and Git tree ID of each simulation. Equal tree IDs mean identical committed contents under that path, even if the branches differ elsewhere. Dependencies elsewhere in the repository are pinned by the **commit**. Use the full IDs from JSON when handing off a result. To inspect a model from another branch, substitute the IDs and folder reported by the catalog:

```sh
git show <commit>:simulations/<model>/README.md
git diff <commit-A> <commit-B> -- simulations/<model>/
```

## Add or change a model

1. On the working branch, create `simulations/<model>/` with a descriptive name such as `arrival-window`. Copy the [model README template](TEMPLATE.md) to that directory as `README.md`. A planned model can start with the question and its next action.
2. Keep the model code and small versioned inputs alongside that README. Document assumptions, parameters and units. For a stochastic model, record the random seed and a check suited to its variability.
3. Give one command runnable from the repository root, its dependencies and a check with an expected outcome. Put disposable outputs in the ignored `build/simulations/<model>/`. Keep small reference results with the model when they are needed to verify a run.
4. On handoff, record the branch, commit, model path, command, check outcome and next step. Link the entry in [TODO.md](../TODO.md) when it advances an open task. A result cited from `main` should point to a revision retained by a merged commit or tag so it can still be found after a working branch is deleted.

The [GelCam task](../TODO.md#3-use-gelcam-to-test-how-arrival-looks-in-a-field-record) describes the empirical comparison for the first simulation chain.
