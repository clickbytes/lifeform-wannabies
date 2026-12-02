"""List simulation directories at Git revisions without switching branches."""

import argparse
import json
from pathlib import Path
import shutil
import subprocess


def git(*args):
    root = Path.cwd().resolve()
    command = ["git", "-c", f"safe.directory={root.as_posix()}", *args]
    if shutil.which("rtk"):
        command = ["rtk", "proxy", *command]
    return subprocess.check_output(command)


def revisions(ref):
    if ref is not None:
        commit = git("rev-parse", "--verify", "--end-of-options", ref + "^{commit}")
        return [(ref, commit.decode("ascii").strip())]

    refs = git("for-each-ref", "--format=%(refname)%09%(objectname)%09%(symref)",
               "refs/heads", "refs/remotes")
    result = []
    for line in refs.decode("utf-8").splitlines():
        name, commit, symbolic_target = line.split("\t")
        if not symbolic_target:
            result.append((name, commit))
    return result


def packages(commit):
    entries = git("ls-tree", "--full-tree", "-d", "-z", commit, "--", "simulations/")
    result = []
    for entry in entries.split(b"\0"):
        if not entry:
            continue
        metadata, path = entry.split(b"\t", 1)
        _, kind, oid = metadata.split()
        if kind == b"tree":
            result.append({"path": path.decode("utf-8"), "tree": oid.decode("ascii")})
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ref", help="inspect one branch, tag or commit")
    parser.add_argument("--json", action="store_true", help="emit full commit and tree IDs")
    args = parser.parse_args()

    cache = {}
    catalog = []
    try:
        for ref, commit in revisions(args.ref):
            if commit not in cache:
                cache[commit] = packages(commit)
            catalog.append({"ref": ref, "commit": commit, "simulations": cache[commit]})
    except subprocess.CalledProcessError as error:
        return error.returncode

    if args.json:
        print(json.dumps(catalog, indent=2))
    elif not catalog:
        print("No local or remote-tracking branches found.")
    else:
        for version in catalog:
            print(f"{version['ref']}  {version['commit'][:12]}")
            for package in version["simulations"]:
                print(f"  {package['path']}  {package['tree'][:12]}")
            if not version["simulations"]:
                print("  (no committed simulations)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
