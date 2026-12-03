# Gel network: result of the comparison

Run on 2 December 2026 under the [protocol](../plan-gel-network.md), from LIFE `0313151` on `main` with the model in the uncommitted working tree, Go 1.27.0 on Windows amd64. Every number below is a property of the stated rules and assumed rates. None of them estimates what happens in natural water.

## Answer

With these rates, structure-dependent recruitment did not carry the founders' packing to later gels. Under strong feedback no seed of 28 with a comparison reached the 0.20 target, and the mean oriented contrast was 0.035. The passive control gave 1 of 22 and 0.025. In the scalar chamber the same rule gave 12 of 12.

The reason is how gels grow here. The recruitment rule acts when a single free blob joins a mesh and senses its neighbours. In this regime almost all free polymer bonds into small gels within the first minutes, and gels then grow by merging. A merger brings in material that took its packing elsewhere. The tight share of all recruited blobs was 0.505 under feedback and 0.524 without it, against a bath preference of 0.525. The scalar chamber assumes growth by uptake of dissolved polymer and has no mergers.

Old founder material was divided unequally between sisters in every condition, about eight times more unevenly than chance allocation. The scalar chamber assumes an equal division.

## What was run

All commands ran in `simulations/microgel-chamber`. The tracker treats gels nucleated from the bath as neutral (clarification 1 of the protocol), except in the literal case.

| Output | Command after `go run -buildvcs=false ./native/cmd/network-run ensemble --seeds 1-32 --feedback 0,0.85 --founders 0,1 --seconds 600` | SHA-256 of `summary.json` |
| --- | --- | --- |
| [comparison](comparison/summary.json) | `--bath-neutral --out DIR` | `44a10a65ab65913cce301cbaaa4afb86eb50551dbfe3a521138fde109e23eca4` <!-- sha256:iterations/gel-network/comparison/summary.json --> |
| [comparison-tight2](comparison-tight2/summary.json) | `--bath-neutral --tight-strength 2 --out DIR` | `b33698bb705a9f33fe3ea22d8150c23117f4eb82d716c78daf440ebe6887313b` <!-- sha256:iterations/gel-network/comparison-tight2/summary.json --> |
| [comparison-literal](comparison-literal/summary.json) | `--out DIR` | `77a300493cef121e81f53ae59de8e3b40d6735a5b9385f4e9887c86e923abd45` <!-- sha256:iterations/gel-network/comparison-literal/summary.json --> |

Each directory holds `summary.json`, `runs.tsv` (one row per run), `depth.tsv`, and `splits.tsv.gz` and `sisters.tsv.gz`, compressed with `gzip -n -9`. Each ensemble is 128 runs of 600 simulated seconds and took about 20 minutes on 16 cores.

The main ensemble was computed three times with the same settings. The first build wrote fewer columns. An independent review, made without access to the outputs, asked for the counts named in the protocol's clarifications, and the second build added the columns but left three of them unset. The third build fills them. Every value of the first computation was reproduced byte for byte by the second and the third. No setting changed between them.

## Family contrast

Tight fraction of eligible gels of family A minus family B, oriented by the founders' initial difference. Intervals are exact binomial 95% intervals for the share of seeds reaching 0.20.

| Founders | Recruitment | Seeds with a comparison | Missing: mixed, none eligible, tied | Reached 0.20 | Mean | Median |
| --- | --- | --- | --- | --- | --- | --- |
| Contrasting | Passive | 22 of 32 | 3, 7, 0 | 1 (0.8% to 21.8%) | 0.025 | 0.028 |
| Contrasting | Feedback 0.85 | 28 of 32 | 2, 2, 0 | 0 (0% to 12.1%) | 0.035 | 0.031 |
| Common bath | Passive | 14 of 32 | 7, 10, 1 | 0 (0% to 21.5%) | −0.001 | 0.001 |
| Common bath | Feedback 0.85 | 24 of 32 | 3, 3, 2 | 0 (0% to 13.8%) | −0.033 | −0.023 |

Excess of the feedback run over the passive run of the same seed, contrasting founders: 19 seeds had both comparisons, 1 reached 0.20, and the mean excess was 0.017. Against the mean of the passive runs, 0 of 28 reached it and the mean excess was 0.010. Common bath: 0 of 11 paired seeds, mean excess −0.083.

The contrasting founders started 0.60 apart. That difference did not survive under either rule.

