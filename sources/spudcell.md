---
schema_version: 1
kind: source
id: SRC-spudcell
title: "A chemically defined synthetic cell capable of growth and replication"
introduced_in: M02
origin:
  - repository: "https://github.com/clickbytes/FORMULA-OF-LIFE"
    commit: 069097f983f2067a735bc38dfffda27fe3a75f68
    path: sources/S-0008.md
    locator: "Recorded in the sibling project on 7 December 2026, and brought here because it bears on the missing measurement named by OC-0003"
review_state: imported
bib_key: spudcell
source_type: primary_paper
url: "https://doi.org/10.64898/2026.07.01.735724"
availability: accessible
read_depth: full_text
reading_log:
  - date: "2026-12-07"
    reader: "Claude session working in the sibling project FORMULA-OF-LIFE"
    component: main_text
    extent: complete
    locator: "The bioRxiv article page as the author saved it on 7 December 2026 (archive sha256 98097cbb332071eb...), read from the abstract to the end of the references"
    outcome: "Read for the inheritance of a multi-part genome through repeated division. The figures and tables are images on that page and their data points were not read: Table S6 (genome composition), Table S8 (plasmid concentration to copies per compartment) and Figure 3o (how many of the seven plasmids each cell held) are the ones this repository would need."
  - date: "2026-12-07"
    reader: "Claude session working in the sibling project FORMULA-OF-LIFE"
    component: supplement
    extent: partial
    locator: "The supplementary-material page of the same preprint, saved in the same archive"
    outcome: "Read for the captions of the supplementary figures and the list of supplementary tables. The tables themselves are images and were not read as values."
linked_data: []
identity_notes: "Gaut, Deich, Cash, Hoog, Engelhart and Adamala, bioRxiv preprint, DOI 10.64898/2026.07.01.735724, posted 2 July 2026, not peer reviewed. The pages carry the publisher's notice that all rights are reserved and no reuse is allowed without permission, so no copy of the text is held in this repository and the record below is in this project's own words. The unit measured is a single cell, not a well: cells were diluted to single-cell samples and every plasmid quantified in each, which is the opposite of the limit this repository records for its own vesicle wells."
---

## Bibliographic identity

Gaut, Nathaniel J.; Deich, Christopher; Cash, Brock; Hoog, Tanner; Engelhart, Aaron E.; Adamala, Katarzyna P. "A Chemically Defined Synthetic Cell Capable Of Growth And Replication." bioRxiv preprint, posted 2 July 2026, version 1. DOI 10.64898/2026.07.01.735724. Not peer reviewed. Competing interest declared by the authors: a provisional patent application has been filed.

## Material inspected

The article page and the supplementary-material page, as saved by the author on 7 December 2026 and read the same day in the sibling project FORMULA-OF-LIFE, where this source is recorded with the same reading. Nothing was read from the figures or tables themselves, which are images on those pages.

## Extracted observations

Taken for what this repository is missing, and for nothing else.

- A liposome holds a genome of about 90 thousand base pairs split across **seven plasmids**, every one of them needed for the cycle, together with a defined cell-free expression system. One generation is a 12-hour incubation at 30 degrees with small feeder vesicles, then division, then fresh feeders.
- The feeder vesicles carry the enzymes, the ribosomes and the lipids, and no DNA. The cell cannot make its own ribosomes, which the authors state.
- After five generations, **every plasmid was quantified in single cells, and 30 percent of the cells analysed held all seven**. The authors note that this happened with no cytoskeleton and no mechanism for segregating DNA.
- The same cells were read at each of generations three, four and five, and a counting oligonucleotide carried in the feeders shows which cells had fused at every round: 78 cells carried the full-length product of three generations, 67 of four, 59 of five.
- Removing the feeders by dialysis after each generation did not significantly change the DNA or the messenger RNA measured after five generations. No leakage of plasmid, messenger RNA or ribosomal RNA was detected after five generations. Fusion between two cells, as against a cell with a feeder, was looked for and not found.

## Limitations

A preprint, not peer reviewed. The cell is built: its genome is assembled from *Escherichia coli* and phage genes, its machinery is purified, and the mutation under selection was introduced rather than arising, which the authors say plainly. So it is not an observation of anything natural and it supports no statement about microgels or about natural vesicles.

The numbers this repository would most want are the ones not read: the copy number per plasmid per cell (Table S8) and the distribution of how many of the seven plasmids each cell held (Figure 3o). Without them the 30 percent is a single figure with no spread, and the share cannot be compared with a copy-number law.

## Next verification

Read Table S8 and Figure 3o as values, which needs a person to open the saved files, and record the copy number and the distribution. Then the share holding a complete genome can be set against the share of wells that track their donor in the FR2 data, as two measurements of the same quantity in two materials — a comparison this repository cannot make from its own wells, because a well holds a population and this study measures one cell at a time.
