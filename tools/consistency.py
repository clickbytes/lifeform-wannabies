"""Check that tracked Markdown documents agree with each other.

The checker reads every tracked Markdown file and reports, without stopping at
the first problem, one line per finding as ``path:line: CODE: message``.

Checks (error unless noted):

* link-missing, link-absolute, link-ignored (note): relative links must point
  at an existing path. An absolute path is never portable. A missing target
  that git ignores (build output such as ``life.html``) is only a note.
* link-case: the target exists only because this file system ignores case.
  Windows and macOS resolve ``Cards/oc-0001.md``; GitHub and Linux do not, so
  a link checked on a workstation can still be broken where it is read.
* anchor-missing: a ``#fragment`` must match a heading of the target Markdown
  file. Documents here are read both on GitHub and through Pandoc
  (``pandoc.yaml`` says ``from: markdown``, not ``gfm``), and the two rules
  make different identifiers (GitHub drops periods; Pandoc keeps them and
  drops leading digits). A fragment is accepted when either rule, or an
  explicit ``<a id>``/``{#id}`` anchor, produces it.
* cite-unknown: a ``[@key]`` citation must name an entry of ``references.bib``.
  Only keys inside a bracket group are read; bare ``@name`` and email
  addresses are not citations.
* bibkey-unknown, bibkey-duplicate: ``bib_key`` of each ``sources/*.md`` record
  must be in ``references.bib`` and claimed once.
* hash-mismatch, hash-target-missing: a 64-hex SHA-256 immediately followed by
  ``<!-- sha256:path/to/file -->`` must equal the file's digest. The path is
  tried relative to the repository root, then to the document.
* hash-inconsistent: two distinct 64-hex strings in the walked files that
  differ in at most HASH_TYPO_DISTANCE (2) positions. Independent SHA-256
  values differ in about 60 of 64 positions, so two or fewer is a typo, not
  a coincidence.
* hash-unverified (note): every other hash, whose subject the tool cannot know.

Walked files come from ``git ls-files`` (a directory walk when there is no
repository). ``templates/``, ``docs/migration/``, ``build/`` and ignored
paths are skipped. Fenced code, inline code and HTML comments are ignored by
every check, with one exception: hashes are collected from inline code too,
because that is where this repository writes them. There is no network access,
nothing from the repository is imported or run, and no file is ever written.
"""
import argparse
import fnmatch
import hashlib
import json
import os
import re
import subprocess
import sys
from collections import namedtuple
from pathlib import Path
from urllib.parse import unquote

try:
    from tools.records import ROOT, RecordError, RecordLoader
except ImportError:  # run as a script: tools/ is on sys.path
    from records import ROOT, RecordError, RecordLoader

import yaml

HASH_TYPO_DISTANCE = 2
SKIPPED = ("templates/", "docs/migration/", "build/")

Finding = namedtuple("Finding", "path line code severity message")

HEX64 = re.compile(r"(?<![0-9A-Za-z])[0-9a-fA-F]{64}(?![0-9A-Za-z])")
BOUND = re.compile(r"(?<![0-9A-Za-z])([0-9a-fA-F]{64})(?![0-9A-Za-z])[`*_ \t]*"
                   r"<!--\s*sha256:\s*(\S+?)\s*-->")
