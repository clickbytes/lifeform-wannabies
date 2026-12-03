"""Read LIFE records and validate their local metadata contracts."""
import argparse
import json
import math
from functools import lru_cache
from pathlib import Path

import yaml
from jsonschema import Draft202012Validator, FormatChecker

ROOT = Path(__file__).resolve().parents[1]
DIRECTORIES = {
    "source": "sources", "case": "cases", "claim": "claims",
    "question": "questions", "decision": "decisions", "analysis": "analyses/records",
    "overlooked": "cards",
}
MANIFESTS = {
    "baseline": "migration/baseline.json",
    "ledger": "migration/id-map.json", "coverage": "migration/coverage.json",
    "datasets": "data/manifest.json", "manuscript": "manuscript/manifest.json",
}


class RecordError(ValueError):
    pass


def distinct_mapping(pairs):
    result = {}
    for key, value in pairs:
        if not isinstance(key, str):
            raise RecordError(f"{key!r}: expected a string key")
        if key in result:
            raise RecordError(f"{key}: duplicate key")
        result[key] = value
    return result


class RecordLoader(yaml.SafeLoader):
    def construct_mapping(self, node, deep=False):
        return distinct_mapping(self.construct_pairs(node, deep=deep))


def json_types(value, location="$", active=None):
    if isinstance(value, (dict, list)):
        active = set() if active is None else active
        if id(value) in active:
            raise RecordError(f"{location}: circular YAML value")
        active.add(id(value))
        for key, item in (value.items() if isinstance(value, dict) else enumerate(value)):
            json_types(item, f"{location}.{key}", active)
        active.remove(id(value))
    elif type(value) not in (str, int, float, bool, type(None)):
        raise RecordError(f"{location}: expected JSON-compatible value (quote ISO dates)")
    elif isinstance(value, float) and not math.isfinite(value):
        raise RecordError(f"{location}: expected a finite number")


@lru_cache
def validator(kind):
    schema = json.loads((ROOT / "schemas/records.json").read_text(encoding="utf-8"))
    return Draft202012Validator(
        {"$defs": schema["$defs"], "$ref": f"#/$defs/{kind}"},
        format_checker=FormatChecker(),
    )


def validate(value, kind, root=ROOT, links=True):
    json_types(value)
    if kind not in (*DIRECTORIES, *MANIFESTS):
        raise RecordError(f"kind: unknown record type {kind!r}")
    if kind == "overlooked" and "result" in value and value.get("status") != "complete":
        raise RecordError("result: not allowed unless status is complete")
    for error in validator(kind).iter_errors(value):
        field = ".".join(map(str, error.absolute_path)) or "$"
        raise RecordError(f"{field}: {error.message}")
    if kind == "question":
        if value["series"] != "new":
            prefix = {"v0.3.0": "03", "v0.5.0": "05"}[value["series"]]
            if value["id"] != f"Q-V{prefix}-{value['legacy_number']:02}":
                raise RecordError("id: disagrees with historical series or number")
        if value["id"] in value["depends_on"]:
            raise RecordError("depends_on: question depends on itself")
    if kind == "source" and value["id"] != "SRC-" + value["bib_key"]:
        raise RecordError("id: disagrees with bibliography key")
    if kind == "overlooked":
        # The schema cannot compare two dates or look at the filesystem.
        if value["prediction"]["date"] > value["date"]:
            raise RecordError("prediction.date: later than the card date")
        source_id = value["observation"]["source_id"]
        # A source record is filed under its bibliography key, as migration/id-map.json
        # reserves the path, and its id is that key with SRC- in front.
        stem = source_id[len("SRC-"):]
        if links and not (root / "sources" / f"{stem}.md").is_file():
            raise RecordError(f"observation.source_id: no source record sources/{stem}.md")
        names = set()
        for index, history in enumerate(value["histories"]):
            if history["name"] in names:
                raise RecordError(f"histories.{index}.name: duplicate history name")
            names.add(history["name"])
            if not (root / "simulations" / history["model"]).is_dir():
                raise RecordError(f"histories.{index}.model: no directory "
                                  f"simulations/{history['model']}")


def read_record(path, kind=None, root=ROOT):
    try:
        lines = path.read_text(encoding="utf-8").splitlines(keepends=True)
        delimiters = [i for i, line in enumerate(lines) if line.rstrip("\r\n") == "---"]
        if len(delimiters) < 2 or delimiters[0] != 0:
            raise RecordError("front matter: expected opening and closing --- lines")
        end = delimiters[1]
        value = yaml.load("".join(lines[1:end]), Loader=RecordLoader)
        if not isinstance(value, dict):
            raise RecordError("front matter: expected mapping")
        # A template carries a placeholder source id that has no record.
        links = (root / "templates").resolve() not in path.resolve().parents
        validate(value, kind or value.get("kind"), root, links)
        return value, "".join(lines[end + 1:])
    except (ValueError, yaml.YAMLError) as exc:
        raise RecordError(f"{path}: {exc}") from exc


def validate_checkout(root=ROOT):
    counts = {}
    for kind, directory in DIRECTORIES.items():
        paths = sorted(p for p in (root / directory).glob("*.md") if p.name != "README.md")
        for path in paths:
            read_record(path, kind, root)
        counts[kind] = len(paths)
    for kind, name in MANIFESTS.items():
        path = root / name
        if path.exists():
            try:
                validate(json.loads(path.read_text(encoding="utf-8"),
                                    object_pairs_hook=distinct_mapping), kind)
            except ValueError as exc:
                raise RecordError(f"{path}: {exc}") from exc
    return counts


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("paths", nargs="*", type=Path, help="Individual Markdown records")
    args = parser.parse_args()
    try:
        if args.paths:
            for path in args.paths:
                print(read_record(path)[0]["id"])
        else:
            print(json.dumps(validate_checkout(), sort_keys=True))
    except (OSError, RecordError) as exc:
        parser.exit(1, f"{exc}\n")
