# Frame capture

How often can a camera see a particle twice during its incoming path? Assume instantaneous frames separated by Δ, a continuous visible transit of duration T, and an entry time uniformly distributed within a frame interval. Every position on the path is detectable. The waiting time to the next frame is then uniform on [0, Δ). For at least k frames the probability is T/Δ − (k − 1), bounded to [0, 1]. Endpoint coincidences have zero probability under this phase distribution.

Run `python simulations/run.py` from the repository root. With T = 1,800 s and Δ = 1,200 s, every simulated arrival has at least one frame on its path and half have at least two. Reducing Δ to 600 s gives all arrivals at least two frames. Two frames provide an opportunity to infer motion. Correct tracking still depends on contrast, localization error, occlusion and competing particles. The calculation is deterministic and integrates over phase exactly.

The [source study](https://doi.org/10.1002/lom3.10724) reports nominal timing. An empirical comparison needs the actual timestamps and a denominator of independently identified incoming particles. See the [GelCam task](../../TODO.md#3-use-gelcam-to-test-how-arrival-looks-in-a-field-record).
