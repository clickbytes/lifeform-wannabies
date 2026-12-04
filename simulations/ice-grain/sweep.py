"""Print the depth-resolution comparison prespecified in the protocol."""
from model import simulate


if __name__ == "__main__":
    print("bins\tburial/R\tmixed\tliquid-buried\tsurface-buried\tliquid-surface\tlimiting_error_all_pairs")
    for layers in (1, 4, 10, 50):
        for depth in (0.02, 0.10, 0.25):
            for mixed in (0, 0.9):
                contrasts = simulate(layers, depth, mixed)
                values = [*contrasts.values(), min(contrasts.values()) / 2]
                print(layers, depth, mixed, *(f"{value:.6f}" for value in values), sep="\t")
