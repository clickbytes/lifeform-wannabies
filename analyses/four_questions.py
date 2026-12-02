"""Local follow-up measurements for the four object identity questions."""
import argparse
import hashlib
import json
import random
from pathlib import Path
import xml.etree.ElementTree as ET

import numpy as np
from PIL import Image, ImageDraw


def reader_packet(path, folder):
    source = json.loads(Path(__file__).with_name("soil_crust_points.json").read_text())
    if hashlib.sha256(path.read_bytes()).hexdigest() != source["sha256"]:
        raise ValueError("Use the original gr4.jpg")
    folder.mkdir(exist_ok=False, parents=True)
    key = {}
    centres = [(529, 822), (494, 790), (579, 803), (427, 860)]
    random.SystemRandom().shuffle(centres)
    with Image.open(path) as figure:
        for i, (x, y) in enumerate(centres, 1):
            name = f"field-{i}.png"
            crop = figure.crop((x-16, y-16, x+17, y+17)).convert("RGB")
            crop.resize((264, 264), Image.Resampling.NEAREST).save(folder / name)
            key[name] = [x, y]
    (folder / "coordinator-key.json").write_text(json.dumps(key, indent=2))


def stacks(path):
    root = ET.parse(path)
    caption = root.find(".//fig[@id='fig4']/caption")
    print(" ".join("".join(caption.itertext()).split()).split("(P and Q)")[-1].encode("ascii","backslashreplace").decode())
    print("Supplement filenames:", [n.get("{http://www.w3.org/1999/xlink}href")
          for n in root.findall(".//supplementary-material//media")])


def displaced(path):
    from soil_crust_registration import bright_patches
    data = json.loads(Path(__file__).with_name("soil_crust_points.json").read_text())
    if hashlib.sha256(path.read_bytes()).hexdigest() != data["sha256"]:
        raise ValueError("Use the original gr4.jpg")
    fit = [p for p in data["points"] if p["role"] == "fit"]
    transform = np.linalg.solve([p["dry"]+[1] for p in fit], [p["wet"] for p in fit])
    corners = [(35,765),(205,765),(205,850),(35,850)]
    wet_corners = [tuple(np.rint(np.append(p,1) @ transform).astype(int)) for p in corners]
    rgb = np.asarray(Image.open(path).convert("RGB"))
    mask = Image.new("1", (rgb.shape[1],rgb.shape[0]))
    ImageDraw.Draw(mask).polygon(wet_corners,fill=1)
    shifts = [(0,0)] + [(dx*m,dy*m) for m in (8,16) for dx,dy in ((1,0),(-1,0),(0,1),(0,-1))]
    for level in (190,210,230):
        dry, _ = bright_patches(rgb,corners,level)
        wet, _ = bright_patches(rgb,wet_corners,level)
        dry = [p for p in dry if min(np.linalg.norm(p-f["dry"]) for f in fit)>4]
        wet = [p for p in wet if min(np.linalg.norm(p-f["wet"]) for f in fit)>4]
        # Keep a common search disk for every offset, including its four-pixel margin.
        eligible = [i for i,p in enumerate(wet) if all(mask.getpixel(tuple(np.rint(p-s+[x,y]).astype(int)))
                    for s in shifts for x in (-4,4) for y in (-4,4))]
        proj = np.array([np.append(p,1) @ transform for p in dry]).reshape(-1,2)
        hits = []
        for s in shifts:
            pairs = np.linalg.norm(np.asarray(wet).reshape(-1,1,2)-(proj+s),axis=2)<=4
            hits.append(sum(pairs[i].sum()==1 and pairs[:,pairs[i]].sum()==1 for i in eligible))
        print(level, "eligible wet", len(eligible), "unique by shift", hits)


def bands(profile, threshold):
    indices = np.flatnonzero(profile >= threshold)
    runs = np.split(indices, np.flatnonzero(np.diff(indices) > 1) + 1)
    return [(int(run[0]), int(run[-1])) for run in runs
            if len(run) >= 6 and run[0] > 0 and run[-1] < len(profile)-1]


def film(path):
    from droplet_film import intensity_profiles
    tracks = []
    previous = None
    for frame, profile in enumerate(intensity_profiles(path)):
        levels = [bands(profile, t) for t in (160, 190, 220)]
        if any(len(pair) != 2 for pair in levels):
            previous = None
            continue
        # The two intervals must have a common footprint at all three cutoffs.
        pair = [(max(level[i][0] for level in levels), min(level[i][1] for level in levels))
                for i in range(2)]
        if any(lo > hi for lo, hi in pair):
            previous = None
            continue
        continuous = previous and all(max(a,c) <= min(b,d) for (a,b),(c,d) in zip(previous,pair))
        if continuous:
            tracks[-1][1] = frame
        else:
            tracks.append([frame,frame])
        previous = pair
    print("Inclusive zero-based frame intervals:", tracks)
    print("Qualifying frames:", sum(b-a+1 for a,b in tracks))


def transfers(folder):
    from vesicles import load_workbook, measurements, transfer_map
    for name in ("FR1","FR2","FR3"):
        book = load_workbook(folder / (name+"_log.xlsx"), read_only=True, data_only=True)
        try:
            for label, arm in (("dr","D"),("sel","S")):
                reads = measurements(book[label+"data"], arm)
                pairs = transfer_map(book[label+"code"], 9, arm)
                x = np.array([reads[9][d] for d in pairs])
                y = np.array([np.mean([reads[10][c] for c in children]) for children in pairs.values()])
                error = []
                baseline = []
                for i in range(len(x)):
                    train = np.arange(len(x)) != i
                    slope, intercept = np.polyfit(x[train], y[train], 1)
                    error.append((slope*x[i]+intercept-y[i])**2)
                    baseline.append((y[train].mean()-y[i])**2)
                print(name, arm, len(x), "RMSE mean / donor", *(f"{np.sqrt(np.mean(e)):.5f}" for e in (baseline,error)))
        finally:
            book.close()


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    subs = cli.add_subparsers(dest="mode", required=True)
    for mode in ("readers", "stacks", "film", "transfers", "displaced"):
        cmd = subs.add_parser(mode)
        cmd.add_argument("input",type=Path)
        if mode == "readers":
            cmd.add_argument("output",type=Path)
    args = cli.parse_args()
    if args.mode == "readers":
        reader_packet(args.input,args.output)
    else:
        {"stacks":stacks,"film":film,"transfers":transfers,"displaced":displaced}[args.mode](args.input)
