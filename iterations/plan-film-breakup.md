# Protocol: can the public film separate a breakup from an apparent separation?

Written 3 December 2026, before any frame of the event was scored. It fixes the question, the unit, the eligibility rule, the measurement and the decision rule for card OC-0002. Nothing below was chosen after seeing a result.

## Question

In the public supplement of Song, Burd and Rau, an aggregate that fills one display panel appears as one object in earlier frames and as two separated objects in later frames. Two histories produce that: the aggregate broke, or it stayed intact while a second object, previously overlapping it in projection or outside the field, became separately visible. Do the frames of the public film separate those two?

This asks what the record can decide. It does not ask how often aggregates break, and it cannot: the article's 205 breakup events are a study-wide count, and the supplement is a display reel.

## Observation unit

One animated panel of the diatom section, frames 163 to 703 inclusive, zero-based, of the pinned MP4 (SHA-256 `61187555a5caea7bf3f46e7b59ab30182006c578c0833c87d5ff33b7b8c56033`). The section holds five simultaneous panels a to e; a to b are labelled *Odontella aurita*, c to e *Skeletonema grethae*. A panel is the unit because the five play at once and are five different specimens.

The polystyrene section, frames 704 to 1631, is one sequence and is excluded here. It is a separate unit and would need its own card.

## Prior knowledge, fixed before scoring

- The section boundaries are already recorded in this repository and were reproduced on this machine on 3 December 2026 with `film_inventory.py`: title 0 to 162, diatoms 163 to 703, polystyrene 704 to 1631. The container reports 1,632 frames, 1920 by 1080, average rate 10200/337 per second, and its nominal rate of 600 per second is a container artefact, not an acquisition rate.
- The display carries titles, species labels and text that announce the expected event. Any blinded reading would have to crop them. This card is not a blinded reading.
- Experimental timing is not established from the film. Playback seconds are not experiment seconds, so no physical duration is quoted anywhere in this protocol or in the card.

Panel geometry and overlay location count as layout, not as evidence about the event, and may be determined before the prediction is registered. Object counts, areas, centroids and tracks are the measurement and may not.

## Eligibility of a transition

Inside one panel's sub-region, with the overlay bands excluded:

1. the number of accepted objects rises from exactly one to exactly two between consecutive frames;
2. the count stays at two for at least 10 consecutive frames afterwards, so a one-frame threshold flicker is not an event;
3. the count was exactly one for at least 20 consecutive frames before, so the panel had settled;
4. each of the two objects has an accepted area of at least 50 pixels in the first frame after the transition;
5. neither object touches the panel border in the frame of the transition;
6. the whole window, 20 frames before to 10 frames after, lies inside frames 163 to 703.

An object is accepted when a connected component of the thresholded panel has an area of at least 50 pixels. The threshold is set per panel as the midpoint between the median and the 99.5th percentile of grey level over that panel's first 10 frames, which contain no transition by rule 3. The threshold is therefore fixed by frames that precede any event and is not tuned on the transition.

The first eligible transition in panel order a, b, c, d, e is the one scored. If a panel has none, it is recorded as having none; that is a measured negative, not a missing observation.

## Measurement

For each frame of the window, inside the panel and outside the overlay bands: the thresholded mask, its connected components, and each component's area and centroid. From those:

1. **Intermediate frames.** The number of consecutive frames before the transition in which the single object's mask has a waist: a row or column cut whose minimum crossing width is below one third of the object's maximum crossing width. This is what tells a thinning neck from a pair that was never joined.
2. **Projected area ratio.** Total accepted area in the 10 frames after the transition, divided by total accepted area in the 20 frames before, each as a median over its frames.
3. **Area variability with no event.** The same ratio computed on 100 randomly chosen pairs of windows of the same lengths, drawn from frames of the same panel with a steady count of one. This is the null the ratio is judged against, and it is computed from the same material, so it carries the same contrast, compression and out-of-plane motion.
4. **Border crossing.** Whether any accepted component intersects the panel border in the 20 frames before the transition, and whether a component's centroid track enters from the border and reaches within 20 pixels of the object.

## Decision rule, fixed in advance

- **Distinguishes** if, together: at least 2 consecutive intermediate frames show a waist; the projected area ratio lies within the central 90 per cent of the no-event null; and no border crossing occurs in the 20 frames before.
- **Does not distinguish** if any of those fails. In particular, if the no-event null is itself wider than plus or minus 10 per cent, the area criterion cannot carry weight, and the result is this one unless the waist and the border criteria alone settle the case, which they cannot on their own: a resolving overlap also shows a waist.
- **No record** only if no panel holds an eligible transition.

## Inputs, commands and reproduction

The MP4 is not in the repository. It lives under the ignored `build/` directory on this machine and is identified by the checksum above. The measurement script, its command and its output table are recorded in the card. Frames are decoded with FFmpeg at native presentation order with `-fps_mode passthrough`, as `film_inventory.py` does, so frame indices match the recorded section boundaries.

## What this cannot do

The film is a two-dimensional projection with no depth channel. A pair of objects at different depths that separate in projection, and a single object that breaks, can produce the same mask sequence. The measurement above does not overcome that; it reports whether this record's own evidence, read as carefully as the record allows, falls on one side of the stated rule. A positive result licenses no claim about how often aggregates break, and no claim about inheritance, which would need measurements on the fragments afterwards.
