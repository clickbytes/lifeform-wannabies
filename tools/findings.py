"""The project's findings as one JSON document, for the clickbytes index. Standard library only: the index runs it on a bare clone, without PyYAML.

    python tools/findings.py              print the findings as JSON
    python tools/findings.py --out FILE   write them to FILE
    python tools/findings.py --check      verify the saved project report

The index (github.com/clickbytes/clickbytes) runs this command on a fresh clone and compiles its README from what
it prints. The saved copy in findings/ lets readers inspect the same report offline.
Its shape is the index's contract, `clickbytes-findings/1`.

What is reported here, and what is not. Each overlooked-observation card gives a claim: its observation statement,
and a status taken from how the card closed. A closed card also gives a second claim, its result (id suffix -R). A card that closed without separating its two histories
(`no_record`, `does_not_distinguish`) is `open`: the observation is real, the explanation is not settled. A card
that separated them is `computed`. Novelty is `unknown`, because nothing in the records says whether anyone has
reported the observation before, and this script does not guess; the index ranks, this reports. Open questions
come from the research register, and the last decision is the highest-numbered file in decisions/.
"""
import argparse
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SCHEMA = "clickbytes-findings/1"
STATUSES = ["assumed", "reported", "checked", "reproduced", "computed", "derived", "open", "refuted", "withdrawn"]
STATEMENT_LIMIT = 400
SNAPSHOT = Path("findings/lifeform-wannabies.json")
UNRESOLVED = {"no_record", "does_not_distinguish"}


def first_sentence(text, limit=230):
    text = plain(text)
    # Not after a lone capital, which is an initial ("Matthew J. Rau"), not a full stop.
    match = re.match(r"(.+?(?<![A-Z])[.!?])(\s|$)", text)
    sentence = match.group(1) if match else text
    return sentence if len(sentence) <= limit else sentence[: limit - 1].rstrip() + "…"


def scalar(raw):
    raw = raw.strip()
    if raw.startswith('"'):
        return json.loads(raw)
    if raw.startswith("'"):
        return raw[1:-1].replace("''", "'")
    return raw


def front_matter(path):
    """Top-level scalars and the scalars one level down of a record's front matter, as {"key": v, "key.sub": v}.

    A reader for exactly the fields used here. Validation of the records is tools/records.py's job.
    """
    lines = path.read_text(encoding="utf-8").splitlines()
    if not lines or lines[0] != "---":
        raise ValueError(f"{path}: no front matter")
    end = lines.index("---", 1)
    found, parent = {}, ""
    for line in lines[1:end]:
        top = re.match(r"([A-Za-z_]+):(?:\s+(.*))?$", line)
        sub = re.match(r"  ([A-Za-z_]+):\s+(.*)$", line)
        if top:
            parent = top.group(1)
            if top.group(2):
                found[parent] = scalar(top.group(2))
        elif sub and parent:
            found[f"{parent}.{sub.group(1)}"] = scalar(sub.group(2))
    return found, "\n".join(lines[end + 1:])


def plain(text, limit=None):
    text = re.sub(r"\s+", " ", str(text or "")).strip()
    return text if limit is None or len(text) <= limit else text[: limit - 1].rstrip() + "…"


def repository(root):
    match = re.search(r'^repository-code:\s*"?([^"\s]+)', (root / "CITATION.cff").read_text(encoding="utf-8"), re.M)
    return match.group(1) if match else ""


def version(root):
    match = re.search(r'^version:\s*"?([^"\s]+)', (root / "CITATION.cff").read_text(encoding="utf-8"), re.M)
    return match.group(1) if match else ""


def claim(path, root):
    card, _ = front_matter(path)
    outcome = card.get("result.outcome", "")
    if card.get("status") == "complete" and outcome and outcome not in UNRESOLVED:
        status = "computed"
    else:
        status = "open"
    return {
        "id": card["id"],
        "path": path.relative_to(root).as_posix(),
        "title": plain(card["title"]),
        "type": "observation",
        "status": status,
        "novelty": "unknown",
        "statement_check": "not found" if card.get("observation.found_in_source") == "false" else "found",
        # Cards have a research date but no release of introduction in their record.
        "introduced": "",
        "statement": plain(card["observation.statement"], STATEMENT_LIMIT),
    }


