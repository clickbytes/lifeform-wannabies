"""Score two independent sets of masks or demonstrate a projection ambiguity."""
import argparse
import hashlib
import json
from pathlib import Path

import numpy as np
from PIL import Image


def score(packet, first, second):
    # Each reader returns one JSON file with filenames, categories and optional masks.
    # Masks have the same size as the displayed crop; white marks the traced area.
    names = {p.name for p in packet.glob("field-*.png")}
    if len(names) != 4:
        raise ValueError("Expected the four fields from one reader packet")
    readings = []
    for path in (first, second):
        response = json.loads(path.read_text())
        if set(response) != names:
            raise ValueError("Return a score for every field in this packet")
        readings.append(response)
    for name in sorted(names):
        masks, categories = [], []
        expected = hashlib.sha256((packet/name).read_bytes()).hexdigest()
        for path, response in zip((first,second),readings):
            entry = response[name]
            category = entry["category"]
            if entry["image_sha256"] != expected or category not in ("one","multiple","unreadable"):
                raise ValueError(f"{name}: inconsistent image or category")
            categories.append(category)
            if category != "unreadable":
                with Image.open(path.parent/entry["mask"]) as im:
                    mask = np.asarray(im.convert("L"))
                if mask.shape != (264,264) or not np.isin(mask,[0,255]).all() or not mask.any():
                    raise ValueError(f"{name}: expected nonempty black/white mask of the displayed crop")
                masks.append(mask != 0)
        iou = np.sum(masks[0]&masks[1])/np.sum(masks[0]|masks[1]) if len(masks)==2 else None
        print(name,*categories,"IoU",iou)


def projection(path):
    from soil_crust_registration import components
    data = json.loads(Path(__file__).with_name("soil_crust_points.json").read_text())
    if hashlib.sha256(path.read_bytes()).hexdigest() != data["sha256"]:
        raise ValueError("Expected the full Figure 4 JPEG")
    rgb = np.asarray(Image.open(path).convert("RGB"))
    polygon = [(513,806),(545,806),(545,838),(513,838)]
    candidates = [s for s,edge in components(rgb,polygon,190) if len(s)==120 and not edge]
    target, = candidates
    flat = np.zeros((10,33,33),dtype=bool)
    split = np.zeros_like(flat)
    for y,x in target:
        flat[0,y-806,x-513] = True
        split[0 if x<=529 else 9,y-806,x-513] = True
    print("Occupied pixels per slice:",flat.sum(axis=(1,2)),split.sum(axis=(1,2)))
    print("Projection differences:",np.count_nonzero(flat.max(axis=0)!=split.max(axis=0)))


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    subs = cli.add_subparsers(dest="mode",required=True)
    subs.add_parser("projection").add_argument("figure",type=Path)
    scoring = subs.add_parser("score")
    for arg in ("packet","first","second"):
        scoring.add_argument(arg,type=Path)
    args = cli.parse_args()
    if args.mode=="projection":
        projection(args.figure)
    else:
        score(args.packet,args.first,args.second)
