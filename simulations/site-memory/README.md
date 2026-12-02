# Site memory

Does a force difference follow the origin of the residue or the substrate receiving it? In AA, AB, BA and BB the first letter identifies residue and the second site. Use balanced cell means in nN at common endpoint conditions. The residue contrast is the mean A-minus-B residue difference across sites. The site contrast is the mean A-minus-B site difference across residues. Their interaction is (AA − AB) − (BA − BB). A small average site contrast can hide large opposing site effects.

Run `python simulations/run.py --scenario simulations/site-memory/example.json`. The [example](example.json) bounds the maximum site difference by max(|AA − AB|, |BA − BB|) + 2ε, where each cell is within ε of its supplied mean. This is a deterministic measurement-error bound. Apply it to descendants only if their material and conditions lie within the controls' coverage. The historical crust images have different units and do not supply these four force measurements.
