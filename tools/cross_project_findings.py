"""Generate Project LIFE's cross-project report from its observation cards.

This is a separate interface from tools/findings.py and does not change the
clickbytes-findings/1 output. Missing fields stay null and are described in
limits; this generator does not infer a unit or primary-source locator.

    python -B tools/cross_project_findings.py
    python -B tools/cross_project_findings.py --check
"""

import argparse
import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
OUTPUT = Path("findings/cross-project.json")
SCHEMA = "life-cross-project-findings/1"
TYPES = {"observation", "model_result", "interpretation", "conjecture"}


def scalar(raw):
    raw = raw.strip()
    if raw.startswith('"'):
        try:
            return json.loads(raw)
        except json.JSONDecodeError:
            return raw[1:-1]
    if raw.startswith("'"):
        return raw[1:-1].replace("''", "'")
    return raw


def front_matter(path):
    lines = path.read_text(encoding="utf-8").splitlines()
    if not lines or lines[0] != "---":
        raise ValueError(f"{path}: missing front matter")
    try:
        end = lines.index("---", 1)
    except ValueError as exc:
        raise ValueError(f"{path}: unterminated front matter") from exc
    found = {}
    parent = ""
    for line in lines[1:end]:
        top = re.match(r"([A-Za-z_]+):(?:\s+(.*))?$", line)
        sub = re.match(r"  ([A-Za-z_]+):\s+(.*)$", line)
        if top:
            parent = top.group(1)
            if top.group(2):
                found[parent] = scalar(top.group(2))
        elif sub and parent:
            found[f"{parent}.{sub.group(1)}"] = scalar(sub.group(2))
    return found


def repository():
    citation = (ROOT / "CITATION.cff").read_text(encoding="utf-8")
    match = re.search(r'^repository-code:\s*["\']?([^"\'\s]+)', citation, re.M)
    if not match:
        raise ValueError("CITATION.cff does not declare repository-code")
    value = match.group(1).rstrip("/")
    return value.removeprefix("https://github.com/")


def revision_and_clean(output_path):
    def git(*args):
        return subprocess.check_output(
            ["git", f"-c", f"safe.directory={ROOT}", "-C", str(ROOT), *args],
            text=True,
            encoding="utf-8",
        ).strip()

    revision = git("rev-parse", "HEAD")
    relative_output = output_path.resolve().relative_to(ROOT).as_posix()
    changes = git("status", "--porcelain", "--untracked-files=all")
    remaining = []
    for line in changes.splitlines():
        path = line[3:].strip().replace("\\", "/")
        if path != relative_output:
            remaining.append(line)
    return revision, not remaining


def plain(value):
    return re.sub(r"\s+", " ", str(value or "")).strip()


def source_unit(card, is_result=False):
    if is_result:
        return None
    return plain(card.get("observer.fractions")) or None


def method_description(card, is_result=False):
    if is_result:
        return plain(card.get("result.method")) or None
    parts = []
    for key, label in (("observer.moments", "time points"),
                       ("observer.depths", "depth handling"),
                       ("observer.channels", "channel/instrument")):
        value = plain(card.get(key))
        if value:
            parts.append(f"{label}: {value}")
    return "; ".join(parts) or None


def limitations(card, result=False):
    limits = []
    reading = plain(card.get("observation.reading_note"))
    reading_level = plain(card.get("observation.reading_level"))
    found = plain(card.get("observation.found_in_source"))
    if reading:
        limits.append(reading)
    elif reading_level:
        limits.append(f"The source was read at level {reading_level}; see the card for scope.")
    if found == "false":
        limits.append("The source record says this repository-derived statement was not found verbatim in the cited source.")
    missing = plain(card.get("deciding_record.missing"))
    if missing:
        limits.append(f"The deciding record is missing: {missing}")
    if result and plain(card.get("result.outcome")) == "no_record":
        limits.append("This is a bounded search result; it is not a measured biological negative.")
    if result and not plain(card.get("result.method")):
        limits.append("The closing result has no structured method or model-version field in the card.")
    if result and not plain(card.get("result.unit")):
        limits.append("The closing result has no structured observation-unit field in the card.")
    if not limits:
        limits.append("The card does not state a further limitation; follow its observer and deciding-record sections.")
    return limits


def next_step(card):
    missing = plain(card.get("deciding_record.missing"))
    if missing:
        return missing
    return "Use the measurement and closure criterion recorded in the card's 'What would close it' section."


