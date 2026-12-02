# Tracking recovery

Of all independently known arrivals, how many are followed under the right identity? Let q be the probability of two frame opportunities, v the fraction with sufficient visibility given those opportunities, and c the fraction assigned the correct identity given visible positions. The three outcomes are recovered (qvc), mistaken (qv × (1 − c)) and unscorable (1 − qv). They partition the original event denominator. The conditional definitions allow visibility to depend on frame availability. Occlusion, merger ambiguity and field exit before assignment belong in the unscorable fraction. Identity swaps among scorable tracks belong in the mistaken fraction.

Run `python simulations/run.py --scenario simulations/tracking-recovery/example.json`. The [example](example.json) gets q from the camera model and assumes v = 0.8 and c = 0.9. With no two-frame opportunity, every event is unscorable. For a breakup study, estimate the conditionals separately for genuine breakups and intact controls using blinded calls on clips with independent event labels. Counting only successfully tracked particles would inflate recovery.

## What the public film contains

We retrieved the [publisher's MP4](https://public-pages-files-2025.frontiersin.org/articles/1224518/file/video_1.mp4/1224518_supplementary-materials_videos_1_mp4/2), verified its checksum, and visually inspected the presentation layouts sampled throughout playback. The supplement has 1,632 decoded frames. The first and last presentation timestamps below are playback seconds. The titles, species labels and text announce the expected event and would reveal the answer in a blind review. [Study and Fig. 5](https://doi.org/10.3389/fmars.2023.1224518)

| Section | Zero-based frames, inclusive | First and last frame PTS (s) | Observational unit |
| --- | --- | --- | --- |
| Title | 0–162 | 0.000000–5.346667 | Title card |
| Diatom aggregates | 163–703 | 5.378333–23.198333 | Five simultaneous animated panels a–e. Panels a–b are labelled *Odontella aurita*, c–e *Skeletonema grethae*. |
| Polystyrene | 704–1631 | 23.231667–53.888333 | One labelled aggregate sequence. |

This identifies six display units. Independence, unique physical events across repeated playback and exact breakup frames require separate annotation. The 205 breakups are the article's study-wide count. The supplement cannot estimate a field-arrival rate or an independent reader's accuracy. To reproduce the section boundaries, run `python simulations/tracking-recovery/film_inventory.py PATH/Video_1.mp4 --ffmpeg PATH/ffmpeg` with NumPy and FFmpeg. The [script](film_inventory.py) compares a fixed caption band with visually identified references at frames 60, 400 and 1100, preserving native presentation timestamps.
