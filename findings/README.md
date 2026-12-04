# Project LIFE findings

[Open the findings report](lifeform-wannabies.json) to read the project's observations, the results of checking them and the measurements still needed. Each card contributes two entries when it closes. The card ID refers to the observed pattern. The same ID ending in `-R` gives the outcome of an attempt to distinguish its explanations. A check can succeed in identifying a missing measurement while the underlying scientific question stays open. Novelty is recorded as `unknown`.

| Follow the evidence | What to look for |
| --- | --- |
| [Soil crust after wetting](../cards/OC-0001.md) | Compare what is visible in the flat image with what could be recovered from individual depth slices of the same field. |
| [Apparent breakup of a diatom aggregate](../cards/OC-0002.md) | Compare the area and brightness near separation with ordinary variation in the same film panel. The card preserves the initial prediction and its subsequent correction. |
| [Vesicle populations transferred between wells](../cards/OC-0003.md) | Check what happens when the passive-transfer model is repeated more often, and why that still leaves a question about measurement error. |

For a related **simulation result**, the [microgel chamber's old-core comparison](../simulations/microgel-chamber/ACCURACY.md#tests-that-change-the-interpretation) follows old and fresh material separately. The [gel-network comparison](../iterations/gel-network/result.md#family-contrast) tests whether the difference between founders persists when gels can merge. Both reports give the assumptions behind their predictions. The ten research questions and their next measurements come from the [question register](../simulations/questions.json).

The [clickbytes index](https://github.com/clickbytes/clickbytes) reads the same JSON from standard output. These commands refresh and verify the copy from the repository root.

```sh
python -B tools/findings.py --out findings/lifeform-wannabies.json
python -B tools/findings.py --check
```