SCHEME = re.compile(r"^(?:[A-Za-z][A-Za-z0-9+.-]+:|//)")
DRIVE = re.compile(r"^[A-Za-z]:[\\/]")
LINK = re.compile(r"\]\(\s*(<[^>\n]*>|(?:[^\s()<>]|\([^\s()]*\))+)")
REFDEF = re.compile(r"^ {0,3}\[[^\]\n]+\]:[ \t]*(<[^>\n]*>|\S+)", re.M)
INLINE_CODE = re.compile(r"(?<!`)(`+)(?!`)(?:(?!\n[ \t]*\n).)*?(?<!`)\1(?!`)", re.S)
COMMENT = re.compile(r"<!--.*?-->", re.S)
FENCE_OPEN = re.compile(r"^[ \t]*(`{3,}|~{3,})")
ATX = re.compile(r"^ {0,3}#{1,6}[ \t]+(.+?)[ \t]*$")
SETEXT = re.compile(r"^ {0,3}(?:=+|-+)[ \t]*$")
ATTR_ID = re.compile(r"\s*\{([^{}]*)\}\s*$")
HTML_ID = re.compile(r"<[A-Za-z][^>]*?\b(?:id|name)\s*=\s*[\"']([^\"']+)[\"']")
CITE_GROUP = re.compile(r"\[([^\[\]]*@[^\[\]]*)\](?!\()")
CITE_KEY = re.compile(r"(?<![\w@.])-?@([A-Za-z0-9_](?:\w|[:.#$%&+?<>~/-](?=\w))*)")
BIB_KEY = re.compile(r"^@\w+\{([^,\s]+),", re.M)


# ---------------------------------------------------------------- masking

def blank(match):
    return re.sub(r"[^\n]", " ", match.group(0))


def mask_front_matter(text):
    lines = text.split("\n")
    if lines[0].strip() != "---":
        return text
    for end in range(1, len(lines)):
        if lines[end].strip() == "---":
            masked = [" " * len(line) for line in lines[:end + 1]]
            return "\n".join(masked + lines[end + 1:])
    return text


def mask_fences(text):
    out, fence = [], None
    for line in text.split("\n"):
        if fence is None:
            opened = FENCE_OPEN.match(line)
            if opened:
                fence = opened.group(1)
                out.append(" " * len(line))
            else:
                out.append(line)
        else:
            closing = re.match(r"^[ \t]*" + re.escape(fence[0]) + "{%d,}[ \t]*$" % len(fence), line)
            if closing:
                fence = None
            out.append(" " * len(line))
    return "\n".join(out)


def prepare(text):
    """Return (fenced, uncommented, masked) views with identical line numbers."""
    text = text.replace("\r\n", "\n")
    fenced = mask_fences(mask_front_matter(text))
    uncommented = COMMENT.sub(blank, fenced)
    masked = INLINE_CODE.sub(blank, uncommented)
    return fenced, uncommented, masked


def line_of(text, pos):
    return text.count("\n", 0, pos) + 1


# ---------------------------------------------------------------- headings

def plain_heading(raw):
    text = re.sub(r"!\[([^\]]*)\]\([^)]*\)", r"\1", raw)
    text = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", text)
    text = re.sub(r"\[([^\]]*)\]\[[^\]]*\]", r"\1", text)
    text = re.sub(r"<[^>]+>", "", text)
    text = text.replace("`", "").replace("*", "").replace("~~", "")
    text = re.sub(r"(?<!\w)_+|_+(?!\w)", "", text)
    text = re.sub(r"\\(.)", r"\1", text)
    return text.strip()


def github_slug(text):
    kept = "".join(c for c in text.lower() if c.isalnum() or c in "-_ ")
    return kept.replace(" ", "-")


def pandoc_slug(text):
    words = ["".join(c for c in word if c.isalnum() or c in "_-.")
             for word in text.lower().split()]
    slug = "-".join(w for w in words if w)
    while slug and not slug[0].isalpha():
        slug = slug[1:]
    return slug or "section"


