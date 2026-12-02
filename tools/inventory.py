"""Reproduce the M03 source map from pinned Git blobs, without rewriting them."""

import argparse
from collections import Counter
import hashlib
import io
import json
from pathlib import Path
import re
import shutil
import subprocess


ROOT = Path(__file__).resolve().parents[1]
SECTIONS = (
    ("Abstract", "01-abstract"),
    ("Research question and scope of inference", "02-question-and-scope"),
    ("Materials and review method", "03-methods"),
    ("What has been observed on Earth?", "04-catalog"),
    ("Could unrecognized forms already be in collections?", "05-fossils"),
    ("How many events could escape observation?", "06-detection-model"),
    ("Which measurements connect the findings?", "07-connections"),
    ("Findings from the 20-question audit", "08-audit-v03"),
    ("New measurements and controls", "09-measurements-v04"),
    ("What persists between rainfall events?", "10-terrestrial-v05"),
    ("Conclusions and material availability", "11-conclusions"),
    ("References", "12-references"),
)
SCRIPT_RECORDS = {
    "analyses/ba3a.py": (1,),
    "analyses/vesicles.py": (2, 3, 4),
    "analyses/droplet_film.py": (5,),
}
README_RECORDS = {
    "## Reproduce the v0.4.0 calculations": {1: (1,), 2: (2, 4)},
    "## Reproduce the v0.5.0 calculations": {1: (5,), 2: (3,), 3: (6, 7), 4: (8,)},
}
CASE_SPANS = {
    # One case per material/experiment; repeated mentions point to the same ID.
    21: ((377, 390),),  # Li et al. soil crust, already reserved in M01
    22: ((364, 371),),  # Milshteyn et al. Yellowstone samples
    23: ((455, 455),),  # Reche et al. inland lake waters
    24: ((235, 248), (320, 340)),  # Kashyap et al. BA3A
    25: ((302, 318), (410, 421)),  # Sokolskyi and Baum FR well populations
    26: ((406, 406), (441, 451)),  # Ianeselli et al. film
    27: ((396, 398),),  # Fares et al. rewetting assay
    28: ((394, 394),),  # Agrawal et al. rainwater assay
    29: ((373, 373),),  # Jia et al. dry-down model
    30: ((375, 375),),  # pore droplet model, distinct from the dry-down study
    31: ((390, 390),),  # Kerner et al. river water, distinct from Reche et al.
}
LATER_SCOPE = {
    "v0.6.1": "Object-identity audit across marine images, soil crust and specimen WF4-1.",
    "v0.6.2": "Dry/wet soil crust registration with withheld landmarks.",
    "v0.6.3": "Image threshold and search-radius sensitivity.",
    "v0.6.4": "Patch split/loss tracing across cutoffs.",
    "v0.6.5": "Independent reader packet, displaced coordinates, volume inventory, droplet tracks and donor prediction.",
    "v0.6.6": "Projection and reader controls, frame-level tracks and donor-label shuffles.",
    "v0.6.7": "Two-transfer prediction, plate-local shuffles and relative droplet motion.",
}
ATX = re.compile(r"^(#{1,6}) (.*?)(?: \{[^}]*\})?$")
QUESTION = re.compile(r"^(\d+)\. \*\*")
BIB_KEY = re.compile(r"^@\w+\{([^,]+),")


def git(*args):
    command = ["git", "-c", f"safe.directory={ROOT.as_posix()}", *args]
    if shutil.which("rtk"):
        command = ["rtk", "proxy", *command]
    return subprocess.check_output(command, cwd=ROOT)


def blob(ref, path):
    return git("show", f"{ref}:{path}")


def lines_of(data):
    # Keep all whitespace other than CRLF/CR canonicalization.
    return list(io.StringIO(data.decode("utf-8"), newline=None))


def blocks(lines):
    """Source ranges for the pinned manuscript/README block dialect.

    A blank line separates ordinary blocks. Headings and YAML are explicit.
    Continuations of pipe-table rows, fenced code and fenced divs stay intact.
    """
    i = 0
    while i < len(lines):
        if not lines[i].strip():
            i += 1
            continue
        start = i
        first = lines[i].rstrip("\n")
        fence = re.match(r"^(`{3,}|~{3,}|:{3,})", first)
        i += 1
        if (start == 0 and first == "---") or fence:
            end = "---" if not fence else fence[1]
            while i < len(lines) and lines[i].strip() != end:
                i += 1
            if i == len(lines):
                raise ValueError(f"unclosed fence at line {start + 1}")
            i += 1
        elif not ATX.fullmatch(first):
            while i < len(lines) and lines[i].strip() and not ATX.fullmatch(lines[i].rstrip("\n")):
                i += 1
        yield start, i


