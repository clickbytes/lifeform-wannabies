# Source attribution

Can the observed appearance distinguish local particle assembly, arrival of an assembled particle and direct secretion? Treat these as mutually exclusive source routes for this specified event. Set two prior probabilities, with the remaining mass assigned to secretion. Multiply each by the likelihood of the same observed signature under that route and normalize. Equal likelihoods return the prior weights. If every weighted likelihood is zero, the observation contradicts the assumptions and the runner reports an error.

Run `python simulations/run.py --scenario simulations/source-attribution/example.json`. All route priors and signature likelihoods in the [example](example.json) are illustrative. Estimate likelihoods from known-source controls and vary priors when considering an unidentified particle. Local assembly can use biologically supplied material. Deciding where a particle assembled leaves the origin of a hereditary mechanism open.
