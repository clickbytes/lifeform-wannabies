# Microgel chamber

Can the material that joins a gel acquire something of the mesh it joins? The interactive chamber compares two explanations for why fragments resemble their founder. Under passive replacement, fresh polymer takes on the packing favoured by the shared water. Under the candidate feedback rule, tightly packed material favours further tight packing and loosely packed material favours loose packing. The two calculations use identical particle births, mass exchange and breakups. A difference between them identifies a consequence of the assumed rule.

## Run and inspect

From the repository root, run `python simulations/microgel-chamber/app.py`. The app opens in a browser and prints its local address. It uses Python 3.10+ and the standard library, works offline and stops with Ctrl+C. In the 2D history view, colour identifies each family and area scales with mass. The default bath is uniform. Two additional profiles impose spatial variation in packing preference or reverse it at step 80. Packing is a unitless proxy for mesh organization.

Switch **2D view** to **Resolved camera detections** for the anonymous observation. **Camera & model sensitivity** changes exposure cadence, size threshold, temperature and pH of the size reference, core signal weight and the recruitment exponent. The calibration error, competing residual-core result and highest-priority missing measurements are documented in the [accuracy audit](ACCURACY.md). For a passive old-core example choose seed 26, common-bath founders, constant water and passive replacement.

Change **Water history**, **Bridging ions**, **Shear** or **Polymer exchange**, then select **Run experiment**. The first view shows step 80. Scrub back to zero to see assembly. Select a gel to read its ancestry, packing and fraction of founder material. Set **Founder packing** to **Draw both from the same bath** to test whether incidental differences survive. Switch the replacement rule between passive and feedback while keeping the seed fixed. The plot follows the signed A minus B difference. The endpoint score additionally orients the excess in the direction of the founders' original difference. An unavailable comparison displays a dash. **Export run** saves inputs, the model checksum, all frames, particles, parent and child IDs, and event times.

```sh
python simulations/run.py --scenario simulations/microgel-chamber/example.json --json
python simulations/microgel-chamber/sweep.py --check
python simulations/microgel-chamber/accuracy.py --check
```

For the common-bath run that cleared the target, choose seed 2 and strong feedback in constant water. The founders sampled 0.500 and 0.250. With the same controls, seed 7 sampled 0.375 for both founders and has no initial contrast to follow. After a run, the local address contains the input settings.

## Which processes have an observational basis?

| Material studied | Observation used here | What is an assumption in the chamber? |
| --- | --- | --- |
| Marine microgels, Chin et al., Figs. 1–3 | Polymers in seawater filtrate assemble into gels and can disperse again. | A uniform reservoir, two available nucleation sites, exchange and growth rates. [Primary study](https://doi.org/10.1038/35345) |
| Lake dissolved organic matter, Reche et al. | Changing calcium and iron availability alters reversible particle assembly. | A single relative ion control represents their combined effect. Its settings have no conversion to molar concentration. [Primary study](https://doi.org/10.1007/s10533-025-01284-x) |
| Laboratory marine snow, Song et al., Fig. 5 and film | Diatom aggregates deform and can fragment in shear flow. | The breakup probability and split ratios for a microgel. The aggregates in that experiment differ in size and composition. [Primary study](https://doi.org/10.3389/fmars.2023.1224518) |
| Model coacervate droplets, Ianeselli et al. | Laboratory droplets can divide under environmental forcing. | This related system illustrates why division alone leaves inheritance unresolved. The heated pore mechanism is outside this chamber. [Primary study](https://doi.org/10.1038/s41557-021-00830-y) |

## Particle and tracer accounting

The chamber starts with 100 units of soluble polymer. Ion availability sets the chance that material forms a nucleus. Each gel gains mass from the common pool and loses mass by erosion. Equal-mass exchange with an unlabelled bath can also replace a fraction of the material each step. Eroded tracer washes out and an equal amount of unlabelled polymer remains available. Total polymer in gels plus the pool stays at 100. At a split, each child receives the same fraction of its parent's mass and tracer and inherits its current packing. Dissolution terminates a track. A later nucleus starts a new family with its own ID. Motion is a schematic periodic 2D shear field with random displacements. Packing does not affect mechanics in this comparison.

Let *q* denote the fraction of tightly packed sites, and *b* = 0.30 + 0.30 × ion availability the packing favoured by the bath. With feedback strength *f*, incoming material has packing (1 − *f*) × *b* + *f* × *q*⁴ / [*q*⁴ + (1 − *q*)⁴]. Average the surviving and incoming fractions by their masses. In the matched passive calculation *f* = 0 at every step. The nonlinear response and its exponent are hypotheses. No source study measures this response for a natural microgel. A constant bath holds its settings for 160 steps. In the other profiles, steps 45–84 set bridging ions to zero or shear to its maximum. The original settings return at step 85.

The controlled assay starts A at 0.80 and B at 0.20. The exploratory assay instead draws eight sites independently at assembly for each founder using the bath probability. Both rules follow the same draws. The endpoint requires living descendants from each family after at least two splits and with at most 10% founder material. Each eligible particle has equal weight within its family. A tied initial packing lacks a difference to test. The framework returns `eligible=0` and zero placeholders for unavailable contrasts. The chamber and sweep omit those contrasts when reporting results.

## What did the comparison show?

In constant water, strong feedback exceeded the illustrative 0.20 excess target in **12 of 12** runs with imposed founder differences. Under passive replacement, the mean remaining A minus B difference was about 0.000002. When both founders sampled the same bath, strong feedback cleared the target in **one of eight eligible runs**. Four of the twelve seeds produced tied founders. The shear pulse gave the same hit counts. Ion withdrawal left **no eligible original family pair** in either preparation, even though new gels could form after ions returned. These are paired numerical runs with twelve seeds. The observed frequencies describe this design. [Complete sweep](sweep.tsv) · [Design and exploratory extension](../../iterations/plan-microgel-chamber.md)

The candidate missing process is **structure-dependent recruitment of new polymer**. It predicts that fresh material joins an initially dense gel differently from an initially loose gel in the same water. Ordinary retention of an old, tightly bound core could also preserve a difference. A discriminating observation would link an old-material tracer to a measurement of newly incorporated material on each identified fragment and repeat it after a second breakup. Measuring the new material separately would help distinguish the two explanations. The simulated result establishes the consequences of the rules. Whether this feedback operates in natural gels and where any capacity for transmission came from remain open. [Evidence needed for one particle](../../life.md#missing-particle-evidence)
