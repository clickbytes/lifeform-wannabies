# Protocol: map evidence across the five projects

**Written:** 4 December 2026  
**Status:** protocol for a repository-record audit; no new experiment or computational measurement is performed here. Primary source text may be opened to resolve a locator.

## Question

Across the five connected projects, which existing records bear on the steps from formation through maintenance and heredity to lineage, and which measurements or source links are still missing? The map must separate evidence about isolated steps from evidence that joins them into a continuous history.

## Observation unit

Use the unit the source study actually observed: one field/specimen, preparation, well, tracked particle, culture, or sequencing run. For a simulation, use the configured model run and report the simulated entity and quantity. A paper, claim, clue, card, plotted point, or image is not an independent biological replicate by itself.

## Prior knowledge and input versions

The starting inventory is the five local reports linked from [`findings/cross-project-index.json`](../findings/cross-project-index.json), generated from these repository revisions: LIFE `fa3a4bc09f28f653e7fd938947da940469518f98`; Origins `7eb73aed8ab06aa130589b0d7594865f4e7a761c`; Recurrent Abiogenesis `af7b51fa838d85ccc640a9ecce93f028dfd05a72`; photogranule supplement `f04e7422acd7155e80c25ea7332ce6bfac5e29cf`; and Fate of Carbon `c3cae0d8c5dd194541cf162a5e27ac31fed6b510`. Every source report marks its worktree dirty. The index stores each report's SHA-256; it is the pinned input for this map. The report revision does not imply that dirty working-tree evidence is present at that commit.

The LIFE cards and the existing Origins audit have already been read. The photogranule synthesis and its SRC-002 evidence review are also present in a dirty worktree. This is a source-record synthesis, not a blind test or a new estimate. The prediction below is recorded after that preflight reading and is not represented as prospective.

## Eligibility

Include a record only when it bears directly on one of the four transitions, on an alternative explanation that could mimic one, or on a measurement needed to separate those explanations. Prefer a native protocol, result, observation card, source audit, or question over a generated summary. Exclude unrelated claims even when they share a paper or DOI.

For every included item, record its stage, project-native record, actual observation unit, exact primary-source or model-output locator, method/version, result state, limitation, and next discriminating measurement. If the native record does not provide a locator or unit, mark the gap. A DOI, paper title, abstract, or source-record path alone is not a figure/series locator.

## Status vocabulary

- **Measured:** the specified quantity was observed at the stated unit and locator.
- **Model only:** a result comes from a stated synthetic model run and is not an empirical observation.
- **Missing measurement:** the study or public source does not contain the required quantity.
- **Inaccessible:** the record is known to exist, but the inspected route does not make it available.
- **Not inspected:** the relevant source/data were not read or checked; this is not a negative result.
- **Measured negative:** the specified measurement was made and the stated effect was absent under that protocol.

Do not substitute one status for another. Do not count matching publication identifiers as independent studies or as proof of a shared dataset. Group evidence only after the underlying preparation, dataset, or sample relationship is established.

## Comparison and prediction

The competing histories are the stage-specific alternatives already named in the source records: material formed versus arrived or was already present; a property persisted versus was recreated or exposed by the observer; a trait was inherited versus carried by old material or producer identity; and a lineage began in place versus descended from an already known lineage. Do not force them into one universal binary comparison.

**Prediction after preflight:** records will cover several separate processes, but no available record will join nonliving feedstock, maintained function, copying, inheritance, and a continuing lineage in one observed history. At least one plan-relevant item will remain model-only or lack a distinguishing measurement at each of the lower transitions. The map will say where this prediction cannot be assessed because a source locator or access route is absent.

## Analysis and decision rule

1. Select the records by the eligibility rule; group reports that refer to the same underlying source only when the source record supports that grouping.
2. Read the native record and follow the stated primary locator where available. Do not infer a figure, sample ID, unit, or method from a title or a shared DOI.
3. Assign one or more stages only when the measured or simulated process warrants it. Keep a result about an endpoint separate from a result about transition between endpoints.
4. Report whether each stage has measured observations, model results, missing measurements, inaccessible data, or only uninspected leads. State the actual independent unit and any calibration/validation boundary.
5. The map is acceptance-complete only when each included claim has a concrete primary locator or a documented reason it is ineligible as evidence, and all unresolved cross-project groupings remain visible. Missing observations are never coded as zero.
