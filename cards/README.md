# Overlooked-observation cards

One file per card. A card takes a single observation that two different histories could have produced, names both, says which measurement would separate them, and records whether the record that could supply that measurement exists. [Decision D-0002](../decisions/D-0002.md) states the kind and why it exists; [templates/overlooked.md](../templates/overlooked.md) is the skeleton to copy.

A card is not a place to argue. It is a place to make one unresolved thing countable, so that a reader can see how many there are and what each would cost to settle.

## The cards

| Card | Observation | Stage | Deciding record | Outcome |
| --- | --- | --- | --- | --- |
| [OC-0001](OC-0001.md) | A bright structure in rewetted soil crust with no counterpart in the dry panel | maintenance | The per-slice stack behind a published projection | no record |
| [OC-0002](OC-0002.md) | One aggregate becomes two in a published display film | formation | The film's own frames | does not distinguish |
| [OC-0003](OC-0003.md) | Three FR2 windows exceed a null whose four parameters were assumed | heredity | The well readings, if they can calibrate the null | no record |

## How to write one

When a card closes, its optional `result.summary` gives the [findings index](../findings/README.md) up to 400 characters for the observation unit, the outcome and its limit. Keep the dated prediction and full result in the card.

The order is fixed, and it is the only part of the method that cannot be repaired afterwards.

1. **Two histories first.** Each needs a name, a description, and a model under `simulations/` that can execute it. The validator rejects a card with fewer than two. If you cannot name a second history, you have a finding, not a card.
2. **The observer.** What the real study recorded: which moments, which depths, which fractions, which channels. Write what it did not record as plainly as what it did. `tools/observer.py` computes the one part of this that is arithmetic rather than judgement, namely what fraction of possible histories an observation schedule could have caught.
3. **The earliest divergence.** The first moment at which the two histories predict different things. This is what tells you which measurement to ask for.
4. **The prediction, with its own date.** Write it before you look. Commit it before you look. The date is the only part of a card that is worthless if added later, which is why the validator refuses a card without it and refuses a prediction dated after the card.
5. **Then look.** If the deciding record is missing, record the queries that failed to find it, so the next attempt starts where this one stopped.
6. **Then the result**: `distinguishes`, `does_not_distinguish` or `no_record`, written beneath the prediction without altering it.

If the measurement needs computing rather than reading, the protocol goes in `iterations/` and is committed before the computation, as [AGENTS.md](../AGENTS.md) requires of any new analysis. [plan-film-breakup.md](../iterations/plan-film-breakup.md) is the worked example: eligibility, the measurements and the decision rule, all fixed in advance.

## Checking a card

```sh
python tools/records.py cards/OC-0001.md   # prints the id, or the first failure
python tools/records.py                    # validates every record in the checkout
python -m unittest tests.test_records      # includes the rejections the validator must make
```

The validator rejects, each with a message naming the field, at least these: no prediction; a prediction with no date; fewer than two histories; a missing deciding record with no search queries; a result on a card still open; a complete card with no result; an unknown stage; a history naming a model directory that does not exist; a prediction dated after the card; two histories with the same name. It also rejects an empty list of search queries, a reading level other than `full_text`, `abstract` or `secondary`, a `source_id` with no record under `sources/`, and any field the schema does not name.

## What a card may not say

A card says which measurement would separate two histories. It does not say what happened. Nothing in a card is evidence about the world, and a card that reaches a conclusion about the world has overstepped its kind.

A card that finds a gap does not fill it. Closing the gap is separate work with its own evidence. When a card's own result is later overturned, the superseded sentence is struck through in place and dated rather than removed, so that both readings stay visible in one file.
