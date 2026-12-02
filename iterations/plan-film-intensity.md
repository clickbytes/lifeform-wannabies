# Protocol: a conserved quantity for the film that survives thinning

Written 3 December 2026, after [the first film measurement](plan-film-breakup.md) was scored and recorded, and before any intensity was computed. It fixes a second measurement for the same card, [OC-0002](../cards/OC-0002.md), and states in advance what each outcome does to that card's recorded result.

## Why a second measurement

The first measurement failed in a way that named its own replacement. Projected area above a fixed threshold fell across the separation in all four eligible panels, each below its own event-free null. The reading was that separation under shear stretches the material, stretched material is dimmer, and dimmer material drops out of a mask whose threshold was fixed on the compact object. The mask loses material that is still in the panel.

If that reading is right, a quantity that does not threshold should not fall. This protocol tests exactly that, and the test can fail: if total brightness also falls, the material is genuinely leaving the panel or the frame is losing it some other way, and the stretching explanation is wrong.

## The quantity

For one panel and one frame, inside the same row band and columns as before:

- the background is the median grey level of the panel in that frame, which the black field dominates;
- the **total excess** is the sum of the grey level minus that background, over every pixel of the panel, with no clipping and no threshold.

No clipping is the point. Clipping at zero rectifies the noise and reintroduces a bias that depends on how bright the object is, which is the fault being removed. Without clipping, zero-mean noise cancels across the panel and faint stretched material contributes in proportion to how much light it carries.

## Comparison and null

Identical in shape to the first measurement, so the two are comparable:

- the ratio is the median total excess over the 10 frames from the transition, divided by the median over the 20 frames before it;
- the no-event null is 100 draws of the same two window lengths from runs of frames in the same panel with a steady count of one, using the same generator seed, 20261203;
- the transition is the one already fixed by the first measurement, in each panel, so no new event is selected and no choice is made after seeing an intensity.

The panels, the row band, the working resolution and the frame indices are unchanged.

## Decision rule, fixed in advance

1. **The measure is usable** only if its event-free null is narrower than plus or minus 10 per cent, the same bar the area measure had to clear.
2. **If usable and the ratio for the scored panel lies inside the central 90 per cent of its null**, then total brightness is conserved across the separation while area is not. The stretching explanation is supported, the conservation test is restored, and with the border criterion already passed the record separates the two histories. The outcome recorded on the card changes to `distinguishes`.
3. **If usable and the ratio lies below the null**, light is leaving the panel, not merely dimming. Neither history explains that, the stretching explanation is wrong, and the card's outcome stays `does_not_distinguish` with the explanation corrected.
4. **If not usable**, the card's outcome stays `does_not_distinguish` and the record is reported as having no conserved quantity available to it.

The direction of the four panels is reported alongside the scored one, as before, because a result that holds in one panel and not the others means something different from one that holds in all.

## What happens to the card

The card's prediction and its first result are not edited. If outcome 2 holds, the superseded sentence is struck through in place and dated, the front-matter outcome is changed, and the new measurement is written beneath with its own date and commands. A reader must be able to see both what was concluded on 3 December from area and what replaced it, in the same file.

## What this still cannot do

Nothing here recovers depth. Total brightness conserved across a separation is consistent with one object breaking, and it is also consistent with two objects at different depths drifting apart while the light they carry stays in the panel. The border criterion is what excludes material arriving from outside the panel; it does not exclude material that was already inside it, hidden behind the aggregate in projection. A result of `distinguishes` under this rule means the record excludes arrival, not that it establishes a breakup. The card must say so in those words.
