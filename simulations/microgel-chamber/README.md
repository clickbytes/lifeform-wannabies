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

## Run the native chamber

A Go port runs the same model in a desktop window. It needs Go 1.27 or later and no C compiler on Windows. The first build downloads Ebitengine 2.10.6 and debugui 0.3.1, which are pinned in `go.mod`. From this folder:

```sh
go build -o chamber.exe ./native/cmd/chamber
./chamber.exe
```

If Go reports `error obtaining VCS status`, add `-buildvcs=false` to the build command. The export then omits the repository revision.

The window shows the particle field, the camera detections, the packing plot, the endpoint readouts and the old-core audit with the labels of the browser view. **Run experiment** computes all 160 steps. Space plays and pauses, the arrow keys step, and a click on a gel shows its ancestry. **Export run** writes the same JSON layout as the browser view, with an added `implementation` entry.

Tick **Live changes** to advance the run with playback and move bridging ions, shear, polymer exchange or the replacement rule while it runs. A change applies from the next step and is saved in the export as a `schedule`. A run with a schedule is exploratory. The Python model takes one set of conditions for a whole run, so the sweep and the accuracy report cannot reproduce it. `chamber-run run --schedule FILE` replays it in Go.

`./chamber.exe --help` lists the flags. Every model and camera input has one. `--screenshot FILE.png --step N` renders the window once and exits, and `--fixture PATH` opens a recorded run.

### Is the port the same model?

`model.py` and `observation.py` remain the reference for every saved result. The port is checked against them:

```sh
python simulations/microgel-chamber/parity.py --check
go run ./native/cmd/chamber-run sweep --check
go test ./...
```

Run the first command from the repository root and the other two from this folder. The comparison covers 1,592 runs: five water profiles, both founder preparations, four feedback strengths and seeds 1–32, the four recruitment exponents, the limits of each input and the camera settings of the accuracy report. Particle IDs, families, events, eligibility counts, founder packing and camera detections must match exactly. Floating-point values must agree within 1e-9. On Windows with Python 3.14.7 and Go 1.27.0, no run differed in a discrete value and the largest floating-point difference was 2.84e-14. A further 49 invalid requests (out of range, wrong type, wrong case or a repeated key) were rejected by both programs. The native sweep reproduces [sweep.tsv](sweep.tsv) byte for byte.

The two programs are not identical in the last binary digit. Go and the C library behind Python compute sine, cosine and powers with different routines. The port reproduces Python's random number generator, its compensated summation and its exact means, so the same seed gives the same sequence of events.

`native/testdata` holds five recorded Python runs for the Go tests. After a change to `model.py`, `observation.py`, `chen-size.tsv` or `accuracy.json`, regenerate them with `python simulations/microgel-chamber/parity.py --write-golden` and rerun both checks. A test in `tests/test_chamber_native.py` fails while the fixtures are stale.

## Run the gel network

The chamber above describes a gel by one packing value. A second model, written in Go only, gives a gel an interior: each gel is a bonded network of polymer blobs that move by Brownian motion in a shear flow, form bonds at a rate set by bridging ions and break them under tension. A gel is a connected group of at least eight blobs. Splits, mergers and the share of founder material in each fragment follow from the dynamics. The [protocol](../../iterations/plan-gel-network.md) states the model, the tuning rules and the frozen inputs, and the [result](../../iterations/gel-network/result.md) reports the one comparison run with them.

```sh
go build -o network.exe ./native/cmd/network
./network.exe
```

The window draws every gel as a soft outline around its mesh of bonds, in the colour of its family. The colour of a blob shows its origin (founder A, founder B or bath polymer), its packing state, the time since it joined a gel, or its family. Bridging ions, shear rate and the recruitment rule change while the model runs. Founder preparation, seed, blob count and the assumed rates apply at the next restart. A click on a gel shows its ancestry and composition. `--seconds 120` computes two simulated minutes before the window opens, `--svg FILE.svg` writes the field as a vector drawing, and `./network.exe --help` lists every flag.

Water temperature and viscosity are measured values and set the drag and Brownian motion of a blob. Blob size and number, bond rates and forces, the capture range, the valence and the recruitment rule are assumptions. Simulated seconds are therefore not durations in natural water, and a blob is a parcel of polymer, not a molecule.

The model has no Python reference. It is checked against physical laws instead: free diffusion against the Stokes–Einstein value, the thermal spread of a bonded pair, exact advection in shear, bond lifetimes under fixed tension, and unchanged results when the time step is halved.

```sh
go test ./native/network/... ./native/cmd/network-run/ ./native/netui/...
go run ./native/cmd/network-run run --seed 900 --seconds 60
```

The engine tests take about two minutes, or half a minute with `-short`. `network-run ensemble` runs many seeds in parallel and writes the tables behind the result. The exact commands are in the result file.

### How much of the machine an ensemble takes

`-workers` defaults to three quarters of the logical processors, which leaves part of the machine to its user. Measured on a 12th-generation Intel i5-12600K with six performance cores, four efficiency cores and sixteen threads, on 48 runs of 15 simulated seconds: 10 s on all 16 workers, 12 s on 12, and 17 s on 6. The default gives up about a fifth of the throughput, which is roughly what the four efficiency cores were contributing, and in exchange leaves them free. Pass `-workers 16` for the whole machine.

Lowering the process priority instead is the obvious alternative and on this processor it is a trap. The scheduler reads a low priority as licence to move the work onto the efficiency cores, and the same 48 runs took 36 s with the machine otherwise idle, four times the wall clock. `-background` is therefore off by default; it is kept for a processor whose cores are all alike, where it costs nothing.

Neither setting can change a result, and the measurements above confirm it rather than assume it: the runs are independent, each carries its own seed, and the tables are written in grid order whatever the scheduling. Every worker count and both priorities above wrote a byte-identical `summary.json`.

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

The gel network model below, which gives each gel an interior, did not reproduce this result: under strong feedback no seed of 28 with a comparison reached the 0.20 target ([result](../../iterations/gel-network/result.md)). The chamber's result rests on two assumptions the network model does not share: gels grow by taking up dissolved polymer, and a split divides old material in proportion to mass. The 12 of 12 is therefore a property of the scalar chamber, not a finding about gels.

The candidate missing process is **structure-dependent recruitment of new polymer**. It predicts that fresh material joins an initially dense gel differently from an initially loose gel in the same water. Ordinary retention of an old, tightly bound core could also preserve a difference. A discriminating observation would link an old-material tracer to a measurement of newly incorporated material on each identified fragment and repeat it after a second breakup. Measuring the new material separately would help distinguish the two explanations. The simulated result establishes the consequences of the rules. Whether this feedback operates in natural gels and where any capacity for transmission came from remain open. [Evidence needed for one particle](../../life.md#missing-particle-evidence)