def result_claim(path, root):
    """The card's closing result as a second claim, or None while the card has none."""
    card, _ = front_matter(path)
    outcome, text = card.get("result.outcome", ""), card.get("result.text", "")
    if not outcome or not text:
        return None
    # An absence that was looked for and found absent is `checked`; a measurement is `computed`.
    status = "checked" if outcome == "no_record" else "computed"
    return {
        "id": card["id"] + "-R",
        "path": path.relative_to(root).as_posix(),
        "title": plain(card["title"]) + ": the card closed as " + outcome.replace("_", " "),
        "type": "observation" if status == "checked" else "computation",
        "status": status,
        "novelty": "unknown",
        "statement_check": "not compared",
        "introduced": "",
        "statement": plain(card.get("result.summary") or text, STATEMENT_LIMIT),
    }


def questions(root):
    register = json.loads((root / "simulations" / "questions.json").read_text(encoding="utf-8"))
    return [{"id": q["id"], "title": plain(q["question"]), "needs": [plain(q["next"])]}
            for q in register["questions"] if q["field"] in ("open", "partial")]


def last_decision(root):
    paths = sorted((root / "decisions").glob("D-*.md"))
    if not paths:
        return None
    record, body = front_matter(paths[-1])
    section = re.search(r"^## Decision\s*\n(.*?)(?=^## |\Z)", body, re.M | re.S)
    return {
        "id": record["id"],
        "path": paths[-1].relative_to(root).as_posix(),
        "title": plain(record["title"]),
        "question": "",
        "closed": "",
        "decision": first_sentence(section.group(1)) if section else plain(record["title"]),
        "direction": None,
    }


def collect(root=ROOT):
    claims = []
    for p in sorted((root / "cards").glob("OC-*.md")):
        claims += [c for c in (claim(p, root), result_claim(p, root)) if c]
    by_status = dict.fromkeys(STATUSES, 0)
    for c in claims:
        by_status[c["status"]] += 1
    open_questions = questions(root)
    register = json.loads((root / "simulations" / "questions.json").read_text(encoding="utf-8"))
    return {
        "schema": SCHEMA,
        "title": "Project LIFE",
        "repository": repository(root),
        "version": version(root),
        "state": "paused",
        "released": None,
        "hypothesis": None,
        "counts": {
            "claims": by_status,
            "questions_open": len(open_questions),
            "questions": len(register["questions"]),
            "decisions_in_force": len(list((root / "decisions").glob("D-*.md"))),
            "iterations_closed": 0,
            "sources": len(list((root / "sources").glob("*.md"))),
            "changes": {"for": 0, "against": 0, "neutral": 0},
        },
        "claims": claims,
        "overturned": [],
        "last_iteration": last_decision(root),
        "open_questions": open_questions,
    }


def render(root=ROOT):
    return json.dumps(collect(root), indent=2, ensure_ascii=False) + "\n"


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--out", help="write the findings to this file instead of printing them")
    mode.add_argument("--check", action="store_true", help="compare the saved report with the current records")
    args = parser.parse_args(argv)
    data = render().encode("utf-8")
    if args.check:
        path = ROOT / SNAPSHOT
        if not path.is_file() or path.read_bytes() != data:
            print(f"{SNAPSHOT.as_posix()}:1: STALE: regenerate with --out {SNAPSHOT.as_posix()}", file=sys.stderr)
            return 1
        return 0
    if args.out:
        # LF on every platform, so the file does not depend on where it was written.
        Path(args.out).write_bytes(data)
    else:
        # Bytes, not text: a Windows console may not encode every character a record holds.
        sys.stdout.buffer.write(data)
    return 0


if __name__ == "__main__":
    sys.exit(main())
