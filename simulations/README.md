# Simulations across branches

Each direct subdirectory of `simulations/` holds one model. Keep its folder name stable across branches so readers can compare variants. A branch may add a new model, change an existing one or omit it. The catalog on `main` reads each branch’s committed directory tree on demand.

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

For LIFE, distinguish an observation from a model prediction by stating what the simulation assumed, what it generated and what empirical measurement could test it. A possible first model would vary the interval between images of a particle entering a field of view. The output would be the fraction of simulated arrivals whose incoming path remains visible, for comparison with the [GelCam task](../TODO.md#3-use-gelcam-to-test-how-arrival-looks-in-a-field-record).
