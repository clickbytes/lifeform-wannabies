# Protocol: rating the ten research questions against published work

Written 3 December 2026, before any search was run for it. The owner asked that every question in [the register](../simulations/questions.json) be checked against what is known outside this repository and that each carry a rating, and left open what the rating should measure: how conclusive an answer could be, or how useful. This protocol fixes the scale, the search and the prior ratings before the search, so that the scale is not fitted to what the search finds.

## What is rated, and why not with one number

Three things are rated separately, each from 0 to 3, because they fail independently and a single score hides which one is low. A question can be central and undecidable, or decidable today and beside the point.

| Axis | 0 | 1 | 2 | 3 |
| --- | --- | --- | --- | --- |
| **Foundation**: is the question well posed against published work? | It rests on a premise that published evidence contradicts. | No published work was found that asks it. A real gap and an ill-posed question cannot be told apart. | A recognised open problem in a named field, with no agreed way to answer it. | A recognised problem with an established method or design that this repository can adopt. |
| **Decidability**: could the measurement named in the question's `next` field settle it? | No measurement is known that would separate the answers. | The measurement is defined, and nobody is known to have made it. It needs a new experiment or recording. | The measurement was made or the material exists, and it is not public. It needs a request to its holders. | Public data exist on which the comparison can be run now. |
| **Leverage**: what would an answer change? | Nothing the manuscript claims. | It calibrates an instrument or a null that other questions use. | It gates a central claim: that claim cannot be assessed in any system without it. | It is one of the four central claims of [the programme](../RESEARCH_PROGRAM.md): persistence, heredity, independent origin, contemporary origin. |

One more field is recorded beside them, `answered_elsewhere`, with the values `no`, `partly` and `yes`. A `yes` means the question as worded is closed by someone else's work and must be narrowed or retired; it is not a high rating.

The rating is of the question, not of the evidence. It never changes the register's `field` (open, partial), which by [the agent guide](../AGENTS.md) moves only with a primary observation.

## The search and its limits

For each question: two or three web searches for the named field, the established method and any dataset that would raise decidability, written down with the result. The reading depth is search results and abstracts, and each rating says so. Nothing found this way is a full-text reading, and no source record under `sources/` is created from it. A claim that something does not exist means only that these searches did not find it; the queries are kept so that the next reader can widen them.

What counts as raising a rating: a named, citable work or deposit with a URL. What a reviewer remembers without a locator raises nothing.

## Prior ratings, before the search

From what the repository already records and from general knowledge, with no search made:

| Question | Foundation | Decidability | Leverage | Expected field or method |
| --- | --- | --- | --- | --- |
| arrival | 3 | 2 | 1 | settling-velocity imaging in gel traps and in situ cameras |
| identity | 3 | 2 | 1 | particle- and cell-tracking benchmarks with annotated divisions |
| carryover | 3 | 2 | 2 | artificial selection of communities and chemical ecosystems; heritability against carryover |
| persistence | 2 | 1 | 3 | polymer exchange in gels; no joined force record expected |
| heredity | 3 | 1 | 3 | compositional and structural inheritance in synthetic protocells |
| site | 3 | 1 | 1 | reciprocal transplant designs; legacy effects in soil |
| independence | 3 | 1 | 3 | biogenicity and contamination; the shadow-biosphere argument |
| timing | 2 | 1 | 3 | interval censoring; emergence in serial-transfer chemistry |
| frequency | 3 | 1 | 2 | upper limits from null searches; estimates of the rate of abiogenesis |
| preservation | 3 | 2 | 1 | abiotic biomorphs and pseudofossils; biogenicity criteria |

Prediction: the search moves no foundation rating down, finds no question `answered_elsewhere: yes`, and moves at most two decidability ratings, upward, by finding a public dataset. If a question turns out to be answered elsewhere, or to rest on a contradicted premise, that is the most useful outcome of this exercise and is reported first.

## Where the rating lives and what enforces it

Each question in `simulations/questions.json` gets a `rating` object: the three integers, `answered_elsewhere`, a one-sentence `basis`, the `sources` it rests on as URLs, the `queries` run, the reading `depth` and the `date`. The register loader rejects a question without one, an axis outside 0 to 3, and a rating with neither a source nor a query. The generated [status report](../simulations/STATUS.md) prints it, and the README's open-threads list orders the questions by decidability and then leverage, which is the order in which work can be started. A rating is revised, with a new date, when the question's `known` or `next` field changes.

## Result, 3 December 2026

