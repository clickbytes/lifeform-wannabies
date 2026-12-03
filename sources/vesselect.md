---
schema_version: 1
kind: source
id: SRC-vesselect
title: "Prebiotically plausible vesicle populations can respond to selection for greater turbidity via emergent cooperative dynamics"
introduced_in: M02
origin:
  - repository: "https://github.com/clickbytes/lifeform-wannabies"
    commit: e899eb932b00d48991b007572ee5e63a11e5a0c1
    path: TODO.md
    locator: "Overlooked-observation cards, 3 December 2026"
review_state: imported
bib_key: vesselect
source_type: primary_paper
url: "https://doi.org/10.1021/acs.langmuir.6c00275"
availability: accessible
read_depth: metadata
reading_log:
  - date: "2026-12-03"
    reader: "Claude session working in this repository"
    component: data
    extent: partial
    locator: "simulations/well-carryover/fr2.csv, the repository's extract of the FR2 log of the Dryad dataset vesdryad (DOI 10.5061/dryad.fbg79cp99, version 422652): 2112 rows, both arms, generations 0 to 10, 96 wells each, with parent, endpoint and pre-feed absorbance"
    outcome: "Read as the input of the model well-carryover and of the card OC-0003. The agreement of the extract with the workbook is recorded by simulations/well-carryover/prepare.py --check in an earlier session, and was not run in this one because the workbook is not in the checkout. The article's own text was not read in this session; what the card says about the study's design comes from this repository's model README and its earlier reading."
linked_data: []
identity_notes: "Sokolskyi and Baum, Langmuir 42, 17787-17795 (2026), DOI 10.1021/acs.langmuir.6c00275; the data are the Dryad dataset of the same authors, bibliography key vesdryad. The wells hold populations of vesicles, not single vesicles, and the readings are absorbance of the whole well, so a statement about a well is not a statement about a vesicle."
---

## Bibliographic identity

Sokolskyi, Tymofii; Baum, David. "Prebiotically Plausible Vesicle Populations Can Respond to Selection for Greater Turbidity via Emergent Cooperative Dynamics." *Langmuir* 42 (2026), 17787-17795. DOI 10.1021/acs.langmuir.6c00275. The data are archived on Dryad, DOI 10.5061/dryad.fbg79cp99, version 422652.

## Material inspected

The extract `simulations/well-carryover/fr2.csv`, read for [card OC-0003](../cards/OC-0003.md) and for the model that [the card](../cards/OC-0003.md) calibrates. Nothing from the article's text was read in this session.

## Extracted observations

- Each of the two arms, a drift arm and a selection arm, holds 96 wells at each of eleven generations. At each transfer a well receives material from one donor; every donor of a generation has two recipients.
- Two readings are kept per well: an endpoint absorbance and, for generations 1 to 9, a reading after the transfer and before feeding. Generation 10 has no pre-feed reading, which is why two of the eighteen windows are excluded.
- The unit is a well. A well holds an unknown number of vesicles and the readings do not follow any one of them.

## Limitations

Read depth is recorded as metadata because the article was not read here. Any claim about what the authors found or concluded needs a reading of the article.

## Next verification

Read the article's methods for how the pre-feed reading was taken and what error it carries. That is the measurement the calibration in [the protocol](../iterations/plan-fr2-calibration.md) can only infer from the readings themselves.
