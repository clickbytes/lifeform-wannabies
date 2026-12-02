import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


CATALOG = Path(__file__).resolve().parents[1] / "simulations" / "catalog.py"


class SimulationCatalogTests(unittest.TestCase):
    def test_branch_variants_and_pinned_revisions_without_checkout(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)

            def git(*args):
                command = ["git", "-c", f"safe.directory={root.as_posix()}",
                           "-c", "user.name=Test Fixture", "-c", "user.email=test@example.invalid",
                           *args]
                return subprocess.check_output(command, cwd=root, text=True).strip()

            def snapshot(ref, *parent):
                git("add", ".")
                tree = git("write-tree")
                commit = git("commit-tree", tree, *parent, "-m", "Catalog test fixture")
                git("update-ref", ref, commit)
                return commit

            def catalog(*args):
                output = subprocess.check_output([sys.executable, str(CATALOG), "--json", *args],
                                                 cwd=root, text=True)
                return {row["ref"]: row for row in json.loads(output)}

            git("init", "--quiet", "-b", "main")
            directory = root / "simulations"
            directory.mkdir()
            (directory / "TEMPLATE.md").write_text("Template\n")
            empty = snapshot("refs/heads/main")
            git("tag", "initial", empty)
            model = directory / "arrival"
            model.mkdir()
            (model / "README.md").write_text("First version\n")
            main = snapshot("refs/heads/main", "-p", empty)
            (model / "README.md").write_text("Different parameters\n")
            extra = directory / "another-model"
            extra.mkdir()
            (extra / "README.md").write_text("Only on the research branch\n")
            variant = snapshot("refs/heads/research/variant", "-p", main)
            git("update-ref", "refs/remotes/origin/research/variant", variant)
            git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/research/variant")
            (model / "README.md").write_text("Uncommitted edits\n")
            before = git("status", "--porcelain")

            rows = catalog()
            self.assertEqual(set(rows), {"refs/heads/main", "refs/heads/research/variant",
                                         "refs/remotes/origin/research/variant"})
            main_models = rows["refs/heads/main"]["simulations"]
            self.assertEqual(main_models, [
                {"path": "simulations/arrival", "tree": git("rev-parse", main + ":simulations/arrival")}
            ])
            other = rows["refs/heads/research/variant"]
            self.assertEqual(other["commit"], variant)
            variant_models = other["simulations"]
            self.assertEqual([p["path"] for p in variant_models],
                             ["simulations/another-model", "simulations/arrival"])
            self.assertNotEqual(variant_models[1]["tree"], main_models[0]["tree"])
            self.assertEqual(variant_models, rows["refs/remotes/origin/research/variant"]["simulations"])
            self.assertEqual(catalog("--ref", variant)[variant]["simulations"], variant_models)
            self.assertEqual(catalog("--ref", "initial")["initial"]["simulations"], [])

            invalid = subprocess.run([sys.executable, str(CATALOG), "--ref", "missing-ref"],
                                     cwd=root, capture_output=True)
            self.assertNotEqual(invalid.returncode, 0)
            self.assertEqual(git("symbolic-ref", "HEAD"), "refs/heads/main")
            self.assertEqual(git("status", "--porcelain"), before)