def heading_ids(text):
    """Every identifier a heading or explicit anchor in ``text`` can have."""
    _, uncommented, masked = prepare(text)
    lines = uncommented.split("\n")
    ids = set(HTML_ID.findall(masked))
    seen_github, seen_pandoc = {}, {}
    for index, line in enumerate(lines):
        raw = None
        match = ATX.match(line)
        if match:
            raw = re.sub(r"[ \t]+#+$", "", match.group(1))
        elif (index and SETEXT.match(line) and lines[index - 1].strip()
              and not re.match(r"^\s*(?:[#>|*+-]|\d+[.)])", lines[index - 1])):
            raw = lines[index - 1]
        if raw is None:
            continue
        attrs = ATTR_ID.search(raw)
        if attrs and "#" in attrs.group(1):
            ids.update(re.findall(r"#([^\s{}.#]+)", attrs.group(1)))
            raw = raw[:attrs.start()]
        text_ = plain_heading(raw)
        for slug, seen in ((github_slug(text_), seen_github),
                           (pandoc_slug(text_), seen_pandoc)):
            count = seen.get(slug, 0)
            seen[slug] = count + 1
            ids.add(slug if count == 0 else f"{slug}-{count}")
    return ids


# ---------------------------------------------------------------- files

def parse_gitignore(root):
    path = root / ".gitignore"
    if not path.is_file():
        return []
    return [line.strip() for line in path.read_text(encoding="utf-8").splitlines()
            if line.strip() and not line.startswith(("#", "!"))]


def ignored_by_patterns(rel, patterns):
    parts = rel.split("/")
    for end in range(1, len(parts) + 1):
        prefix = "/".join(parts[:end])
        for pattern in patterns:
            pat = pattern.rstrip("/")
            if "/" in pat:
                if fnmatch.fnmatchcase(prefix, pat.lstrip("/")):
                    return True
            elif fnmatch.fnmatchcase(parts[end - 1], pat):
                return True
    return False


class Repo:
    def __init__(self, root, use_git=None):
        self.root = Path(root)
        if use_git is None:
            use_git = (self.root / ".git").exists()
        self.use_git = use_git
        self.patterns = parse_gitignore(self.root)

    def git(self, *args):
        return subprocess.run(["git", "-C", str(self.root), *args],
                              capture_output=True, check=False)

    def is_ignored(self, rel):
        if self.use_git:
            try:
                # 0 means ignored and 1 means not. Anything else is git failing,
                # for instance refusing a checkout it does not trust, and that
                # is not an answer: fall back to reading .gitignore.
                code = self.git("check-ignore", "-q", "--", rel).returncode
                if code in (0, 1):
                    return code == 0
            except OSError:
                pass
        return ignored_by_patterns(rel, self.patterns)

    def markdown_files(self):
        names = None
        if self.use_git:
            try:
                done = self.git("ls-files", "-z", "*.md")
                if done.returncode == 0:
                    names = [n for n in done.stdout.decode("utf-8").split("\0") if n]
            except OSError:
                pass
        if names is None:
            names = [p.relative_to(self.root).as_posix() for p in self.root.rglob("*.md")
                     if ".git" not in p.relative_to(self.root).parts]
            names = [n for n in names if not ignored_by_patterns(n, self.patterns)]
        return sorted(n for n in names
                      if not n.startswith(SKIPPED) and (self.root / n).is_file())


def read(path):
    return path.read_text(encoding="utf-8", errors="replace")


# ---------------------------------------------------------------- checks

