# Cross-project findings contract

This contract lets LIFE compare the five projects without replacing a source project's records or counting repeated descriptions of one study as independent evidence.

## Record authority and output

Each project keeps its native claim, question, observation and model records as the authority. Its generated project report lives under `findings/` and follows [`schemas/cross-project-findings-v1.schema.json`](../schemas/cross-project-findings-v1.schema.json). LIFE's cross-project map links to those reports and to the underlying records. It does not copy a project finding into a new scientific claim.

The existing `clickbytes-findings/1` output remains a separate interface to the clickbytes index. Adding this contract must not remove, rename or reinterpret fields in that interface.

## Required fields

Each finding reports:

- Its stable record ID, title, source project's native status and one type: `observation`, `model_result`, `interpretation` or `conjecture`.
- Its source project's original type in `native_type`, so the cross-project category does not erase distinctions such as `assumption` or `computation`.
- The statement and the unit that was actually observed. For a model result, state the simulated entity and measured quantity instead of implying an empirical unit.
- The source record path, exact primary-source locator and a DOI, accession or other external identifier when one exists.
- The method and its version. Name the protocol, model, input release or code revision that produced the result; use `null` when the source gives no version.
- At least one limitation and the next step. A closed finding can say that no further step is open and link to its closing record.
- An `evidence_group` shared by records about the same underlying study, preparation or dataset. `null` means that the relationship has not been resolved; unresolved records must not be counted as independent support.
- A novelty value. Keep it `unknown` unless the project has a dated search record; then include that search date and record path.

The `status` field keeps the vocabulary of the source project. The cross-project index must not treat similarly named statuses as equivalent without a recorded mapping. A measured negative, a missing observation and inaccessible data remain distinct in the statement or limitations.

When a source record does not state the observed unit, primary locator or method description, use `null` for that field and explain the gap in `limits`. Do not replace missing information with a guessed value. Such a report is valid as an inventory of what the source record supports, but it does not meet the integration acceptance criterion until the missing locator or measurement is resolved.

## Generation and review

Generate the report from source records. Do not hand-edit a saved report. Each project's generator should write UTF-8 with LF endings and provide a check mode that compares the saved report with its inputs. Record the full source revision and whether the working tree was clean. A dirty source tree is not ready for a reproducible integrated result until its changes are incorporated or otherwise captured explicitly.

Before integrating a report, confirm its schema, follow its source paths to the exact primary figures, files, cells or frames, and review its evidence grouping against the other projects. A matching paper title alone does not establish a shared or independent experiment.
