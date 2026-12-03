---
schema_version: 1
kind: source
id: SRC-songbreakup
title: "The deformation of marine snow enables its disaggregation in simulated oceanic shear"
introduced_in: M02
origin:
  - repository: "https://github.com/clickbytes/lifeform-wannabies"
    commit: eb481a659a81ac866bbc976b47a3889b3ff7363b
    path: TODO.md
    locator: "Overlooked-observation cards, 3 December 2026"
review_state: imported
bib_key: songbreakup
source_type: primary_paper
url: "https://doi.org/10.3389/fmars.2023.1224518"
availability: accessible
read_depth: selected_sections
reading_log:
  - date: "2026-12-02"
    reader: "Claude session working in this repository"
    component: data
    extent: partial
    locator: "Publisher's supplementary video 1 (MP4), SHA-256 61187555a5caea7bf3f46e7b59ab30182006c578c0833c87d5ff33b7b8c56033; 1,632 decoded frames; presentation layouts sampled throughout playback"
    outcome: "Checksum verified. Layouts inventoried: five diatom panels and one polystyrene sequence. Titles, species labels and text in the film announce the expected event. No events or controls were scored. The date is that of the research checkpoint in TODO.md that records this inventory."
  - date: "2026-12-03"
    reader: "Claude session working in this repository"
    component: data
    extent: partial
    locator: "Supplementary video 1, diatom section, frames 163 to 703, decoded with analyses/film_breakup.py; saved output analyses/film_breakup.json"
    outcome: "Frame-level measurement of projected area across the first eligible transition in each of five panels. Four panels held an eligible transition. The area ratio fell below the event-free null in all four, so projected area does not separate a breakup from an apparent separation (card OC-0002). The rest of the film, including the polystyrene sequence, was not measured."
  - date: "2026-12-03"
    reader: "Claude session working in this repository"
    component: data
    extent: partial
    locator: "BCO-DMO publication page https://www.bco-dmo.org/publication/917048, read after the card OC-0002 had closed; the affiliations on the Frontiers page of the article"
    outcome: "The page lists two datasets as results of this article, BCO-DMO 917040 (Odontella aurita) and 924936 (Skeletonema grethae), licence CC-BY-4.0, principal investigator Matthew Rau, data manager Amber D. York. Their abstracts say they hold particle aggregate size, morphology and fragmentation statistics. Both pages read Data not available and not validated, and neither listed any file. Not read: the full dataset pages, their Methods and Data Processing sections, the project page 875305, and the article's data-availability statement verbatim, which the reader's tool returned only as a summary. Not examined: whether either dataset covers the five panels of the film, which are not stated to be from the same runs."
linked_data: []
identity_notes: "Song, Burd and Rau, Frontiers in Marine Science 10, 1224518 (2023), DOI 10.3389/fmars.2023.1224518. The film states its own rate as 1/15 x real speed; this is the only statement of experimental timing in the public material. The supplementary video is the film of card OC-0002; the card's reading level of full text refers to that film, not to the article."
---

## Bibliographic identity

Song, Yixuan; Burd, Adrian B.; Rau, Matthew J. "The deformation of marine snow enables its disaggregation in simulated oceanic shear." *Frontiers in Marine Science* 10 (2023), 1224518. DOI [10.3389/fmars.2023.1224518](https://doi.org/10.3389/fmars.2023.1224518). The bibliography key is `songbreakup`.

## Material inspected

The publisher's supplementary video 1, read as data at two depths: a layout inventory of the whole film, and a frame-level measurement of the diatom section. See the reading log in the header for dates, locators and outcomes.

The article text is cited in [life.md](../life.md) for figure 5 and for the study-wide count of 205 breakup events (recorded in TODO.md as the paper's count). No reading of the article's text is dated in this repository, so none is logged. The source is therefore recorded at selected sections, and the extent of the article reading is not stated.

## Extracted observations

- The film's caption announces "deformation and breakup of diatom aggregates". That the panels show breakup is the authors' statement.
- The film runs at 1/15 of real speed and has no depth channel. Playback seconds are not experiment seconds.
- The 205 breakup events are a study-wide count and are not the denominator of this film. Nothing in the public material states how the five panels were chosen.
- In this repository's measurement, projected area fell across every eligible transition, so the public film alone does not separate a breakup from an apparent separation. This does not contradict the authors, who report breakup from the experiment.

## Limitations

The film is not held in the repository. Its checksum is verified before any script decodes it. The article's text has not been reviewed against the card's claims, and the polystyrene sequence was not measured, and diatom panel d held no eligible transition.

## Next verification

Read the article's main text and log it. Establish experimental timing from the article before quoting a physical duration for any film interval. Raise `read_depth` to `full_text` only after a complete reading of the main text is logged.
