import json
import tempfile
import unittest
from pathlib import Path

from jsonschema import Draft202012Validator
from tools.records import DIRECTORIES, ROOT, RecordError, read_record, validate, validate_checkout


class RecordContracts(unittest.TestCase):
    def example(self, kind):
        return read_record(ROOT / "templates" / f"{kind}.md")[0]

    def test_examples_and_existing_checkout(self):
        schema = json.loads((ROOT / "schemas/records.json").read_text())
        Draft202012Validator.check_schema(schema)
        for kind in DIRECTORIES:
            with self.subTest(kind=kind):
                self.assertEqual(self.example(kind)["kind"], kind)
        self.assertGreaterEqual(validate_checkout()["decision"], 1)
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp) / "templates"
            directory.mkdir()
            (directory / "source.md").write_text("deliberately invalid")
            self.assertFalse(any(validate_checkout(Path(tmp)).values()))

    def test_scoped_states(self):
        cases = [
            ("question", {"status": "answered"}, "answer_claim_ids"),
            ("question", {"status": "blocked"}, "blocker"),
            ("decision", {"date": "2026-02-31"}, "date"),
            ("claim", {"unknown": 2}, "unknown"),
            ("source", {"read_depth": "full_text"}, "reading_log"),
            ("source", {"linked_data": "DATA-001"}, "linked_data"),
            ("analysis", {"reproduction_status": "reproduced"}, "last_run"),
        ]
        for kind, update, field in cases:
            with self.subTest(kind=kind, field=field):
                value = self.example(kind)
                value.update(update)
                with self.assertRaisesRegex(RecordError, field):
                    validate(value, kind)
        value = self.example("case")
        value["assessment"]["heredity"]["state"] = "reported_support"
        with self.assertRaisesRegex(RecordError, "claim_ids"):
            validate(value, "case")

    def test_malformed_headers(self):
        for content, diagnostic in [
            ("no header", "front matter"),
            ("---\nkind: case\n", "front matter"),
            ("---\na: {x: 1, x: 2}\n---", "duplicate key"),
            ("---\ndate: 2026-12-01\n---", "quote ISO dates"),
            ("---\n!!python/object:builtins.object {}\n---", "constructor"),
        ]:
            with self.subTest(diagnostic=diagnostic), tempfile.TemporaryDirectory() as tmp:
                path = Path(tmp) / "sample.md"
                path.write_text(content, encoding="utf-8")
                with self.assertRaisesRegex(RecordError, diagnostic) as error:
                    read_record(path)
                self.assertIn(str(path), str(error.exception))

    def test_manifest_rules(self):
        unit = dict(id="U-0001", source_path="life.md", locator="Abstract",
                    content_sha256="0" * 64, unit_type="paragraph", destinations=[],
                    disposition="pending")
        value = dict(schema_version=1, baseline_commit="0" * 40, units=[unit])
        validate(value, "coverage")
        unit["disposition"] = "retained"
        with self.assertRaisesRegex(RecordError, "destinations"):
            validate(value, "coverage")
        manifest = dict(schema_version=1, metadata="meta.yaml", sections=["a.md"], generated_blocks=[])
        validate(manifest, "manuscript")
        manifest["sections"].append("a.md")
        with self.assertRaisesRegex(RecordError, "sections"):
            validate(manifest, "manuscript")
        file = dict(path="image", sha256=None, bytes=None, availability="not_retrieved")
        dataset = dict(id="DATA-001", title="Example", source_keys=[], accession=None,
                       url="https://example.com/image", version=None, retrieved_on=None,
                       files=[file], redistribution_status="external_only", notes="")
        value = dict(schema_version=1, datasets=[dataset])
        validate(value, "datasets")
        file["availability"] = "available_local"
        with self.assertRaises(RecordError):
            validate(value, "datasets")
