import contextlib
import hashlib
import io
import json
import tempfile
import unittest
from pathlib import Path

from tools import consistency

BIB = "@article{verdugo,\n  title = {x}\n}\n@book{other,\n  title = {y}\n}\n"
H1 = "a" * 64
H2 = "b" * 64


_TREES = []


def tearDownModule():
    for item in _TREES:
        item.dir.cleanup()


class Tree:
    """A temporary repository: files are written from a name-to-text mapping."""

    def __init__(self, files):
        self.dir = tempfile.TemporaryDirectory()
        _TREES.append(self)
        self.root = Path(self.dir.name)
        files = {"references.bib": BIB, **files}
        for name, text in files.items():
            path = self.root / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(text, encoding="utf-8")

    def findings(self, notes=False):
        found = consistency.check(self.root, use_git=False)
        return [f for f in found if notes or f.severity == "error"]

    def codes(self, **kw):
        return [f.code for f in self.findings(**kw)]


def tree(**files):
    return Tree({name.replace("__", "/").replace("_md", ".md").replace("_txt", ".txt"): text
                 for name, text in files.items()})


class FaultTests(unittest.TestCase):
    def test_missing_link_target(self):
        t = tree(a_md="line\n[x](nowhere.md)\n")
        found = t.findings()
        self.assertEqual([(f.path, f.line, f.code) for f in found],
                         [("a.md", 2, "link-missing")])

    def test_absolute_path(self):
        self.assertEqual(tree(a_md="[x](/etc/passwd)\n").codes(), ["link-absolute"])
        self.assertEqual(tree(a_md="[x](C:\\Users\\me\\f.md)\n").codes(), ["link-absolute"])

    def test_wrong_case_is_never_silent(self):
        """A link spelled in another case must fail on every file system.

        Where case is ignored the target resolves, and only link-case can catch
        it; where case matters the target is simply absent. Either way the link
        is an error, and it is the first of those that a Windows or macOS
        workstation would otherwise let through to a reader on GitHub.
        """
        t = tree(a_md="[x](Real.md) and [y](real.md)\n", Real_md="# Real\n")
        found = [f for f in t.findings() if f.severity == "error"]
        self.assertEqual(len(found), 1)
        self.assertIn(found[0].code, ("link-case", "link-missing"))
        self.assertIn("real.md", found[0].message)

    def test_wrong_case_in_a_directory_name(self):
        t = tree(a_md="[x](Sub/b.md)\n", sub__b_md="# B\n")
        found = [f for f in t.findings() if f.severity == "error"]
        self.assertEqual(len(found), 1)
        self.assertIn(found[0].code, ("link-case", "link-missing"))

    def test_missing_same_file_anchor(self):
        self.assertEqual(tree(a_md="# Real\n[x](#absent)\n").codes(), ["anchor-missing"])

    def test_missing_cross_file_anchor(self):
        t = tree(a_md="[x](b.md#absent)\n", b_md="# Real\n")
        self.assertEqual(t.codes(), ["anchor-missing"])

    def test_unknown_citation(self):
        t = tree(a_md="As shown [@verdugo; @ghost, fig. 2] and [-@other].\n")
        found = t.findings()
        self.assertEqual([f.code for f in found], ["cite-unknown"])
        self.assertIn("ghost", found[0].message)

    def test_unknown_bib_key(self):
        t = tree(sources__x_md="---\nbib_key: missing\n---\n")
        self.assertEqual(t.codes(), ["bibkey-unknown"])

    def test_duplicate_bib_key(self):
        t = tree(sources__a_md="---\nbib_key: verdugo\n---\n",
                 sources__b_md="---\nbib_key: verdugo\n---\n")
        found = t.findings()
        self.assertEqual([(f.path, f.code) for f in found], [("sources/b.md", "bibkey-duplicate")])

    def test_bound_hash_disagrees(self):
        t = tree(a_md=f"`{H1}` <!-- sha256:data.txt -->\n", data_txt="content")
        self.assertEqual(t.codes(), ["hash-mismatch"])

    def test_bound_hash_agrees(self):
        digest = hashlib.sha256(b"content").hexdigest()
        t = tree(a_md=f"{digest} <!-- sha256:data.txt -->\n", data_txt="content")
        self.assertEqual(t.findings(notes=True), [])

    def test_bound_hash_file_absent(self):
        t = tree(a_md=f"{H1} <!-- sha256:gone.bin -->\n")
        self.assertEqual(t.codes(), ["hash-target-missing"])

    def test_near_identical_hashes(self):
        typo = "a" * 63 + "c"
        t = tree(a_md=f"`{H1}`\n", b_md=f"`{typo}`\n")
        self.assertEqual(t.codes(), ["hash-inconsistent", "hash-inconsistent"])

    def test_different_hashes_are_only_notes(self):
        t = tree(a_md=f"`{H1}` and `{H2}`\n")
        self.assertEqual(t.codes(), [])
        self.assertEqual(t.codes(notes=True), ["hash-unverified"] * 2)


