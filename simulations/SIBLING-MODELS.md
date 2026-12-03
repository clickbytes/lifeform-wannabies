# Models in the author's sibling repositories

This list is maintained by hand. It is not generated and is not checked against the sibling repositories. It points to models; no code or result is copied here, and none of these models is registered in [questions.json](questions.json) or run by `run.py`. Paths were checked on 3 December 2026 against local checkouts.

## `clickbytes/recurrent-abiogenesis` (checkout `D:\Git\life`)

- `simulations/fragment-inheritance/`: asks which observation would separate a trait carried by transferred living filaments, one carried by an inherited sheath, and recolonisation from a shared pool, after a cryoconite granule breaks. Synthetic inputs.
- `simulations/granule-growth-or-sorting/`: asks whether size-fraction means can separate aggregation that favours carbon-rich particles from carbon added inside growing cryoconite granules. Synthetic inputs.
- `simulations/persistence-through-exchange/`: asks which measurement separates an object that keeps a function while its material is replaced from an object that ended and was replaced by a similar one. Synthetic inputs. Its README does not mention cryoconite.
- `simulations/sampling-cadence/`: asks how the hour of a daily observation changes the chance of seeing a recurring signal once or twice. Not among the three models named below, but present.
- `analysis/obelisk_cohort_followup.py`: an obelisk cohort analysis of what per-run counts say about a first detection (its docstring cites F1 to F6 of Q-001). This is an analysis of data, not a simulation.

The author described three cryoconite models "under `analysis/` and `simulations/`". Three models exist under `simulations/` that concern the cryoconite thread, and the first two above name cryoconite. No cryoconite model script was found under `analysis/`; the only cryoconite mentions there are in `analysis/README.md` and `analysis/contemporary-origins.md`, which describe the `simulations/` models.

## `clickbytes/recurrent-abiogenesis-supplement` (checkout `D:\git\life-3`)

- `simulations/recovery.py`: generates illustrative post-breakup activity trajectories as CSV for each explanation in that repository's Supplement S1. Its README says the parameters encode the proposed explanations and have no empirical fit.
- Simulation plan for release v0.4: no separate plan file was found. The plan exists as the v0.4 row of the edition table in `README.md` (reanalysis of eligible paired records, and simulation of delayed first readings, sparse sampling and error), and `research/tasks.md` records that this simulation was not yet written.
