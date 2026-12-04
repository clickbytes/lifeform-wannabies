# What are we looking for and what do we know?

LIFE has images of gel particles (marine microgels) in seawater and, from a separate experiment, a film of a droplet dividing. These are evidence for individual steps. The reviewed records still lack one natural object followed from the appearance of an independently arising hereditary capacity through its transmission. [LIFE v0.6.10](../RESEARCH_PROGRAM.md#the-argument-each-case-must-carry)

[What does it mean to follow one particle and its descendants? An example and search terms](HOW-TO-READ.md)

## Can the depth profile of an organic molecule identify how an ice grain acquired it?

**Evidence** — decisive observation missing.
A fresh grain has a candidate acetaldehyde impact signature. Adsorption onto growing grains is a published route.

Measure depth response and held-out freezing, coating and overgrowth batches at matched retained amounts. [LIFE](../simulations/ice-grain/README.md)

Method · Exact spherical shells with placement, segregation and depth-response sensitivity

Rating · foundation 2, decidability 2, leverage 1 of 3; answered elsewhere: partly (2026-12-04, [scale](../iterations/plan-question-ratings.md)). The spectral comparison and ice adsorption have primary sources. Known-history batches could calibrate a depth assay. The inference concerns one acquisition step.

Implemented · `ice-grain`

## Can the camera see a particle on its way into view?

**Evidence** — some observations available.
A sediment trap provides a known route of arrival and a nominal cadence. Recovery of incoming paths has not been scored in LIFE.

Count known arrivals with a visible path in one timestamped sequence. Retain the eligible denominator and unscorable events. [LIFE](../TODO.md#3-use-gelcam-to-test-how-arrival-looks-in-a-field-record)

Method · Residence time and phase-averaged sampling probability

Rating · foundation 3, decidability 2, leverage 1 of 3; answered elsewhere: no (2026-12-03, [scale](../iterations/plan-question-ratings.md)). Imaging particles as they settle into a gel trap is established practice, so the question is well posed. No public sequence with per-particle arrival paths was found: the GelCam record names a SeaBASS deposit whose content was not opened, and at a 20-minute cadence a path may not be recorded at all.

Implemented · `path-transit`, `frame-capture`

## Do we still follow the same object after it is hidden, and can we name its parts when it splits or disappears?

**Evidence** — some observations available.
The public shear supplement shows five diatom panels and one polystyrene sequence across 1,632 frames. Its six display units supply candidate controls. Reader recovery across windows remains unmeasured.

Compare blinded calls with known events. Report confusion counts, ambiguous calls and last unambiguous frames by window length. [LIFE](../simulations/tracking-recovery/README.md#what-the-public-film-contains)

Method · Trajectory censoring and split–merge classification

Rating · foundation 3, decidability 3, leverage 1 of 3; answered elsewhere: partly (2026-12-03, [scale](../iterations/plan-question-ratings.md)). Following objects through occlusion and division is a benchmarked problem with public annotated ground truth, the particle tracking competition of 2014 and the Cell Tracking Challenge, so a blinded comparison against known events can be run now on those data. They score algorithms on cells and synthetic particles, not readers on sheared aggregates; for those the only keyed events found are the authors' own tracked fragmentations, in a deposit that reads as not available.

Implemented · `tracking-recovery`

## Can transferred material alone explain resemblance between wells?

**Evidence** — some observations available.
FR2 measured how much light passes through the contents of a whole well of many vesicles (absorbance, A400). The pre-feed reading was taken just after transfer. In FR2 selection G5–G7, the held-out earlier-donor gain fell from 0.009918 to 0.000273 A400 after conditioning on pre-feed readings. Six of 16 eligible adjusted gains were positive. Two windows lacked G10 pre-feed measurements.

Calibrate optical measurement error and transfer variability, then test on an independent series with paired endpoint and pre-feed readings. [LIFE](../simulations/well-carryover/README.md#observed-result)

Method · Carryover null with measurement error and whole-family holdout

Rating · foundation 3, decidability 2, leverage 2 of 3; answered elsewhere: partly (2026-12-03, [scale](../iterations/plan-question-ratings.md)). Heritability of a group-level function is estimated in this field by parent-offspring regression, and a 2024 preprint from the same laboratory compares transfer vials with no-transfer controls in another chemical system, which is the control the FR2 comparison lacks. The searches found no treatment of physically transferred material as a confound of that regression slope. The public FR2 extract cannot calibrate the null (card OC-0003), so the deciding material needs a request to the authors.

Implemented · `well-carryover`

## After a gel has exchanged its polymers with the surrounding water, does its adhesion still differ from that of a freshly assembled gel of the same composition?

**Evidence** — decisive observation missing.
The reviewed natural-gel records lack a joined record of force, exchange and particle identity. Three reviews read in full report no rate at which an assembled gel exchanges polymers with the dissolved pool, and one states that no direct measurement of stickiness exists for natural gels, so both halves of the comparison are unmeasured.

Compare a lower bound on post-exchange adhesion with the upper force compatible with the residual active core on that particle. [LIFE](../TODO.md#5-find-a-natural-gel-with-measured-function-across-material-exchange)

Method · Material turnover and a residual-core upper bound on adhesion

Rating · foundation 1, decidability 1, leverage 3 of 3; answered elsewhere: no (2026-12-03, [scale](../iterations/plan-question-ratings.md)). Three reviews of marine gels read in full do not ask whether a property of one gel persists while its material is replaced. They report no rate of polymer exchange between an assembled gel and the dissolved pool, and one states that no direct measurement of stickiness exists for natural gels. The reworded question is a comparison with a fresh control, which is well posed; whether anyone outside this repository has reason to ask it is still not shown.

Implemented · `residual-core`

## Do physically separate descendants rebuild a parent's distinctive property when they receive new material?

**Evidence** — decisive observation missing.
A filmed division and a genealogy of wells are available at different observational scales. Natural-gel studies lack measurements that link one particle to its parts and show whether the parts still rebuild its trait after a further division.

Follow two families through two generations in shared water. On each identified fragment measure the old carrier, newly incorporated material and the property itself (for example adhesion force). Test how much of the signal a small surviving core could supply, and whether two families differ only because different organisms released their polymers. [LIFE](../RESEARCH_PROGRAM.md#the-argument-each-case-must-carry)

Method · Parent-specific trait transmission against dilution, common-environment and producer-identity nulls

Rating · foundation 3, decidability 1, leverage 3 of 3; answered elsewhere: partly (2026-12-03, [scale](../iterations/plan-question-ratings.md)). Inheritance of a structure without genes is documented in living cells, in the ciliate cortex and in prions, and has a theory and a metric for chemical systems, so the question is recognised and has methods. For abiotic compartments the searches found division and selection of composition and no measured parent-specific inheritance; one 2024 preprint claims the first, weak, evidence of heritability in a prebiotic mixture.

Implemented · `descendant-trait`, `microgel-chamber`

## Does a recurring property return with transferred material, or in the same place after rewetting?

**Evidence** — some observations available.
Images of fixed soil crust show some of the same structures before and after wetting. Their recurrence alone cannot locate memory.

Swap residues of material between sites and test what the property follows. Compare crossed residue and substrate histories against fresh controls, with independent landmarks for registration. [LIFE](../life.md#between-rainfall-events)

Method · Reciprocal substrate–residue contrasts and registration uncertainty

Rating · foundation 3, decidability 1, leverage 1 of 3; answered elsewhere: partly (2026-12-03, [scale](../iterations/plan-question-ratings.md)). Reciprocal transplants with a common garden are the standard design, and one biocrust study found that soil bacteria keep fidelity to their source while the visible community follows the new site. Nothing found crosses residue with substrate for a structure that reappears on rewetting, so the measurement is defined and has not been made.

Implemented · `site-memory`

## Where the material of an object comes from existing organisms, could its capacity to transmit a trait still have arisen without descending from one?

**Evidence** — decisive observation missing.
Release of gel by a cell and transport of ready-made particles are observed and supply documented alternative histories. For marine gels the material itself is biological by the field's own account: three reviews read in full derive the gel-forming polymers from phytoplankton and microbial exudates, and none names an abiotic source. The origin of an independent hereditary mechanism is unresolved.

Link object, producer history and material provenance in the same record. Trace what arrived with the water and what nearby cells released. Check which of these sources could have supplied a ready-made particle, its building material or the ability to transmit a trait. Identify alternatives that remain observationally equivalent. [LIFE](../RESEARCH_PROGRAM.md#the-argument-each-case-must-carry)

Method · Source attribution under competing provenance models

Rating · foundation 2, decidability 1, leverage 3 of 3; answered elsewhere: partly (2026-12-03, [scale](../iterations/plan-question-ratings.md)). The material half is answered for marine gels: three reviews read in full state that the gel-forming polymers are biological products, and none names an abiotic source. The half that remains, whether a capacity to transmit a trait could arise independently of existing organisms, is posed by the shadow-biosphere literature, read only as search results, and no agreed test was found.

Implemented · `source-attribution`

## Did the capacity to transmit a trait arise during observation, or was it first noticed then?

**Evidence** — decisive observation missing.
The four-group microgel audit found no accessible free-gel trajectory spanning a calibrated pre-appearance field and subsequent fate.

Compare the same particle before and after the change. Bracket a specified transition on one continuous track, quantify pre-event detectability and constrain arrival or earlier competence. [LIFE](../life.md#natural-microgel-history)

Method · Interval-censored onset against entry, activation and detection-threshold crossing

Rating · foundation 2, decidability 1, leverage 3 of 3; answered elsewhere: no (2026-12-03, [scale](../iterations/plan-question-ratings.md)). Telling an onset from a first detection is ordinary interval censoring, and serial-transfer chemistry reports dynamics that it reads as emergence. The search found no study that separates first appearance from first detectability in such a system, so there is no agreed method to adopt.

Implemented · `onset-history`

## What event frequency could our search have missed?

**Evidence** — decisive observation missing.
The manuscript has conditional detection calculations. Field exposure and end-to-end classification efficiency for a qualifying origin remain uncalibrated.

Define the event and independent opportunities. Record how long and where the search ran. Bound detection efficiency on known controls before deriving an upper rate limit. [LIFE](../RESEARCH_PROGRAM.md#questions-that-should-drive-the-next-iteration)

Method · Effective volume–time exposure with survival, recovery and classification uncertainty

Rating · foundation 3, decidability 1, leverage 2 of 3; answered elsewhere: no (2026-12-03, [scale](../iterations/plan-question-ratings.md)). The rate of abiogenesis is treated as a Poisson rate in a line of Bayesian papers, one of which proposes bounding it from above with laboratory null results, which is this question's design. No numeric upper bound on a present-day rate on Earth was found, and none can be derived here until the event and the exposure are defined.

Implemented · `effective-exposure`

## Could preparation, sectioning or minerals produce a fossil-like image?

**Evidence** — some observations available.
LIFE has compared selected microscopy panels and specimen locators. A calibrated false-positive rate for a defined collection remains missing.

Test blinded classifications of known biological and abiotic structures at matched coordinates across imaging methods. [LIFE](../life.md#could-unrecognized-forms-already-be-in-collections)

Method · Taphonomic and stereological nulls with same-specimen registration

Rating · foundation 3, decidability 2, leverage 1 of 3; answered elsewhere: no (2026-12-03, [scale](../iterations/plan-question-ratings.md)). Abiotic structures that mimic fossils are a documented problem with published criteria and reference cases, and reader-agreement studies on real microfossils give the design. No blinded test of fossils against abiotic look-alikes that reports a false-positive rate was found; published images exist from which one could be assembled.

Implemented · `preservation-null`
