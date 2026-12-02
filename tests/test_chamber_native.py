import gzip
import hashlib
import json
import platform
import runpy
import shutil
import subprocess
import sys
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1] / "simulations/microgel-chamber"
TESTDATA = ROOT / "native/testdata"
REFERENCE = ("model.py", "observation.py", "chen-size.tsv", "accuracy.json")
REGENERATE = (
    "Regenerate with `python simulations/microgel-chamber/parity.py --write-golden` and rerun the Go tests."
)
GO = shutil.which("go")
NO_GO = "go is not on PATH, so the native command cannot be built"


def load_parity():
    """parity.py imports its neighbours by name. Lend it their folder, then take the names back."""
    before, bytecode = set(sys.modules), sys.dont_write_bytecode
    sys.path.insert(0, str(ROOT))
    sys.dont_write_bytecode = True
    try:
        return runpy.run_path(str(ROOT / "parity.py"))
    finally:
        sys.dont_write_bytecode = bytecode
        sys.path.remove(str(ROOT))
        for name in set(sys.modules) - before:
            if Path(getattr(sys.modules[name], "__file__", None) or "").parent == ROOT:
                del sys.modules[name]


PARITY = load_parity()


def manifest():
    return json.loads((TESTDATA / "manifest.json").read_text(encoding="utf-8"))


def command(*args, cwd=None):
    return subprocess.run(args, cwd=cwd, capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=900)


class NativeChamberTests(unittest.TestCase):
    def test_fixtures_come_from_the_current_reference_files(self):
        current = {name: hashlib.sha256((ROOT / name).read_bytes()).hexdigest() for name in REFERENCE}
        self.assertEqual(
            manifest()["reference_sha256"],
            current,
            "A reference file changed after the native fixtures were written. " + REGENERATE,
        )

    def test_regenerated_fixtures_equal_the_committed_ones(self):
        regenerated = PARITY["golden"]()
        committed = {p.relative_to(TESTDATA).as_posix() for p in TESTDATA.rglob("*") if p.is_file()}
        self.assertEqual(committed, set(regenerated), REGENERATE)
        # Another Python may compress differently and records its own version, so compare the content then.
        same_python = manifest()["python"] == platform.python_version()
        for name, content in regenerated.items():
            with self.subTest(fixture=name):
                if isinstance(content, str):
                    saved = (TESTDATA / name).read_text(encoding="utf-8")
                    if name == "manifest.json" and not same_python:
                        saved, content = ({**json.loads(text), "python": None} for text in (saved, content))
                    self.assertEqual(saved, content, REGENERATE)
                else:
                    saved = (TESTDATA / name).read_bytes()
                    if not same_python:
                        saved, content = gzip.decompress(saved), gzip.decompress(content)
                    self.assertTrue(saved == content, f"{name} differs from the regenerated archive. {REGENERATE}")

    def test_comparison_accepts_a_faithful_copy_and_reports_perturbed_ones(self):
        self.assertEqual(PARITY["self_test"](), [])

    @unittest.skipUnless(GO, NO_GO)
    def test_native_runs_agree_with_python_on_the_quick_matrix(self):
        result = command(sys.executable, "-B", str(ROOT / "parity.py"), "--quick", "--check")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)

    @unittest.skipUnless(GO, NO_GO)
    def test_native_sweep_equals_the_saved_table(self):
        result = command(GO, "run", "./native/cmd/chamber-run", "sweep", "--check", cwd=ROOT)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