Eligible gels had 10 to 119 splits in their lineage, with a median of 42 to 50, so the two-split condition excluded nothing (clarification 6). Between three and six living family gels per condition held a blob of the other founder without a recorded merger, three to eight blobs in all.

## Partition at a split

Ratio of the observed variance of the founder share between the two largest sisters to the variance under random allocation given the sister sizes. Intervals are bootstrap 95% intervals over seeds.

| Founders | Recruitment | Splits used | Seeds | Ratio |
| --- | --- | --- | --- | --- |
| Contrasting | Passive | 4,869 | 32 | 7.89 (7.07 to 8.84) |
| Contrasting | Feedback 0.85 | 5,238 | 32 | 8.78 (7.64 to 10.07) |
| Common bath | Passive | 4,926 | 32 | 7.81 (6.85 to 8.75) |
| Common bath | Feedback 0.85 | 4,994 | 32 | 8.61 (7.43 to 9.83) |

Every interval lies above one: unequal partition is supported in the model. In 291 to 380 qualifying splits per condition, of 5,687 to 6,163, sisters beyond the two largest also held founder blobs.

## Retention by position

Depth of founder blobs against all blobs of a founder line at the first observation with at most 25% founder blobs.

| Founders | Recruitment | Lines with founders deeper | Seeds, deeper to shallower | Rule met |
| --- | --- | --- | --- | --- |
| Contrasting | Passive | 45 of 64 (70%) | 26 to 6 | No |
| Contrasting | Feedback 0.85 | 44 of 62 (71%) | 22 to 10 | No |
| Common bath | Passive | 49 of 64 (77%) | 25 to 7 | Yes |
| Common bath | Feedback 0.85 | 42 of 63 (67%) | 23 to 9 | No |

Founder blobs lay deeper more often than not, but the share exceeded three quarters in one condition of four. Position gives old material weak protection at these rates. The measurement came a median of 70 to 77 s after the start and after a median of 11 or 12 mergers, so most of the dilution came from mergers, as clarification 4 expected.

## Core-poor sisters

The rule as written is met for contrasting founders at signal weights 10 and 100 and at no weight for common-bath founders. The code's stricter reading, which also requires non-overlapping intervals, gives the same answer here.

This result does not separate the explanations. At unit weight the core-poor sister stayed as close to its parent without feedback (mean distance 0.084, interval 0.079 to 0.089) as with it (0.089, 0.084 to 0.095). Feedback is therefore not what kept it close. About 91% of core-poor sisters ended their record by merging, the median follow-up was 6 s, and 288 to 338 pairs per condition were read at the split observation itself. Over a few seconds a gel's composition cannot change much under either rule.

## Sensitivity

**Tight bonds twice as strong.** The family contrast stayed absent: 0 of 19 seeds under feedback with contrasting founders (mean 0.011), 0 of 23 passive (mean 0.003), 1 of 21 under feedback with common-bath founders. Partition ratios were 8.89 to 10.48, all above one. Retention met its rule in one condition of four. The sister rule was met at no weight.

**Literal reading of mixed ancestry.** When a gel nucleated from the bath counts as a family, all 32 seeds in every condition are missing for mixed ancestry and no family comparison exists. The partition, retention and sister outcomes do not depend on the family label and equal the main run.

## Limits

- The rates were tuned on mechanics alone, and the first set that met the goal was kept. Other regimes were not compared. A regime where gels grow mainly by capturing single blobs would test the recruitment rule where it acts. That is a new model with its own protocol and must not reuse seeds 1–32 as if they were unseen.
- Two dimensions, one field size and one blob size. The 2D geometry makes contacts between gels more frequent than in a volume.
- The sister outcome needs a longer follow-up to mean anything. In this regime gels merge again within seconds.
- The engine passes its physics tests, and a review found no error in a computed quantity. The review also showed that a blob that loses its last bond and forms a new one within the same 1 ms step keeps its packing state. This is rare and was left unchanged.

## What this changes

The scalar chamber's result depends on two assumptions that the network model does not share: gels grow by taking up dissolved polymer, and a split divides old material in proportion to mass. The first decides whether a recruitment rule can transmit packing at all. Whether natural microgels grow by uptake of free polymer or by coalescence of smaller gels is therefore the measurement that would say which model applies. The second assumption is contradicted here in every condition, which matters for the protected-core explanation: one sister can keep most of the old core.