Twenty searches were run after this protocol was committed in `3969e5c`: the nineteen recorded per question in the register, and one to identify a paper on measuring heredity. The ratings, their basis and their sources are in `simulations/questions.json`; the table gives the prior beside the outcome.

| Question | Foundation | Decidability | Leverage | Answered elsewhere |
| --- | --- | --- | --- | --- |
| arrival | 3 | 2 | 1 | no |
| identity | 3 | 2 to **3** | 1 | partly |
| carryover | 3 | 2 | 2 | partly |
| persistence | 2 to **1** | 1 | 3 | no |
| heredity | 3 | 1 | 3 | partly |
| site | 3 | 1 | 1 | partly |
| independence | 3 to **2** | 1 | 3 | partly |
| timing | 2 | 1 | 3 | no |
| frequency | 3 | 1 | 2 | no |
| preservation | 3 | 2 | 1 | no |

**The prediction was wrong on foundation.** It said no foundation rating would move down; two did. It held on the rest: no question is answered elsewhere outright, and one decidability rating moved, upward.

What the search found, the most consequential first:

- **Independence is half answered for marine gels, against the case.** The field's own account is that these gels assemble without cells from polymers that phytoplankton and bacteria release. The building material is therefore biogenic, and a marine gel cannot carry the claim of independent origin of material. Only the narrower question survives, whether a capacity to transmit a trait could arise independently, and for that no agreed test was found, which is why foundation fell to 2.
- **Persistence is asked by nobody that these searches found.** Reversible assembly of gels and measurement of stickiness are each established; the joined question, adhesion of one particle across replacement of its material, was not found anywhere. Foundation fell to 1, the value that means a gap and an ill-posed question cannot yet be told apart. It is also one of the four central claims, so the lowest foundation sits on the highest leverage.
- **Heredity is not exotic.** Inheritance of structure without genes is documented in living cells, in the ciliate cortex and in prions, and chemical systems have a published heredity metric and a theory of when composition is inherited under serial dilution. What was not found is a measured parent-specific inheritance in an abiotic compartment.
- **Carryover has its control in the same laboratory's later work.** A 2024 preprint by the FR2 study's group compares transfer vials with no-transfer controls, the comparison whose absence closed card OC-0003 as `no_record`. That sharpens W-06 in [WAITING.md](../WAITING.md) and does not replace it. No treatment of physically transferred material as a confound of parent-offspring regression was found in the community-selection literature.
- **Identity can be started now, on other specimens.** The tracking benchmarks publish annotated ground truth with divisions. A blinded comparison against known events needs none of the film's missing answer key if it is run on those data first.

Not found, and reported as not found by these searches only: a numeric upper bound on a present-day rate of abiogenesis, a blinded false-positive rate for fossils against abiotic look-alikes, a study separating first appearance from first detectability in serial-transfer chemistry, and a public image sequence showing particles on their way into a gel trap.

The ratings rest on search results and abstracts. Each of the findings above names work that has not been read here in full, and none is a source record. Reading the works behind the two lowered ratings is the first thing a later session should do before either question is reworded.

## Extension to cards and owner items, 3 December 2026

The owner decided (W-07) that cards and the items of [WAITING.md](../WAITING.md) carry the same three axes. The anchors below were written and committed before any card or item was rated. The letters keep their meaning: F is how firmly the thing stands, D is whether what it names could settle it, L is what settling it would change. No search is needed for these ratings; each is read from what the card or the row already records, and a rating that cannot be read from there is a fault in the card or the row.

| Axis, for a card | 0 | 1 | 2 | 3 |
| --- | --- | --- | --- | --- |
| **Foundation** | The observation cannot be reproduced from anything kept here. | The observation rests on a secondary reading or on material with no checksum. | The observation is on pinned material, and one history has no model that runs on the card's own data. | The observation is on pinned material and both histories name a model that runs. |
| **Decidability**, of the deciding record | No record is known that could separate the histories. | The separating measurement is defined, and nobody is known to have made it. | It was made and is not public: a request is needed. | It is public. |
| **Leverage** | Changes nothing the manuscript claims. | Calibrates an instrument or a null. | Gates a central claim in one system. | Decides a central claim in one system. |

A card's decidability is rated as it stands after its result: a card closed as `no_record` because the deciding material is held by its authors is a 2, and one whose deciding measurement nobody is known to have made is a 1.