def question_blocks(lines):
    """Capture each list item with its explanation, citations and continuations."""
    starts = [(i, QUESTION.match(line)) for i, line in enumerate(lines) if QUESTION.match(line)]
    for pos, (start, match) in enumerate(starts):
        limit = starts[pos + 1][0] if pos + 1 < len(starts) else len(lines)
        end = next((i for i in range(start + 1, limit) if ATX.fullmatch(lines[i].rstrip("\n"))), limit)
        while end > start + 1 and not lines[end - 1].strip():
            end -= 1
        yield int(match[1]), start, end


def analysis_paths(numbers):
    return [f"analyses/records/A-{number:03d}.md" for number in numbers]


def coverage(snapshot, records):
    ref = snapshot["commit"]
    units = []

    def add(path, locator, data, kind, destinations, disposition="retained"):
        if not destinations:
            raise ValueError(f"{path} {locator} has no destination")
        units.append(dict(id=f"U-{len(units) + 1:04d}", source_path=path, locator=locator,
                          content_sha256=hashlib.sha256(data).hexdigest(),
                          unit_type=kind, destinations=destinations, disposition=disposition))

    def add_range(path, lines, start, end, kind, destinations, disposition="retained", label=""):
        locator = f"L{start + 1}" + (f"-L{end}" if end > start + 1 else "")
        add(path, locator + label, "".join(lines[start:end]).encode(), kind, destinations, disposition)

    path = "life.md"
    lines = lines_of(blob(ref, path))
    section_names = dict(SECTIONS)
    seen = []
    section = "VERSION"
    current_question = None
    extraction_sections = {slug for _, slug in SECTIONS} - {"06-detection-model", "12-references"}
    # Pinned purely methodological/framing blocks, not claims about observed material.
    narrative_lines = {25, 31, 33, 35, 42, 204, 360}
    for start, end in blocks(lines):
        first = lines[start].rstrip("\n")
        heading = ATX.fullmatch(first)
        kind = "paragraph"
        if heading:
            if heading[1] == "##":
                seen.append(heading[2])
                section = section_names[heading[2]]
                current_question = None
            kind = "other"
        elif first == "---" and start == 0:
            kind = "metadata"
        elif first.startswith("|"):
            kind = "table"
        elif first.startswith("!["):
            kind = "figure"
        elif first.startswith("$$"):
            kind = "equation"
        elif first.startswith("::: {#refs}"):
            kind = "other"
        if kind == "metadata":
            destinations = ["manuscript/metadata.yaml"]
        elif section == "VERSION":
            destinations = ["VERSION"]
        else:
            destinations = [f"manuscript/sections/{section}.md"]
        answer = re.match(r"^\*\*(\d+)\. ", first)
        if answer and section in ("08-audit-v03", "10-terrestrial-v05"):
            current_question = f"Q-V{'03' if section == '08-audit-v03' else '05'}-{int(answer[1]):02d}"
        if current_question and not heading:
            destinations.append(records[current_question])
        if kind == "figure":
            destinations.extend(["figures/turbidity-fr.png", *analysis_paths((4,))])
        if first.startswith("| Case |"):
            destinations.extend(records[f"C-{n:03d}"] for n in range(1, 16))
        destinations.extend(records[f"C-{number:03d}"] for number, spans in CASE_SPANS.items()
                            if any(lo <= start + 1 <= hi for lo, hi in spans))
        extraction = (section in extraction_sections and kind in {"paragraph", "table", "figure"}
                      and start + 1 not in narrative_lines)
        if extraction:
            destinations.append("claims/")
        add_range(path, lines, start, end, kind, destinations, "pending" if extraction else "retained")
    if seen != list(section_names):
        raise ValueError(f"manuscript headings differ from the split map: {seen}")
    if sum(u["unit_type"] == "table" for u in units) != snapshot["tables"]:
        raise ValueError("manuscript table count differs from M00")

    for name, numbers in snapshot["questions"].items():
        path = f"iterations/{name}"
        version = name.split(".")[1]
        lines = lines_of(blob(ref, path))
        questions = list(question_blocks(lines))
        if [n for n, _, _ in questions] != numbers:
            raise ValueError(f"{path}: question numbering differs from M00")
        # Also map the historical plan framing, headings and bibliography placement.
        covered = {i for _, start, end in questions for i in range(start, end)}
        by_start = {start: (number, end) for number, start, end in questions}
        ordinary = dict(blocks(lines))
        for start in sorted(set(by_start) | (ordinary.keys() - covered)):
            if start in by_start:
                number, end = by_start[start]
                dest = records[f"Q-V{version.zfill(2)}-{number:02d}"]
                add_range(path, lines, start, end, "question", [path, dest])
            else:
                end = ordinary[start]
                add_range(path, lines, start, end, "other", [path])

    path = "references.bib"
    lines = lines_of(blob(ref, path))
    entries = [(i, m[1]) for i, line in enumerate(lines) if (m := BIB_KEY.match(line))]
    if [key for _, key in entries] != snapshot["bibliography_keys"]:
        raise ValueError("bibliography key order differs from M00")
    for pos, (start, key) in enumerate(entries):
        end = entries[pos + 1][0] if pos + 1 < len(entries) else len(lines)
        while end > start and not lines[end - 1].strip():
            end -= 1
        add_range(path, lines, start, end, "other", [path, records[f"SRC-{key}"]], label=f" @{key}")

    for path, numbers in SCRIPT_RECORDS.items():
        add(path, "whole file", "".join(lines_of(blob(ref, path))).encode(), "other",
            [path, *analysis_paths(numbers)])
    for path, kind, destinations in (
        ("figures/turbidity-fr.png", "figure", analysis_paths((4,))),
        ("iterations/uwins-citations-v0.4.0.tsv", "other", [records["SRC-uwins"]]),
    ):
        data = blob(ref, path)
        if kind != "figure":
            data = "".join(lines_of(data)).encode()
        add(path, "whole file", data, kind, [path, *destinations])

    path = "README.md"
    lines = lines_of(blob(ref, path))
    h2 = list((i, m[0]) for i, line in enumerate(lines)
              if (m := ATX.fullmatch(line.rstrip("\n"))) and m[1] == "##")
    for pos, (start, title) in enumerate(h2):
        if title not in README_RECORDS and title != "## Build":
            continue
        end = h2[pos + 1][0] if pos + 1 < len(h2) else len(lines)
        items = [(i, int(m[1])) for i in range(start, end)
                 if (m := re.match(r"^(\d+)\. ", lines[i]))]
        spans = [(start, items[0][0] if items else end, ())]
        for idx, (i, number) in enumerate(items):
            next_start = items[idx + 1][0] if idx + 1 < len(items) else end
            spans.append((i, next_start, README_RECORDS[title][number]))
        for lo, hi, numbers in spans:
            while hi > lo and not lines[hi - 1].strip():
                hi -= 1
            add_range(path, lines, lo, hi, "other", [path, *analysis_paths(numbers)])
    return dict(schema_version=1, baseline_commit=ref, units=units)


