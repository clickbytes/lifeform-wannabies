---
schema_version: 1
kind: source
id: SRC-crustwet
title: "Migration and structural implication of cyanobacteria in biological soil crusts in response to water and particle burial"
introduced_in: M02
origin:
  - repository: "https://github.com/clickbytes/lifeform-wannabies"
    commit: eb481a659a81ac866bbc976b47a3889b3ff7363b
    path: TODO.md
    locator: "Overlooked-observation cards, 3 December 2026"
review_state: imported
bib_key: crustwet
source_type: primary_paper
url: "https://doi.org/10.1016/j.xinn.2025.100947"
availability: partly_accessible
read_depth: selected_sections
reading_log:
  - date: "2026-12-03"
    reader: "Claude session working in this repository"
    component: main_text
    extent: partial
    locator: "Data-availability statement and the list of supplementary files, on the article's open-access page (PMC12447652)"
    outcome: "Quoted the statement: \"All data are available in the main text or the supplemental information. The raw image data and the segmentation models are available upon request.\" Two supplementary files, both PDF. No accession, repository or deposit named. The rest of the article text was not read in this session."
  - date: "2026-12-03"
    reader: "Claude session working in this repository"
    component: supplement
    extent: complete
    locator: "Document S1, 12 pages, SHA-256 37d5e75d22b36b4b351adbcd352f6a75bed0dde56cc00bb4afae3e874c572c41, from the open-access mirror"
    outcome: "Read page by page. Nine supplemental figures. None is a per-slice series, a z-stack or a depth-resolved view of the field of figure 4. The only depth-containing images, the vertical reslices of figures S3 to S5, are themselves maximum-intensity stacks of ten consecutive slices. No slice index, depth value or voxel size appears. The second supplementary file was not read."
linked_data: []
identity_notes: "Li, Fang, Fan, Zhou, Yin, Melkonian and Zhang, The Innovation 6, 100947 (2025), DOI 10.1016/j.xinn.2025.100947. The imaging is X-ray microtomography; the captions of figures S4 and S5 state that the scanner software's thickness function was applied to stack maximum-intensity pixels of 10 consecutive slices."
---

## Bibliographic identity

Li, Tong; Fang, Yan; Fan, Yuting; Zhou, Xiaobing; Yin, Hui; Melkonian, Michael; Zhang, Yuanming. "Migration and structural implication of cyanobacteria in biological soil crusts in response to water and particle burial." *The Innovation* 6 (2025), 100947. DOI [10.1016/j.xinn.2025.100947](https://doi.org/10.1016/j.xinn.2025.100947). The bibliography key is `crustwet`.

## Material inspected

Two components were read on 3 December 2026, both for [card OC-0001](../cards/OC-0001.md): the data-availability statement with the list of supplementary files, read in part, and the supplementary Document S1, read page by page in full. See the reading log in the header for the locator and outcome of each.

The statement about figure 4, panels P and Q, in [life.md](../life.md) and in `analyses/soil_crust_points.json` rests on this repository's earlier reading of the published panels, which is not dated in the reading log. That reading was of the figure JPEG, not of the article's text. The full text of the article was not read, and the article's figure 4 caption was not read verbatim in the session of 3 December 2026. At this reading level the source stays below full text.

## Extracted observations

- The authors label four corresponding structures between the dry and wet panels of figure 4. The patches without a counterpart are this repository's count, not theirs.
- The panels are maximum-intensity projections over ten adjacent sections. The two histories in card OC-0001 differ in the slice a structure occupies, which the projection discards.
- The supplement holds no slice-level record of the field of figure 4 and no registration or deformation correction between wet and dry scans.

## Limitations

The raw image data and the segmentation models are available only on request to the authors, so availability is recorded as partly accessible: the article and its supplement are open, the volume data are not. Whether the second supplementary file holds anything relevant was not checked.

## Next verification

Read the article's main text and the second supplementary file, then log both. A request to the authors for the ten slices of the dry and the wet scan at the field of figure 4 is the measurement that would decide card OC-0001. Raise `read_depth` to `full_text` only after a complete reading of the main text is logged.