| Axis, for an owner item | 0 | 1 | 2 | 3 |
| --- | --- | --- | --- | --- |
| **Foundation**, of the ask | It contradicts a rule of this repository. | It is speculative: nothing invites it. | It is reasonable and uninvited. | It is invited by a public statement of the party asked, or lies wholly within the owner's own repository. |
| **Decidability**, of a yes | A yes settles nothing. | A yes only opens further work. | A yes settles the matter if another party holds the material and agrees. | The owner's answer settles it by itself. |
| **Leverage** | Housekeeping. | It changes how work is done or ordered. | It would close a card or move a question's evidence. | It bears on one of the four central claims. |

Where the rating lives: in a card's front matter as `rating`, with the three integers, a one-sentence `basis` and a `date`, required by the schema; in WAITING.md as a `Rating` column written `F3 D2 L2`, whose basis is the row's own "Why it matters". The README's open threads show the stamp and order each group by decidability and then leverage.

### Ratings given under the extension

Committed after the anchors, in a separate commit. Cards: OC-0001 F3 D2 L1, OC-0002 F3 D1 L1, OC-0003 F2 D1 L2, each with its basis in the card's front matter. Owner items: W-01 and W-02 F3 D2 L2, W-03 F3 D3 L0, W-04 F3 D3 L1, W-05 F3 D3 L2, W-06 F2 D2 L2. W-06 has the only foundation below 3 among the owner items: the two letters already drafted answer an invitation in each article's data statement, and no such statement has been read for the vesicle study.

## Reading for the two lowered ratings, 3 December 2026

The owner decided (W-08) that `independence` and `persistence` be reworded, after the works behind their ratings were read in full. Five were requested through a fetch agent, which returns its report and not the page; three loaded and were read whole except their reference lists, and two returned a browser check instead of the article. The quotations below are as the agent reported them, with the section it named.

| Work | Read | On the source of gel-forming polymers | On exchange of a gel's material | On adhesion |
| --- | --- | --- | --- | --- |
| Hansell and Orellana 2021, *Gels* 7(3):128 | in full | "assemble spontaneously from marine dissolved biopolymers" (Introduction); "freshly produced, phytoplankton-derived DOM" (section 7). No abiotic source named. | "reversible volume phase transitions" (section 8), which concerns volume; the review itself asks "what are the kinetics of polymer assembly, in situ?" No exchange rate. | nothing |
| Engel and colleagues 2020, *Frontiers in Marine Science* 7:405 | in full | "The origin of the polysaccharides contributing to TEP formation is biological production." (Introduction) No abiotic source named. | Fragmentation and dispersion are named as reducing gel size. No equilibrium and no turnover time. | Stickiness enters as a parameter of coagulation; it is not measured. |
| Santschi and colleagues 2021, *Gels* 7(3):83 | in full | "Exopolymeric substances (EPS) from various marine microbes are one of the major sources for marine microgels." (Abstract) Terrestrial humic substances are named as components of natural organic matter, not as forming gels abiotically. | Dispersants can disperse existing microgels; cation exchange across a gel is described, polymer exchange is not. | The protein-to-carbohydrate ratio is "an indicator of attachment propensity"; section 1 states that "there is no available direct measurement for these properties for natural EPS gels." |
| Bar-Zeev and colleagues 2012, *PNAS* (PMC3384133) | **not read**: the page returned a browser check | | | |
| Chen and colleagues 2015, *PLoS ONE* (PMC4340923) | **not read**: the page returned a browser check | | | |

One correction to the first pass: the third work was recorded there as a study of stickiness. It is a review of how marine gels interact with pollutants; it cites the magnetic-tweezers method and reports no measurement of its own.

None of the three asks whether a property of one gel persists while its material is replaced, and none uses the words memory, template or inheritance of a gel.

**What changed in the register.** `independence` now asks whether a capacity to transmit a trait could arise without descending from an organism where the material is already biological; its `known` field records the three reviews. Its rating is unchanged at foundation 2, now on a full reading for the material half. `persistence` now asks whether a gel that has exchanged its polymers still differs in adhesion from a freshly assembled gel of the same composition, which is a comparison with a control and is the test the manuscript already proposed. Its foundation stays at 1: the question is well posed as reworded, and the reading found that neither half of the comparison has been measured for a natural gel, and found nobody asking it. Both ratings carry a new depth statement. Chin and colleagues 1998 and the two unread works remain to be read; no source record under `sources/` was created from this reading.

## What the rating cannot say

That a question is important in any sense beyond this manuscript's argument, or that a high decidability means the answer will be favourable. And it is one reviewer's reading of search results on one day.