def finding(card_path, card, is_result=False):
    card_id = card["id"]
    outcome = plain(card.get("result.outcome"))
    if is_result:
        identifier = card_id + "-R"
        title = plain(card["title"]) + ": result " + (outcome or "recorded")
        statement = plain(card.get("result.summary") or card.get("result.text"))
        if not statement:
            raise ValueError(f"{card_path}: result has no statement")
        native_type = f"overlooked-observation card result/{outcome or 'unspecified'}"
        kind = "observation" if outcome == "no_record" else "model_result"
        status = outcome or "open"
    else:
        identifier = card_id
        title = plain(card["title"])
        statement = plain(card.get("observation.statement"))
        if not statement:
            raise ValueError(f"{card_path}: observation has no statement")
        native_type = "overlooked-observation card"
        kind = "observation"
        status = plain(card.get("status")) or "unknown"

    locator = plain(card.get("observation.locator")) or None
    return {
        "id": identifier,
        "title": title,
        "type": kind,
        "native_type": native_type,
        "status": status,
        "statement": statement,
        "observed_unit": source_unit(card, is_result),
        "source": {
            "record_path": card_path.as_posix(),
            "locator": locator,
            "external_id": None,
        },
        "method": {
            "description": method_description(card, is_result),
            "version": None,
        },
        "limits": limitations(card, is_result),
        "next_step": next_step(card),
        "evidence_group": plain(card.get("observation.source_id")) or None,
        "novelty": "unknown",
        "novelty_search": None,
    }


def validate(report):
    if report.get("schema") != SCHEMA:
        raise ValueError("wrong report schema")
    if not re.fullmatch(r"[^/]+/[^/]+", report.get("repository", "")):
        raise ValueError("repository must be owner/name")
    if not re.fullmatch(r"[0-9a-f]{40}", report.get("revision", "")):
        raise ValueError("revision must be a full Git SHA")
    if not isinstance(report.get("working_tree_clean"), bool):
        raise ValueError("working_tree_clean must be boolean")
    for item in report.get("findings", []):
        if item.get("type") not in TYPES:
            raise ValueError(f"{item.get('id')}: invalid normalized type")
        for key in ("id", "title", "native_type", "status", "statement", "next_step"):
            if not isinstance(item.get(key), str) or not item[key].strip():
                raise ValueError(f"{item.get('id')}: {key} must be a non-empty string")
        if item.get("observed_unit") is not None and not isinstance(item["observed_unit"], str):
            raise ValueError(f"{item['id']}: observed_unit must be string or null")
        if not isinstance(item.get("source"), dict) or not item["source"].get("record_path"):
            raise ValueError(f"{item['id']}: source.record_path is required")
        if item["source"].get("locator") is not None and not isinstance(item["source"]["locator"], str):
            raise ValueError(f"{item['id']}: source.locator must be string or null")
        if not isinstance(item.get("method"), dict):
            raise ValueError(f"{item['id']}: method is required")
        if item["method"].get("description") is not None and not isinstance(item["method"]["description"], str):
            raise ValueError(f"{item['id']}: method.description must be string or null")
        if not isinstance(item.get("limits"), list) or not item["limits"]:
            raise ValueError(f"{item['id']}: at least one limitation is required")
        if item.get("novelty") != "unknown" or item.get("novelty_search") is not None:
            raise ValueError(f"{item['id']}: novelty requires a dated search record")


def render(output_path):
    findings = []
    for path in sorted((ROOT / "cards").glob("OC-*.md")):
        fields = front_matter(path)
        relative = path.relative_to(ROOT).as_posix()
        findings.append(finding(Path(relative), fields))
        if plain(fields.get("result.outcome")) and (fields.get("result.summary") or fields.get("result.text")):
            findings.append(finding(Path(relative), fields, is_result=True))
    revision, clean = revision_and_clean(output_path)
    report = {
        "schema": SCHEMA,
        "repository": repository(),
        "revision": revision,
        "working_tree_clean": clean,
        "findings": findings,
    }
    validate(report)
    return (json.dumps(report, indent=2, ensure_ascii=False) + "\n").encode("utf-8")


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--out", help="write report to this file")
    mode.add_argument("--check", action="store_true", help="compare the saved report with current cards")
    args = parser.parse_args(argv)
    output_path = (ROOT / (args.out or OUTPUT)).resolve()
    data = render(output_path)
    if args.check:
        if not output_path.is_file() or output_path.read_bytes() != data:
            print(f"{output_path.relative_to(ROOT).as_posix()}:1: STALE: regenerate with --out {OUTPUT.as_posix()}", file=sys.stderr)
            return 1
    else:
        output_path.parent.mkdir(parents=True, exist_ok=True)
        output_path.write_bytes(data)
    return 0


if __name__ == "__main__":
    sys.exit(main())
