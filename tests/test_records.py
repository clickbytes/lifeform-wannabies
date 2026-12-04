import copy
import json
import shutil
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


class OverlookedCards(unittest.TestCase):
    def card(self):
        value = read_record(ROOT / "templates" / "overlooked.md")[0]
        value["id"] = "OC-0001"
        value["observation"]["source_id"] = "SRC-crustwet"
        return value

    def write(self, directory, value, name="OC-0001.md"):
        import yaml
        path = Path(directory) / name
        text = "---" + chr(10) + yaml.safe_dump(value, sort_keys=False) + "---" + chr(10) + "Body" + chr(10)
        path.write_text(text, encoding="utf-8")
        return path

    def test_valid_card_in_checkout(self):
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "cards").mkdir()
            (Path(tmp) / "sources").mkdir()
            shutil.copy(ROOT / "sources/crustwet.md", Path(tmp) / "sources")
            (Path(tmp) / "simulations/residual-core").mkdir(parents=True)
            (Path(tmp) / "simulations/onset-history").mkdir()
            self.write(Path(tmp) / "cards", self.card())
            counts = validate_checkout(Path(tmp))
            self.assertEqual((counts["overlooked"], counts["source"]), (1, 1))
            self.assertEqual(read_record(Path(tmp) / "cards" / "OC-0001.md", root=Path(tmp))[0]["stage"],
                             "formation")
        with tempfile.TemporaryDirectory() as tmp:
            self.assertEqual(validate_checkout(Path(tmp))["overlooked"], 0)

    def test_source_link(self):
        value = self.card()
        value["observation"]["source_id"] = "SRC-nothing"
        with self.assertRaisesRegex(
                RecordError, "observation.source_id: no source record sources/nothing.md"):
            validate(value, "overlooked")
        with tempfile.TemporaryDirectory() as tmp:
            (Path(tmp) / "cards").mkdir()
            (Path(tmp) / "simulations/residual-core").mkdir(parents=True)
            (Path(tmp) / "simulations/onset-history").mkdir()
            self.write(Path(tmp) / "cards", self.card())
            with self.assertRaisesRegex(RecordError, "source_id: no source record sources/crustwet.md"):
                validate_checkout(Path(tmp))
        for name in ("crustwet", "songbreakup"):
            with self.subTest(source=name):
                record = read_record(ROOT / "sources" / f"{name}.md")[0]
                self.assertEqual(record["id"], "SRC-" + name)
                self.assertNotEqual(record["read_depth"], "full_text")
        self.assertGreaterEqual(validate_checkout()["source"], 2)

    def test_available_and_complete_cards(self):
        value = self.card()
        value["deciding_record"] = {"state": "available", "reference": "simulations/README.md"}
        value["status"] = "complete"
        value["result"] = {"outcome": "distinguishes", "text": "Only one history fits."}
        validate(value, "overlooked")
        value["result"]["summary"] = "One history fits the specified comparison."
        validate(value, "overlooked")
        value["result"]["summary"] = "x" * 401
        with self.assertRaisesRegex(RecordError, "result.summary: .*too long"):
            validate(value, "overlooked")

    def test_rejections(self):
        def drop_prediction(v): del v["prediction"]
        def drop_date(v): del v["prediction"]["date"]
        def one_history(v): del v["histories"][1]
        def no_queries(v): del v["deciding_record"]["search_queries"]
        def empty_queries(v): v["deciding_record"]["search_queries"] = []
        def result_open(v): v["result"] = {"outcome": "no_record", "text": "Early."}
        def result_absent(v): v["status"] = "complete"
        def bad_stage(v): v["stage"] = "origin"
        def bad_model(v): v["histories"][0]["model"] = "no-such-model"
        def late_prediction(v): v["prediction"]["date"] = "2000-01-02"
        def same_name(v): v["histories"][1]["name"] = v["histories"][0]["name"]
        def bad_level(v): v["observation"]["reading_level"] = "skimmed"
        def no_rating(v): del v["rating"]
        def rating_out_of_range(v): v["rating"]["decidability"] = 4
        def rating_without_basis(v): del v["rating"]["basis"]
        cases = [
            (no_rating, "'rating' is a required property"),
            (rating_out_of_range, "rating.decidability: 4 is greater than the maximum of 3"),
            (rating_without_basis, "rating: 'basis' is a required property"),
            (drop_prediction, "'prediction' is a required property"),
            (drop_date, "prediction: 'date' is a required property"),
            (one_history, "histories: .* is too short"),
            (no_queries, "deciding_record: 'search_queries' is a required property"),
            (empty_queries, "deciding_record.search_queries: .* (non-empty|too short)"),
            (result_open, "result: not allowed unless status is complete"),
            (result_absent, "'result' is a required property"),
            (bad_stage, "stage: 'origin' is not one of"),
            (bad_model, "histories.0.model: no directory simulations/no-such-model"),
            (late_prediction, "prediction.date: later than the card date"),
            (same_name, "histories.1.name: duplicate history name"),
            (bad_level, "observation.reading_level: 'skimmed' is not one of"),
        ]
        for change, message in cases:
            with self.subTest(change=change.__name__):
                value = copy.deepcopy(self.card())
                change(value)
                with self.assertRaisesRegex(RecordError, message):
                    validate(value, "overlooked")
