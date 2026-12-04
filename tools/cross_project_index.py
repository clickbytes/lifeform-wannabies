"""Index local cross-project reports without counting unresolved evidence as independent.

    python -B tools/cross_project_index.py --report owner/name=PATH [--report ...]
    python -B tools/cross_project_index.py --report owner/name=PATH [--report ...] --check

The report paths are command arguments so the index contains no workstation-specific paths.
"""

import argparse
import hashlib
import json
import re
import subprocess
import sys
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
OUTPUT = Path("findings/cross-project-index.json")
REPORT_SCHEMA = "life-cross-project-findings/1"
INDEX_SCHEMA = "life-cross-project-index/1"
EXPECTED = {
    "clickbytes/lifeform-wannabies",
    "clickbytes/origins-of-organization",
    "clickbytes/recurrent-abiogenesis",
    "clickbytes/recurrent-abiogenesis-supplement",
    "clickbytes/fate-of-carbon",
}


def git(*args):
    return subprocess.check_output(
        ["git", "-c", f"safe.directory={ROOT}", "-C", str(ROOT), *args],
        text=True,
        encoding="utf-8",
    ).strip()


def revision_and_clean(output_path):
    revision = git("rev-parse", "HEAD")
    rel_output = output_path.resolve().relative_to(ROOT).as_posix()
    changes = git("status", "--porcelain", "--untracked-files=all")
    remaining = []
    for line in changes.splitlines():
        changed_path = line[3:].strip().replace("\\", "/")
        if changed_path != rel_output:
            remaining.append(line)
    return revision, not remaining


def parse_report_arg(value):
    repository, separator, raw_path = value.partition("=")
    if not separator or not re.fullmatch(r"[^/]+/[^/]+", repository):
        raise argparse.ArgumentTypeError("use owner/name=path")
    path = Path(raw_path)
    if not path.is_file():
        raise argparse.ArgumentTypeError(f"report does not exist: {path}")
    return repository, path.resolve()


def validate_project(report, expected_repository, report_path):
    if report.get("schema") != REPORT_SCHEMA:
        raise ValueError(f"{report_path}: expected {REPORT_SCHEMA}")
    if report.get("repository") != expected_repository:
        raise ValueError(f"{report_path}: repository does not match {expected_repository}")
    if not re.fullmatch(r"[0-9a-f]{40}", report.get("revision", "")):
        raise ValueError(f"{report_path}: revision must be a full Git SHA")
    if not isinstance(report.get("working_tree_clean"), bool):
        raise ValueError(f"{report_path}: working_tree_clean must be boolean")
    if not isinstance(report.get("findings"), list):
        raise ValueError(f"{report_path}: findings must be an array")
    for finding in report["findings"]:
        if not isinstance(finding, dict):
            raise ValueError(f"{report_path}: every finding must be an object")
        for field in ("id", "title", "type", "native_type", "status", "statement", "next_step"):
            if not isinstance(finding.get(field), str) or not finding[field].strip():
                raise ValueError(f"{report_path}: finding {field} must be a non-empty string")
        source = finding.get("source")
        method = finding.get("method")
        if not isinstance(source, dict) or not isinstance(source.get("record_path"), str) or not source["record_path"]:
            raise ValueError(f"{report_path}: finding must have a source record path")
        if not isinstance(method, dict) or not isinstance(finding.get("limits"), list) or not finding["limits"]:
            raise ValueError(f"{report_path}: finding must include a method and at least one limitation")


def render(report_args, output_path):
    projects = []
    references = []
    evidence_groups = defaultdict(list)
    unresolved = []
    external_ids = defaultdict(list)
    seen = set()

    for repository, path in sorted(report_args, key=lambda item: item[0]):
        raw = path.read_bytes()
        report = json.loads(raw.decode("utf-8-sig"))
        validate_project(report, repository, path)
        revision = report["revision"]
        clean = report["working_tree_clean"]
        projects.append({
            "repository": repository,
            "revision": revision,
            "working_tree_clean": clean,
            "report_path": "findings/cross-project.json",
            "report_sha256": hashlib.sha256(raw).hexdigest(),
            "finding_count": len(report["findings"]),
        })
        for finding in report["findings"]:
            key = f"{repository}:{finding['id']}"
            if key in seen:
                raise ValueError(f"duplicate finding key: {key}")
            seen.add(key)
            source = finding["source"]
            source_url = None
            if clean:
                source_url = (
                    f"https://github.com/{repository}/blob/{revision}/"
                    f"{source['record_path']}"
                )
            reference = {
                "key": key,
                "repository": repository,
                "id": finding["id"],
                "title": finding["title"],
                "type": finding["type"],
                "native_type": finding["native_type"],
                "status": finding["status"],
                "statement": finding["statement"],
                "observed_unit": finding.get("observed_unit"),
                "method": finding["method"],
                "limits": finding["limits"],
                "next_step": finding["next_step"],
                "report_revision": revision,
                "working_tree_clean": clean,
                "source_record_path": source["record_path"],
                "source_locator": source.get("locator"),
                "source_url": source_url,
                "external_id": source.get("external_id"),
                "evidence_group": finding.get("evidence_group"),
                "novelty": finding.get("novelty", "unknown"),
                "novelty_search": finding.get("novelty_search"),
                "missing_fields": [
                    field for field, value in (
                        ("observed_unit", finding.get("observed_unit")),
                        ("source.locator", source.get("locator")),
                        ("method.description", finding.get("method", {}).get("description")),
                    ) if value is None
                ],
            }
            references.append(reference)
            group = finding.get("evidence_group")
            if group is None:
                unresolved.append(key)
            else:
                evidence_groups[f"{repository}:{group}"].append(key)
            external_id = source.get("external_id")
            if external_id:
                external_ids[external_id].append(key)

    revision, clean = revision_and_clean(output_path)
    index = {
        "schema": INDEX_SCHEMA,
        "revision": revision,
        "working_tree_clean": clean,
        "projects": projects,
        "missing_projects": sorted(EXPECTED - {project["repository"] for project in projects}),
        "findings": references,
        "evidence_groups": [
            {"id": group, "members": members}
            for group, members in sorted(evidence_groups.items())
        ],
        "unresolved_evidence_groups": unresolved,
        "shared_external_ids_for_review": [
            {"external_id": external_id, "members": members, "relationship": "publication identifier only; study independence unresolved"}
            for external_id, members in sorted(external_ids.items()) if len(members) > 1
        ],
    }
    return (json.dumps(index, indent=2, ensure_ascii=False) + "\n").encode("utf-8")


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    parser.add_argument("--report", action="append", type=parse_report_arg, required=True,
                        help="local project report as owner/name=path; repeat for each project")
    parser.add_argument("--out", help="write the index to this path")
    parser.add_argument("--check", action="store_true", help="compare the saved index with its reports")
    args = parser.parse_args(argv)
    repositories = [repository for repository, _ in args.report]
    if len(repositories) != len(set(repositories)):
        parser.error("pass at most one report per repository")
    output_path = (ROOT / (args.out or OUTPUT)).resolve()
    data = render(args.report, output_path)
    if args.check:
        if not output_path.is_file() or output_path.read_bytes() != data:
            print(f"{OUTPUT.as_posix()}:1: STALE: regenerate with the same --report arguments", file=sys.stderr)
            return 1
    else:
        output_path.parent.mkdir(parents=True, exist_ok=True)
        output_path.write_bytes(data)
    return 0


if __name__ == "__main__":
    sys.exit(main())
