# Which Cassini grain appears in the acetaldehyde comparison?

4 December 2026. Khawaja et al. (2025), Fig. 2a, plots a single E5 plume impact. The published sources narrow the match to an oxygen-bearing group of 18 events. They do not assign a spacecraft clock or an event identifier to this panel. The plotted signal is evidence for an oxygen-bearing organic candidate. It contains no radial measurement or known preparation history. [Fig. 2 and Methods](https://pmc.ncbi.nlm.nih.gov/articles/PMC12626887/) · [Published figure](https://pmc-oa-opendata.s3.amazonaws.com/PMC12626887.1/41550_2025_2655_Fig2_HTML.jpg)

| Locator | Observation or archive key |
|---|---|
| Main text, Fig. 2a–b | Panel a plots log amplitude against ion time of flight in microseconds. The annotations include m/z 30.9 and 45.0. Panel b plots relative intensity against m/z for electron ionization of acetaldehyde. The comparison supports a possible parent compound. Acetic acid and ethylene oxide are discussed as alternatives. |
| Methods, E5 flyby | Encounter speed 17.7 km/s. Closest approach was 2008-283T19:06:40 UTC. This time applies to the flyby. The E5 mode recorded at up to five spectra per second with 20 ns sampling and an upper mass range around 125 u. |
| Supplementary Information, PDF p. 5, Tables 1 and 2 | The data statement refers readers to Table 1, which supplies the subgroup counts. Table 2 supplies the event IDs under “O-bearing” in this order: 1825, 1905, 2991, 3309, 3512, 3530, 3804, 3855, 4154, 4138, 5141, 5142, 5267, 5522, 6305, 13536, 15868, 16192. Table 1 allows two peak patterns in the group. Table 2 gives neither per-event patterns nor a figure key. |
| PDS3 volume COCDA_0052, DATA, CDAEVENTS_08275_08305.LBL | Dataset CO-D-CDA-3/4/5-DUST-V1.0, product CDA_DA_IMPACTS. The label covers days 275–305 of 2008, with 4,354 records of 256 bytes. Columns 1–3 are EVENT_ID, EVENT_TIME (UTC to the second) and EVENT_JULIAN_DATE (days). The local download of the event table returned an HTTP 403 challenge. Its bytes and any candidate-to-archive ID mapping remain unverified. |
| Archive calibration and signal | The event spectra are multiplier-channel TOF products under MPSIGNALS_08275_08305. The PDS catalog identifies flight software 12.2 at E5. Supplementary Fig. 4 gives ensemble mean stretch and shift of approximately 506 and 500 ns. The individual Fig. 2a calibration constants, their version, its SCLK and its MP product checksum remain unresolved. The archive dataset version and flight software version identify different things. |

[Supplementary Information, pp. 4–6](https://pmc-oa-opendata.s3.amazonaws.com/PMC12626887.1/41550_2025_2655_MOESM1_ESM.pdf) · [PDS volume](https://sbnarchive.psi.edu/pds3/cassini/cda/COCDA_0052/DATA/) · [Product label](https://sbnarchive.psi.edu/pds3/cassini/cda/COCDA_0052/DATA/CDAEVENTS_08275_08305.LBL) · [PDS calibration notes](https://pds.nasa.gov/ds-view/pds/viewProfile.jsp?dsid=CO-D-CDA-3/4/5-DUST-V1.0)

The earlier E-ring comparison sampled grains orbiting Saturn. Supplementary Fig. 2 compares roughly 6–10 km/s E-ring impacts with the faster E5 plume passage. Water-cluster signals and fragmentation differ with encounter speed, and older grains can undergo space weathering. The 2019 formation diagram shows how condensation and adsorption may load rising grains. A separate laboratory paper's Fig. 2 uses E-ring impact ID 180283 as a salt-rich reference. That observation belongs to a different sample. [2019 study, Fig. 8](https://doi.org/10.1093/mnras/stz2280) · [Salt-grain comparison, Fig. 2](https://arxiv.org/pdf/2508.10169)

## Reproduce the source check

The two hashes below identify the downloaded publication files in version PMC12626887.1. Run in a scratch directory with Python 3.

```python
from hashlib import sha256
from pathlib import Path
from urllib.request import urlopen

base = "https://pmc-oa-opendata.s3.amazonaws.com/PMC12626887.1/"
for name in ("41550_2025_2655_Fig2_HTML.jpg", "41550_2025_2655_MOESM1_ESM.pdf"):
    data = urlopen(base + name).read()
    Path(name).write_bytes(data)
    print(sha256(data).hexdigest(), name)
```

```text
aee912c34aaef37779a85d51012f2c759d081c432e1fe6a4ae5a480a5584a7bc  41550_2025_2655_Fig2_HTML.jpg
4b11789fadda0a50baea735d02546c2d141a7b7a4b0d1c24c11365d2f91661ba  41550_2025_2655_MOESM1_ESM.pdf
```

An event-level attribution would need the authors' figure-to-event key, or a unique waveform match across the candidate set with a documented mapping between the authors' identifiers and archive records. The closest-approach clock alone cannot select one grain. Even a verified match would refine the chemical trace while leaving acquisition depth unobserved.