class NoFalseAlarmTests(unittest.TestCase):
    def test_hidden_regions_and_non_citations(self):
        bad = f"[x](nowhere.md) [@ghost] [y](#nope) {H1} <!-- sha256:gone -->"
        text = (f"```\n{bad}\n```\n~~~\n{bad}\n~~~\n"
                f"inline `{bad}` span\n<!-- {bad} -->\n"
                "multi <!--\n[x](nowhere.md)\n--> line\n"
                "Mail user@example.com or ask @handle about [https://example.org](https://example.org).\n"
                "[web](https://example.org/x.md#frag) [m](mailto:a@b.c)\n"
                "[built](build/life.html) [p](life.html)\n")
        t = tree(a_md=text, **{".gitignore": "/life.html\n/build/\n"})
        self.assertEqual(t.codes(), [])

    def test_links_to_ignored_paths_are_notes(self):
        t = tree(a_md="[p](life.html)\n", **{".gitignore": "/life.html\n"})
        self.assertEqual(t.codes(notes=True), ["link-ignored"])

    def test_skipped_directories(self):
        t = tree(templates__a_md="[x](nowhere.md) [@ghost]\n",
                 docs__migration__b_md="[x](nowhere.md)\n")
        self.assertEqual(t.codes(notes=True), [])

    def test_front_matter_is_not_text(self):
        t = tree(a_md="---\ntitle: [x](nowhere.md)\n---\nbody\n")
        self.assertEqual(t.codes(), [])


class AnchorTests(unittest.TestCase):
    def test_edge_cases_resolve(self):
        text = ("# Top\n\n## What is X?\n\n## Same\n\n## Same\n\n"
                "## The `code` and *emphasis* here\n\n## Caf\u00e9 au lait\n\n"
                "## Before \u2013 after\n\n## Release v0.6.10\n\n"
                "## [Linked](other.md) heading\n\n"
                '<a id="explicit"></a>\n\n## Pandoc style {#custom-id}\n\n')
        links = ["what-is-x", "same", "same-1", "the-code-and-emphasis-here",
                 "caf\u00e9-au-lait", "before--after", "before-after", "release-v0610",
                 "release-v0.6.10", "linked-heading", "explicit", "custom-id",
                 "caf%C3%A9-au-lait"]
        body = "".join(f"[l](#{a})\n" for a in links)
        t = tree(a_md=text + body, other_md="")
        self.assertEqual(t.codes(), [])

    def test_third_duplicate_and_wrong_suffix(self):
        t = tree(a_md="## Same\n## Same\n[ok](#same-1) [bad](#same-2)\n")
        self.assertEqual(t.codes(), ["anchor-missing"])

    def test_non_markdown_target_fragment_unchecked(self):
        t = tree(a_md="[x](data.txt#whatever)\n", data_txt="x")
        self.assertEqual(t.codes(), [])

    def test_slug_rules_differ(self):
        self.assertEqual(consistency.github_slug("v0.6.10 a"), "v0610-a")
        self.assertEqual(consistency.pandoc_slug("1. Intro v0.6"), "intro-v0.6")


class WholeToolTests(unittest.TestCase):
    def test_many_faults_all_reported(self):
        t = tree(a_md="[x](n1.md)\n[y](/abs)\n[z](#no)\n[@ghost]\n",
                 b_md="[w](n2.md)\n")
        self.assertEqual(
            [(f.path, f.line, f.code) for f in t.findings()],
            [("a.md", 1, "link-missing"), ("a.md", 2, "link-absolute"),
             ("a.md", 3, "anchor-missing"), ("a.md", 4, "cite-unknown"),
             ("b.md", 1, "link-missing")])

    def run_cli(self, *args):
        out, err = io.StringIO(), io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            try:
                code = consistency.main(list(args))
            except SystemExit as exc:
                code = exc.code
        return code, out.getvalue()

    def test_exit_codes_and_json(self):
        clean = tree(a_md="# A\n[x](#a)\n")
        self.assertEqual(self.run_cli("--root", str(clean.root))[0], 0)
        broken = tree(a_md="[x](none.md)\n", b_md=f"`{H1}`\n")
        code, out = self.run_cli("--root", str(broken.root))
        self.assertEqual(code, 1)
        self.assertIn("a.md:1: link-missing:", out)
        self.assertNotIn("hash-unverified", out)
        code, out = self.run_cli("--root", str(broken.root), "--notes")
        self.assertIn("hash-unverified", out)
        code, out = self.run_cli("--root", str(broken.root), "--json")
        data = json.loads(out)
        self.assertEqual((code, data["errors"], data["notes"]), (1, 1, 1))
        self.assertEqual(data["findings"][0]["code"], "link-missing")
        # Notes alone never fail the run.
        notes_only = tree(a_md=f"`{H1}`\n")
        self.assertEqual(self.run_cli("--root", str(notes_only.root))[0], 0)
        self.assertEqual(self.run_cli("--root", str(clean.root / "absent"))[0], 2)
        self.assertEqual(self.run_cli("--bogus")[0], 2)


class RepositoryIsConsistent(unittest.TestCase):
    """The checker is kept pointed at this checkout, not only at fixtures.

    It was added once the repository was clean. A broken relative link, a
    heading anchor that no longer exists, a citation key absent from
    references.bib, or a bound SHA-256 that stops matching its file will now
    fail the suite rather than wait for someone to notice by hand. Notes do
    not fail: an unbound hash names material that is deliberately absent.
    """

    def test_no_errors_in_this_checkout(self):
        findings = [f for f in consistency.check() if f.severity == "error"]
        self.assertEqual(findings, [], chr(10).join(
            f"{f.path}:{f.line}: {f.code}: {f.message}" for f in findings))


if __name__ == "__main__":
    unittest.main()