def later_releases(baseline):
    releases = []
    previous = baseline
    for tag, scope in LATER_SCOPE.items():
        commit = git("rev-parse", f"{tag}^{{commit}}").decode().strip()
        changes = git("diff", "--name-status", "--no-renames", previous, commit, "--",
                      "life.md", "README.md", "references.bib", "analyses", "iterations", "figures")
        paths = [line.split("\t", 1) for line in changes.decode("utf-8").splitlines()]
        releases.append(dict(tag=tag, comparison_base=previous, commit=commit, scope=scope,
                             changed=[dict(path=path, change=status) for status, path in paths]))
        previous = commit
    return dict(baseline_commit=baseline, releases=releases)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="compare without writing")
    args = parser.parse_args()
    migration = ROOT / "migration"
    snapshot = json.loads((migration / "baseline.json").read_text(encoding="utf-8"))
    ledger = json.loads((migration / "id-map.json").read_text(encoding="utf-8"))
    records = {record["id"]: record["path"] for record in ledger["records"]}
    inventory = coverage(snapshot, records)
    outputs = {"coverage.json": inventory, "later-releases.json": later_releases(snapshot["commit"])}
    for filename, value in outputs.items():
        path = migration / filename
        expected = json.dumps(value, indent=2, ensure_ascii=False) + "\n"
        if args.check:
            if not path.exists() or path.read_text(encoding="utf-8") != expected:
                parser.exit(1, f"{path.relative_to(ROOT)} is stale; run python tools/inventory.py\n")
        else:
            path.write_text(expected, encoding="utf-8", newline="\n")
    totals = Counter(unit["unit_type"] for unit in inventory["units"])
    print(f"{len(inventory['units'])} baseline units, {dict(sorted(totals.items()))}; "
          f"{len(outputs['later-releases.json']['releases'])} later releases")


if __name__ == "__main__":
    main()
