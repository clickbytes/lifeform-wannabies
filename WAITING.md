# Waiting on the owner

Everything here is a decision or an action that only the repository owner can take, and that no amount of further work in this repository can replace. It is the one place to look. A session that finds such a thing adds it here instead of leaving it in a paragraph of [TODO.md](TODO.md), where it is lost among the work that can be done without anyone.

Nothing in this list is done on the owner's behalf. A draft letter is a draft; nothing is sent, tagged, released, merged or deleted because it is listed here. When an item is decided, move it to the table of closed items with the date and the answer, and if the answer changes how the repository works, record it as a decision under [decisions/](decisions/).

## Open

The last column rates each item from 0 to 3 on three axes fixed in [the rating protocol](iterations/plan-question-ratings.md): F, how well founded the ask is; D, whether a yes settles the matter; L, what it unlocks.

| Id | What is asked | Why it matters | What each answer unlocks | If it stays open | Rating |
| --- | --- | --- | --- | --- | --- |
| W-01 | Write to the corresponding author of the soil crust study, Yuanming Zhang, using [the draft](correspondence/crust-authors.md), addressed from the article's own correspondence line. | [OC-0001](cards/OC-0001.md) closed with no public record. The deciding material, the slices behind figure 4P-Q, was measured and is available on request by the article's own data statement. | Yes: the card can be settled directly, one of its two histories either fits the slices or does not. No: it stays `no_record` and nothing else here can change that. | The card stays as it is. | F3 D2 L2 |
| W-02 | Write to the corresponding author of the marine snow film, Matthew J. Rau, using [the draft](correspondence/song-authors.md), and optionally to the data repository about two linked datasets that read "Data not available". Check the address on the article page before sending. | [OC-0002](cards/OC-0002.md) closed as `does_not_distinguish` because the public film has no conserved quantity. A recording with two focal planes or a calibrated intensity scale would give one. Two BCO-DMO datasets linked to the article, which the card's first searches missed, may also hold per-aggregate measurements, and the draft asks about them. | Yes: the card's outcome can change, and the reading study of [Task 2](TODO.md#2-test-what-a-shortened-film-reveals-about-a-known-breakup) gets an answer key that is not the caption. No: Task 2 cannot be scored against anything but the caption. | Task 2 stays blocked. | F3 D2 L2 |
| W-03 | Delete the merged remote branches `native-chamber-and-gel-network` and `overlooked-cards`. | Both were merged into `main` on 3 December 2026, pull requests #1 and #2, and contain nothing `main` does not. | Yes: a shorter branch list. No: nothing, they are harmless. Their commits stay reachable from `main` either way. | They stay. | F3 D3 L0 |
| W-04 | Compact [TODO.md](TODO.md): move the closed entries to `iterations/` and leave two sentences each. | The file is read in full at the start of every session and has grown to about nine thousand words, most of it closed work. | Yes: faster, cheaper sessions. No: nothing breaks. | It keeps growing. | F3 D3 L1 |
| W-05 | Decide whether, when and from which account to send W-01, W-02 and W-06. | Nothing is sent by any session. The drafts carry the recipients' public addresses and leave the sender fields empty, because those are yours. | Yes: you send them, and the answers go through the usual order of work, protocol before the data are opened. No: the cards stay as they are. | Nothing is sent. This is the default. | F3 D3 L2 |
| W-06 | Ask the authors of the vesicle-population study (Sokolskyi and Baum, Langmuir 2026) how the pre-feed reading was taken and whether repeated optical readings of the same well exist. | [OC-0003](cards/OC-0003.md) closed as `no_record`: the readings in the public extract cannot calibrate the null's measurement error, because the pre-feed reading carries variation of its own. An independent estimate of that error would let the null take it from a measurement. | Yes: the card's question can be asked again with a measured error. No: it stays `no_record`. No draft yet and no address recorded; both come from the article page. | The card stays as it is. | F2 D2 L2 |

## Closed

| Id | What was asked | Answer | Date |
| --- | --- | --- | --- |
| W-00 | Merge pull requests #1 and #2, in that order. | Merged with merge commits, not squashed, so the commits that carry each card's dated prediction stay reachable. | 3 December 2026 |
| W-07 | Should cards and the items of this list carry the same three-axis rating as the research questions? | Yes. The anchors for a card and for an owner item were added to [the rating protocol](iterations/plan-question-ratings.md) before any was rated; the three cards and the open items here are rated. | 3 December 2026 |
| W-08 | Should the questions `independence` and `persistence` be reworded after their foundation ratings fell? | Yes. Three reviews of marine gels were read in full first; both questions are reworded in the register and re-rated, and the quotations are in the rating protocol. Two further papers could not be opened and are named there. | 3 December 2026 |
| W-09 | What are microgels for in this project? | A test bed for the methods of persistence and heredity, not a candidate for independent origin: [D-0003](decisions/D-0003.md). | 3 December 2026 |

## What a new item needs

An id that is never reused, one sentence for what is asked, the reason it cannot be done without the owner, what each answer would unlock and what happens while it stays open. A draft or a command, where there is one, goes next to the table, not into it. If the item is a question about the science and not about an action, it belongs in the card or the task that raised it.
