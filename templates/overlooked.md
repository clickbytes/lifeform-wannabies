---
schema_version: 1
kind: overlooked  # Fixed value for this record type.
id: OC-0000  # OC- and four digits; one file per card in cards/.
title: Example — replace before importing  # One line naming the observation and the question.
date: '2000-01-01'  # Date the card was written. The prediction may not be later.
stage: formation  # Research-programme axis: formation, maintenance, heredity or lineage.
status: prediction_registered  # prediction_registered while open; complete once result is filled in.
observation:
  statement: Replace with what is visible.  # What the study shows, in the study's own terms.
  source_id: SRC-example  # Existing source record (SRC-<bib_key>).
  locator: Fig. 1, panel A  # Figure, table, frame or page where it is visible.
  reading_level: abstract  # What was read: full_text, abstract or secondary.
  found_in_source: false  # true only if the statement is in the source itself, not inferred.
  # reading_note: Replace with how the source was read and what was not read.  # Optional.
histories:  # At least two. Each must be executable by a model under simulations/.
- name: history-a  # Short name used elsewhere in the card.
  description: Replace with the sequence of events this history asserts.  # What happened before the observation.
  model: residual-core  # Directory name under simulations/ that can run it.
- name: history-b
  description: Replace with the competing sequence of events.
  model: onset-history
observer:  # What the real study recorded. Write "none recorded" where it recorded nothing.
  moments: Replace with the times at which the study looked.  # Time points or intervals.
  depths: Replace with the positions or depths examined.  # Where in the sample or column.
  fractions: Replace with the fractions or subsamples examined.  # Size classes, splits, subsets.
  channels: Replace with the measured channels.  # Signals, stains, wavelengths, counts.
earliest_divergence: Replace with where the histories first predict different things.  # Earliest observable difference.
deciding_record:  # Either state: available (set reference) or state: missing (set missing and search_queries).
  state: missing  # available or missing.
  missing: Replace with the record that would decide between the histories.  # Required when missing.
  search_queries:  # Required when missing, at least one. The queries actually used.
  - replace with a search query
  # reference: Replace with a file, figure or channel in this repository or a named public source.  # Use instead of missing and search_queries when available.
prediction:  # Required always. Written before the deciding record is read.
  text: Replace with what each history predicts the deciding record will show.  # The commitment.
  date: '2000-01-01'  # Date the prediction was registered; not later than the card date.
rating:  # Required. Anchors in iterations/plan-question-ratings.md; re-rate with a new date when the result arrives.
  foundation: 0  # 0 to 3: how firmly the observation and its two histories stand.
  decidability: 0  # 0 to 3: whether the deciding record exists and is public.
  leverage: 0  # 0 to 3: what settling the card would change.
  basis: Replace with one sentence that gives the reason for the three numbers.
  date: '2000-01-01'  # Date of the rating.
# result:  # Add when status becomes complete; it must be absent while the card is open.
#   outcome: no_record  # distinguishes, does_not_distinguish or no_record.
#   text: Replace with what the deciding record showed against the prediction.  # The outcome in words.
---

## Observation

<!-- What is visible, where, and how the source was read. -->

## Histories

<!-- Each history in a few sentences, with the model that runs it. -->

## What the observer recorded

<!-- Moments, depths, fractions and channels, and what was not recorded. -->

## Earliest divergence

<!-- The first point at which the histories predict different things. -->

## Deciding record

<!-- The record that decides, or the search for it and why it is missing. -->

## Prediction

<!-- The dated prediction, written before the result. -->

## Result

<!-- Fill in when complete: the outcome and what it implies for each history. -->

## If no cause can be named

**(vocabulary of likeness, 4 December 2026)** The card may close as *unresolved* when no cause of likeness can be named ([shared vocabulary, Section 5](https://github.com/clickbytes/recurrent-abiogenesis/blob/research/vocabulary/docs/VOCABULARY.md)). List the causes excluded, with the method for each, and the causes not excluded, from: I homology, II xenology, III homoplasy, IV abiotic mimicry, V method artefact, VI catalogue and time artefact. Then name the measurement that would decide between the histories, with its limit, and the result that would move the card to a named cause or to dropped.
