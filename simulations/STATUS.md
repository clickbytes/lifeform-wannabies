# What are we looking for and what do we know?

LIFE has images of gel particles (marine microgels) in seawater and, from a separate experiment, a film of a droplet dividing. These are evidence for individual steps. The reviewed records still lack one natural object followed from the appearance of an independently arising hereditary capacity through its transmission. [LIFE v0.6.10](../RESEARCH_PROGRAM.md#the-argument-each-case-must-carry)

[What does it mean to follow one particle and its descendants? An example and search terms](HOW-TO-READ.md)

## Can the camera see a particle on its way into view?

**Evidence** — some observations available.
A sediment trap provides a known route of arrival and a nominal cadence. Recovery of incoming paths has not been scored in LIFE.

Count known arrivals with a visible path in one timestamped sequence. Retain the eligible denominator and unscorable events. [LIFE](../TODO.md#3-use-gelcam-to-test-how-arrival-looks-in-a-field-record)

Method · Residence time and phase-averaged sampling probability

Implemented · `path-transit`, `frame-capture`

## Do we still follow the same object after it is hidden, and can we name its parts when it splits or disappears?

**Evidence** — some observations available.
The public shear supplement shows five diatom panels and one polystyrene sequence across 1,632 frames. Its six display units supply candidate controls. Reader recovery across windows remains unmeasured.

Compare blinded calls with known events. Report confusion counts, ambiguous calls and last unambiguous frames by window length. [LIFE](../simulations/tracking-recovery/README.md#what-the-public-film-contains)

Method · Trajectory censoring and split–merge classification

Implemented · `tracking-recovery`

## Can transferred material alone explain resemblance between wells?

**Evidence** — some observations available.
FR2 measured how much light passes through the contents of a whole well of many vesicles (absorbance, A400). The pre-feed reading was taken just after transfer. In FR2 selection G5–G7, the held-out earlier-donor gain fell from 0.009918 to 0.000273 A400 after conditioning on pre-feed readings. Six of 16 eligible adjusted gains were positive. Two windows lacked G10 pre-feed measurements.

Calibrate optical measurement error and transfer variability, then test on an independent series with paired endpoint and pre-feed readings. [LIFE](../simulations/well-carryover/README.md#observed-result)

Method · Carryover null with measurement error and whole-family holdout

Implemented · `well-carryover`

## Does one gel still adhere after the material that gave it adhesion is replaced?

**Evidence** — decisive observation missing.
The reviewed natural-gel records lack a joined record of force, exchange and particle identity.

Compare a lower bound on post-exchange adhesion with the upper force compatible with the residual active core on that particle. [LIFE](../TODO.md#5-find-a-natural-gel-with-measured-function-across-material-exchange)

Method · Material turnover and a residual-core upper bound on adhesion

Implemented · `residual-core`

## Do physically separate descendants rebuild a parent's distinctive property when they receive new material?

**Evidence** — decisive observation missing.
A filmed division and a genealogy of wells are available at different observational scales. Natural-gel studies lack measurements that link one particle to its parts and show whether the parts still rebuild its trait after a further division.

Follow two families through two generations in shared water. On each identified fragment measure the old carrier, newly incorporated material and the property itself (for example adhesion force). Test how much of the signal a small surviving core could supply. [LIFE](../RESEARCH_PROGRAM.md#the-argument-each-case-must-carry)

Method · Parent-specific trait transmission against dilution and common-environment nulls

Implemented · `descendant-trait`, `microgel-chamber`

## Does a recurring property return with transferred material, or in the same place after rewetting?

**Evidence** — some observations available.
Images of fixed soil crust show some of the same structures before and after wetting. Their recurrence alone cannot locate memory.

Swap residues of material between sites and test what the property follows. Compare crossed residue and substrate histories against fresh controls, with independent landmarks for registration. [LIFE](../life.md#between-rainfall-events)

Method · Reciprocal substrate–residue contrasts and registration uncertainty

Implemented · `site-memory`

## Could an existing organism or its products account for the object? Could a living cell have made the gel, and where did the material it formed from come from?

**Evidence** — decisive observation missing.
Release of gel by a cell and transport of ready-made particles are observed and supply documented alternative histories. The origin of an independent hereditary mechanism is unresolved.

Link object, producer history and material provenance in the same record. Trace what arrived with the water and what nearby cells released. Check which of these sources could have supplied a ready-made particle, its building material or the ability to transmit a trait. Identify alternatives that remain observationally equivalent. [LIFE](../RESEARCH_PROGRAM.md#the-argument-each-case-must-carry)

Method · Source attribution under competing provenance models

Implemented · `source-attribution`

## Did the capacity to transmit a trait arise during observation, or was it first noticed then?

**Evidence** — decisive observation missing.
The four-group microgel audit found no accessible free-gel trajectory spanning a calibrated pre-appearance field and subsequent fate.

Compare the same particle before and after the change. Bracket a specified transition on one continuous track, quantify pre-event detectability and constrain arrival or earlier competence. [LIFE](../life.md#natural-microgel-history)

Method · Interval-censored onset against entry, activation and detection-threshold crossing

Implemented · `onset-history`

## What event frequency could our search have missed?

**Evidence** — decisive observation missing.
The manuscript has conditional detection calculations. Field exposure and end-to-end classification efficiency for a qualifying origin remain uncalibrated.

Define the event and independent opportunities. Record how long and where the search ran. Bound detection efficiency on known controls before deriving an upper rate limit. [LIFE](../RESEARCH_PROGRAM.md#questions-that-should-drive-the-next-iteration)

Method · Effective volume–time exposure with survival, recovery and classification uncertainty

Implemented · `effective-exposure`

## Could preparation, sectioning or minerals produce a fossil-like image?

**Evidence** — some observations available.
LIFE has compared selected microscopy panels and specimen locators. A calibrated false-positive rate for a defined collection remains missing.

Test blinded classifications of known biological and abiotic structures at matched coordinates across imaging methods. [LIFE](../life.md#could-unrecognized-forms-already-be-in-collections)

Method · Taphonomic and stereological nulls with same-specimen registration

Implemented · `preservation-null`