class Checker:
    def __init__(self, root, use_git=None):
        self.repo = Repo(root, use_git)
        self.root = self.repo.root
        self.findings = []
        self.ids_cache = {}
        self.listings = {}
        bib = self.root / "references.bib"
        self.bib_keys = set(BIB_KEY.findall(read(bib))) if bib.is_file() else None

    def add(self, path, line, code, severity, message):
        self.findings.append(Finding(path, line, code, severity, message))

    def ids_of(self, path):
        if path not in self.ids_cache:
            self.ids_cache[path] = heading_ids(read(path))
        return self.ids_cache[path]

    def run(self):
        files = self.repo.markdown_files()
        hashes = {}
        claimed = {}
        for rel in files:
            text = read(self.root / rel)
            fenced, uncommented, masked = prepare(text)
            self.check_links(rel, masked, text)
            self.check_citations(rel, masked)
            self.check_bound_hashes(rel, fenced, uncommented)
            self.collect_hashes(rel, uncommented, fenced, hashes)
            if rel.startswith("sources/") and rel.count("/") == 1:
                self.check_source(rel, text, claimed)
        self.check_hash_typos(hashes)
        return sorted(self.findings, key=lambda f: (f.path, f.line, f.code, f.message))

    # links and anchors
    def check_links(self, rel, masked, text):
        here = (self.root / rel).parent
        targets = [(m.start(1), m.group(1)) for m in LINK.finditer(masked)]
        targets += [(m.start(1), m.group(1)) for m in REFDEF.finditer(masked)]
        for pos, dest in targets:
            dest = dest.strip()
            if dest.startswith("<") and dest.endswith(">"):
                dest = dest[1:-1].strip()
            if not dest or SCHEME.match(dest) and not DRIVE.match(dest):
                continue
            line = line_of(masked, pos)
            path_part, _, fragment = dest.partition("#")
            path_part = unquote(path_part.split("?", 1)[0])
            if path_part.startswith(("/", "\\")) or DRIVE.match(path_part):
                self.add(rel, line, "link-absolute", "error",
                         f"absolute path {dest!r} is not portable")
                continue
            if not path_part:
                target = self.root / rel
            else:
                target = here / path_part
                if not target.exists():
                    self.missing(rel, line, dest, target)
                    continue
                differs = self.wrong_case(target)
                if differs:
                    self.add(rel, line, "link-case", "error",
                             f"{dest!r} names {differs[0]!r} but the stored name is "
                             f"{differs[1]!r}; this resolves only where case is ignored")
                    continue
            fragment = unquote(fragment)
            if fragment and target.is_file() and target.suffix.lower() == ".md":
                ids = self.ids_of(target)
                if fragment not in ids and fragment.lower() not in ids:
                    self.add(rel, line, "anchor-missing", "error",
                             f"no heading matches #{fragment} in "
                             f"{path_part or 'this file'}")

    def wrong_case(self, target):
        """The first component of an existing target that is spelled in another case.

        Each component is looked up in a listing of its directory, which gives
        the names as they are stored. Returns (written, stored), or None when
        every component matches or the target lies outside the repository.
        """
        try:
            parts = Path(os.path.normpath(target)).relative_to(os.path.normpath(self.root)).parts
        except ValueError:
            return None
        directory = Path(os.path.normpath(self.root))
        for part in parts:
            if directory not in self.listings:
                try:
                    self.listings[directory] = set(os.listdir(directory))
                except OSError:
                    return None
            names = self.listings[directory]
            if part not in names:
                stored = next((n for n in names if n.lower() == part.lower()), None)
                return (part, stored) if stored else None
            directory = directory / part
        return None

    def missing(self, rel, line, dest, target):
        try:
            repo_rel = Path(target).resolve().relative_to(self.root.resolve()).as_posix()
        except ValueError:
            repo_rel = None
        if repo_rel and self.repo.is_ignored(repo_rel):
            self.add(rel, line, "link-ignored", "note",
                     f"link {dest!r} points at a git-ignored path")
        else:
            self.add(rel, line, "link-missing", "error", f"no such path: {dest!r}")

    # citations
    def check_citations(self, rel, masked):
        if self.bib_keys is None:
            return
        for group in CITE_GROUP.finditer(masked):
            for key in CITE_KEY.finditer(group.group(1)):
                if key.group(1) not in self.bib_keys:
                    pos = group.start(1) + key.start(1)
                    self.add(rel, line_of(masked, pos), "cite-unknown", "error",
                             f"citation key {key.group(1)!r} is not in references.bib")

    # sources
    def check_source(self, rel, text, claimed):
        if rel.endswith("README.md"):
            return
        normal = text.replace("\r\n", "\n")
        if not normal.startswith("---"):
            return
        end = normal.find("\n---", 3)
        try:
            front = yaml.load(normal[3:end if end > 0 else len(normal)], Loader=RecordLoader)
        except (yaml.YAMLError, RecordError):
            return
        if not isinstance(front, dict) or not isinstance(front.get("bib_key"), str):
            return
        key = front["bib_key"]
        match = re.search(r"^bib_key:", normal, re.M)
        line = line_of(normal, match.start()) if match else 1
        if self.bib_keys is not None and key not in self.bib_keys:
            self.add(rel, line, "bibkey-unknown", "error",
                     f"bib_key {key!r} is not in references.bib")
        if key in claimed:
            self.add(rel, line, "bibkey-duplicate", "error",
                     f"bib_key {key!r} is already claimed by {claimed[key]}")
        else:
            claimed[key] = rel

    # hashes
    def check_bound_hashes(self, rel, fenced, uncommented):
        spans = [m.span() for m in INLINE_CODE.finditer(fenced)]
        for match in BOUND.finditer(fenced):
            comment = fenced.index("<!--", match.end(1))
            # Skip a hash that sits inside a comment or a binding inside code.
            if uncommented[match.start(1)] == " " or any(a <= comment < b for a, b in spans):
                continue
            line = line_of(fenced, match.start())
            bound = match.group(2)
            target = next((c for c in (self.root / bound, (self.root / rel).parent / bound)
                           if c.is_file()), None)
            if target is None:
                self.add(rel, line, "hash-target-missing", "error",
                         f"hash is bound to {bound!r}, which does not exist")
                continue
            actual = hashlib.sha256(target.read_bytes()).hexdigest()
            if actual != match.group(1).lower():
                self.add(rel, line, "hash-mismatch", "error",
                         f"SHA-256 of {bound} is {actual}, not {match.group(1).lower()}")

    def collect_hashes(self, rel, uncommented, fenced, hashes):
        bound = {m.start(1) for m in BOUND.finditer(fenced)}
        for match in HEX64.finditer(uncommented):
            value = match.group(0).lower()
            line = line_of(uncommented, match.start())
            hashes.setdefault(value, []).append((rel, line))
            if match.start() not in bound:
                self.add(rel, line, "hash-unverified", "note",
                         f"SHA-256 {value[:12]}... is not bound to a file and is unverified")

    def check_hash_typos(self, hashes):
        values = sorted(hashes)
        for i, a in enumerate(values):
            for b in values[i + 1:]:
                if sum(x != y for x, y in zip(a, b)) <= HASH_TYPO_DISTANCE:
                    for mine, other in ((a, b), (b, a)):
                        path, line = hashes[mine][0]
                        self.add(path, line, "hash-inconsistent", "error",
                                 f"{mine[:12]}... differs from {other[:12]}... "
                                 f"(at {hashes[other][0][0]}:{hashes[other][0][1]}) "
                                 f"in at most {HASH_TYPO_DISTANCE} characters")


def check(root=ROOT, use_git=None):
    """Return every Finding for the Markdown under ``root``, sorted."""
    return Checker(root, use_git).run()


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    parser.add_argument("--root", type=Path, default=ROOT, help="repository root")
    parser.add_argument("--notes", action="store_true", help="also show notes")
    parser.add_argument("--json", action="store_true", help="print JSON")
    args = parser.parse_args(argv)
    if not args.root.is_dir():
        parser.error(f"{args.root}: not a directory")
    findings = check(args.root)
    errors = [f for f in findings if f.severity == "error"]
    shown = findings if args.notes else errors
    if args.json:
        print(json.dumps({
            "errors": len(errors), "notes": len(findings) - len(errors),
            "findings": [f._asdict() for f in shown]}, indent=2, sort_keys=True))
    else:
        for f in shown:
            print(f"{f.path}:{f.line}: {f.code}: {f.message}")
        print(f"{len(errors)} errors, {len(findings) - len(errors)} notes", file=sys.stderr)
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
