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

## What the rating cannot say

That a question is important in any sense beyond this manuscript's argument, or that a high decidability means the answer will be favourable. And it is one reviewer's reading of search results on one day.
