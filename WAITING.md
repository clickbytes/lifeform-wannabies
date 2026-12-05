# Waiting on the owner

Everything here is a decision or an action that only the repository owner can take, and that no amount of further work in this repository can replace. It is the one place to look. A session that finds such a thing adds it here instead of leaving it in a paragraph of [TODO.md](TODO.md), where it is lost among the work that can be done without anyone.

Nothing in this list is done on the owner's behalf. A draft letter is a draft; nothing is sent, tagged, released, merged or deleted because it is listed here. When an item is decided, move it to the table of closed items with the date and the answer, and if the answer changes how the repository works, record it as a decision under [decisions/](decisions/).

## Open

The last column rates each item from 0 to 3 on three axes fixed in [the rating protocol](iterations/plan-question-ratings.md): F, how well founded the ask is; D, whether a yes settles the matter; L, what it unlocks.

| Id | What is asked | Why it matters | What each answer unlocks | If it stays open | Rating |
| --- | --- | --- | --- | --- | --- |

## Closed

| Id | What was asked | Answer | Date |
| --- | --- | --- | --- |
| W-01 | Write to the corresponding author of the soil crust study (Zhang) for the slices behind figure 4P-Q. | Sent by the owner from the owner's own account on 5 December 2026, from the drafts in correspondence/. Replies awaited; each reply is recorded on its card (OC-0001). | 5 December 2026 |
| W-02 | Write to the corresponding author of the marine snow film (Rau) for a record that conserves material, and optionally to BCO-DMO about datasets 917040 and 924936. | Sent by the owner from the owner's own account on 5 December 2026, from the drafts in correspondence/. Replies awaited; each reply is recorded on its card (OC-0002). | 5 December 2026 |
| W-06 | Ask Sokolskyi and Baum how the FR2 pre-feed readings were taken and whether repeated readings exist. | Sent by the owner from the owner's own account on 5 December 2026, from the drafts in correspondence/. Replies awaited; each reply is recorded on its card (OC-0003). | 5 December 2026 |
| W-00 | Merge pull requests #1 and #2, in that order. | Merged with merge commits, not squashed, so the commits that carry each card's dated prediction stay reachable. | 3 December 2026 |
| W-07 | Should cards and the items of this list carry the same three-axis rating as the research questions? | Yes. The anchors for a card and for an owner item were added to [the rating protocol](iterations/plan-question-ratings.md) before any was rated; the three cards and the open items here are rated. | 3 December 2026 |
| W-08 | Should the questions `independence` and `persistence` be reworded after their foundation ratings fell? | Yes. Three reviews of marine gels were read in full first; both questions are reworded in the register and re-rated, and the quotations are in the rating protocol. Two further papers could not be opened and are named there. | 3 December 2026 |
| W-09 | What are microgels for in this project? | A test bed for the methods of persistence and heredity, not a candidate for independent origin: [D-0003](decisions/D-0003.md). | 3 December 2026 |
| W-03 | Delete the merged remote branches. | Done at the pause, on the owner's instruction to decide what was small: six branches, each checked to be contained in `main` first, deleted on the remote and locally. Every commit stays reachable through the merge commits. | 3 December 2026 |
| W-04 | Compact TODO.md. | Done at the pause: the full entries are in [iterations/checkpoints-2026-12.md](iterations/checkpoints-2026-12.md), and TODO.md keeps two sentences each and the rules that must not be undone. | 3 December 2026 |
| W-05 | Decide whether, when and from which account to send the letters. | Decided on the owner's behalf at the pause: nothing is sent while the project is paused. Sending stays with W-01, W-02 and W-06, which only the owner's own account can do. | 3 December 2026 |

## What a new item needs

An id that is never reused, one sentence for what is asked, the reason it cannot be done without the owner, what each answer would unlock and what happens while it stays open. A draft or a command, where there is one, goes next to the table, not into it. If the item is a question about the science and not about an action, it belongs in the card or the task that raised it.
