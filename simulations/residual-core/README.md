# Residual core

Could residual old material account for the force after exchange? Given an upper bound r on the fraction of old active material, use the monotone saturating envelope F(r) = F₀ r(1 + k)/(r + k), with k > 0. F₀ bounds the full old core in nN. This curve starts at zero and reaches F₀ at r = 1. Small k lets a small residue supply much of the original force. Add an upper bound on the environmental background before subtracting the total from the lower measured post-exchange force.

Run `python simulations/run.py --scenario simulations/residual-core/example.json`. The [example](example.json) assumes all force bounds and k. The signed excess tests only this envelope under the stated conditions. A real exclusion needs matched geometry and an empirical old-core force envelope across the plausible r and k range. The downstream descendant model receives the core-only bound so the site contribution can be assessed separately.
