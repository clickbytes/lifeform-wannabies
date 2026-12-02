"""Three-way source attribution for an observation of first visibility."""

INPUTS = {"local_prior": ("local_assembly_prior_probability", "1"),
          "inflow_prior": ("inflow_prior_probability", "1"),
          "local_match": ("evidence_given_local_probability", "1"),
          "inflow_match": ("evidence_given_inflow_probability", "1"),
          "secretion_match": ("evidence_given_secretion_probability", "1")}
OUTPUTS = {"local": ("local_assembly_support_probability", "1"),
           "inflow": ("inflow_support_probability", "1"),
           "secretion": ("secretion_support_probability", "1")}


def simulate(local_prior, inflow_prior, local_match, inflow_match, secretion_match):
    if not all(0 <= p <= 1 for p in (local_prior, inflow_prior, local_match, inflow_match, secretion_match)):
        raise ValueError("source priors and likelihoods must lie in [0, 1]")
    other = 1 - (local_prior + inflow_prior)
    if other < 0:
        raise ValueError("source priors exceed one")
    weights = {"local": local_prior * local_match, "inflow": inflow_prior * inflow_match,
               "secretion": other * secretion_match}
    total = sum(weights.values())
    if total == 0:
        raise ValueError("all hypotheses assign zero support to this observation")
    return {name: weight / total for name, weight in weights.items()}
