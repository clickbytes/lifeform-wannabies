"""Compare the native Go chamber with the Python reference and write its test fixtures."""

import argparse
import gzip
import hashlib
import html
import json
import platform
import random
import re
import shutil
import subprocess
import sys
import tempfile
import threading
import time
from collections import Counter
from http.server import ThreadingHTTPServer
from itertools import product, zip_longest
from pathlib import Path
from typing import NamedTuple
from urllib.parse import urlencode
from urllib.error import HTTPError
from urllib.request import urlopen

import app
import sweep
from model import DEFAULTS, PROFILES, STEPS, TARGET, chamber
from observation import DEFAULTS as INSTRUMENT
from observation import observe

ROOT = Path(__file__).resolve().parent
TESTDATA = ROOT / "native" / "testdata"
REFERENCE = ("model.py", "observation.py", "chen-size.tsv", "accuracy.json")
# Full per-particle fixtures for the Go unit tests. Each pairs model inputs with instrument settings.
FULL_CASES = {
    "default-seed7": ({}, {}),
    "sampled-seed2": (dict(founders=1, seed=2), dict(ph=7.7)),
    "sampled-seed26-passive": (dict(founders=1, seed=26, feedback=0.0), {}),
    "ion-withdrawal-seed7": (dict(profile=1), {}),
    "reversed-patches-seed2": (dict(founders=1, seed=2, profile=4, cooperativity=2), dict(cadence=1, core_weight=10.0)),
}
RNG_SEEDS = (0, 1, 2, 7, 26, 1_000_000, 7 ^ 0x4D455348, 1_000_000 ^ 0x4D455348, 2**32 + 5, 2**40 + 3)

# A float agrees within this absolute difference, or this relative difference above a magnitude of 1.
TOLERANCE = 1e-9
PHYSICS = {**DEFAULTS, "cooperativity": 4}
FEEDBACKS = (0.0, 0.35, 0.65, 0.85)
# The temperature and pH pairs of camera_check in accuracy.py.
CAMERA = ((22.0, 8.0), (30.0, 7.7), (40.0, 7.3))
NATIVE_ONLY = ("implementation", "schedule")
PROVENANCE = ("model_sha256", "source_sha256")
FRAME_SCALARS = ("step", "free", "ions", "shear", "contrast", "passive", "excess", "eligible_a", "eligible_b")
OBSERVATION_SCALARS = ("reference_um", "possible", "resolved", "exposures", "splits", "bracketed")
LISTED = 20
LISTED_PER_RUN = 3


def reference_hashes():
    return {name: hashlib.sha256((ROOT / name).read_bytes()).hexdigest() for name in REFERENCE}


def reference_run(changes, optics):
    """One recorded Python run with its observation, in the layout the Go tests read."""
    inputs = {**DEFAULTS, "cooperativity": 4, **changes}
    instrument = {**INSTRUMENT, **optics}
    run = chamber(**inputs, record=True)
    return dict(inputs=inputs, instrument=instrument, run=run, observation=observe(run, **instrument))


def rng_vectors():
    rows = []
    for seed in RNG_SEEDS:
        rng = random.Random(seed)
        rows.append(
            dict(
                seed=seed,
                random=[rng.random() for _ in range(8)],
                uniform_040_060=[rng.uniform(0.40, 0.60) for _ in range(4)],
                uniform_m0006_0006=[rng.uniform(-0.006, 0.006) for _ in range(4)],
            )
        )
    return rows


def dump(data):
    return json.dumps(data, allow_nan=False, separators=(",", ":"))


def golden():
    """Every fixture by its path below native/testdata. Archives are bytes and the two JSON files are text."""
    files = {}
    for name, (changes, optics) in FULL_CASES.items():
        body = dump(reference_run(changes, optics)).encode("utf-8")
        # A zero mtime keeps the archive bytes stable between regenerations.
        files[f"full/{name}.json.gz"] = gzip.compress(body, compresslevel=9, mtime=0)
    files["pyrand.json"] = dump(rng_vectors()) + "\n"
    manifest = dict(reference_sha256=reference_hashes(), python=platform.python_version(), full_cases=sorted(FULL_CASES))
    files["manifest.json"] = json.dumps(manifest, indent=2) + "\n"
    return files


def write_golden():
    (TESTDATA / "full").mkdir(parents=True, exist_ok=True)
    for name, content in golden().items():
        if isinstance(content, bytes):
            (TESTDATA / name).write_bytes(content)
        else:
            (TESTDATA / name).write_text(content, encoding="utf-8")


class Case(NamedTuple):
    """One request: the inputs and instrument settings that differ from the defaults."""

    changes: dict
    optics: dict = {}
    full: bool = False  # compare every particle of every frame
    invalid: bool = False  # both implementations must reject it
    # A batch line sent as written, and the query that app.py gets for the same request, for requests
    # that the changes and optics dicts cannot say: a wrong key spelling or a repeated key.
    raw: str | None = None
    query: tuple = ()


def label(case):
    if case.raw is not None:
        return case.raw
    return " ".join(f"{k}={v}" for k, v in {**case.changes, **case.optics}.items()) or "defaults"


def edge_cases():
    """The limits of each input and the instrument settings used in accuracy.py, all in full detail."""
    sampled = dict(founders=1, seed=2)
    cases = [Case({}, {}, True), Case(dict(PHYSICS), dict(INSTRUMENT), True)]
    cases += [Case({name: value}, {}, True) for name in ("ions", "shear", "exchange") for value in (0.0, 1.0)]
    cases += [Case(dict(seed=seed), {}, True) for seed in (0, 1_000_000)]
    cases += [
        Case(sampled, dict(temperature=temperature, ph=ph, cadence=cadence), True)
        for (temperature, ph), cadence in product(CAMERA, (1, 4, 10))
    ]
    cases += [Case(sampled, dict(core_weight=weight), True) for weight in (1.0, 10.0, 100.0)]
    cases += [Case(sampled, dict(diameter_floor=floor), True) for floor in (0.1, 10.0)]
    return cases


def invalid_cases(quick=False):
    """Out-of-range requests. JSON cannot express NaN, so each uses a finite value."""
    named = [
        (dict(ions=1.5), {}),
        (dict(profile=5), {}),
        (dict(cooperativity=3), {}),
        ({}, dict(cadence=0)),
        ({}, dict(temperature=41.0)),
    ]
    others = [
        (dict(shear=-0.1), {}),
        (dict(exchange=2.0), {}),
        (dict(feedback=1.01), {}),
        (dict(founders=2), {}),
        (dict(profile=-1), {}),
        (dict(seed=-1), {}),
        (dict(seed=1_000_001), {}),
        ({}, dict(cadence=41)),
        ({}, dict(temperature=21.0)),
        ({}, dict(ph=7.2)),
        ({}, dict(ph=8.1)),
        ({}, dict(diameter_floor=0.05)),
        ({}, dict(core_weight=101.0)),
        # The model inputs are checked before the instrument settings.
        (dict(ions=1.5), dict(cadence=0)),
        # A value of the wrong JSON type. Python names the field, and checks the model inputs first.
        (dict(ions=1.5), dict(cadence=4.0)),
    ]
    # Wrong types of values that Python checks. It does not check the four float settings of the
    # instrument: a string there ends in a TypeError that app.py does not turn into a message.
    # Deliberate difference: Python counts True as 1 for diameter_floor and core_weight, and the
    # native command rejects it, so those two are not listed.
    typed = [
        (dict(seed=7.0), {}), (dict(seed="7"), {}), (dict(seed=True), {}), (dict(seed=None), {}), (dict(seed=[1]), {}),
        (dict(ions="0.5"), {}), (dict(ions=True), {}), (dict(ions=None), {}),
        (dict(shear="x"), {}), (dict(exchange=[0.5]), {}), (dict(feedback=None), {}),
        (dict(founders=1.0), {}), (dict(founders="1"), {}),
        (dict(profile=1.0), {}), (dict(profile="1"), {}),
        (dict(cooperativity=2.0), {}), (dict(cooperativity="2"), {}), (dict(cooperativity=True), {}),
        ({}, dict(cadence=4.0)), ({}, dict(cadence="4")), ({}, dict(cadence=True)), ({}, dict(cadence=None)),
    ]
    spelled = [
        ('{"inputs":{"SEED":5}}', (("SEED", 5),)),
        ('{"inputs":{"Seed":5}}', (("Seed", 5),)),
        ('{"inputs":{"seed":3,"Seed":9}}', (("seed", 3), ("Seed", 9))),
        ('{"inputs":{"seed":3,"seed":9}}', (("seed", 3), ("seed", 9))),
        ('{"instrument":{"CADENCE":4}}', (("CADENCE", 4),)),
        ('{"instrument":{"Core_Weight":3.0}}', (("Core_Weight", 3.0),)),
        ('{"inputs":{"lens":1}}', (("lens", 1),)),
    ]
    cases = [Case(changes, optics, invalid=True) for changes, optics in (named if quick else named + others)]
    cases += [Case({}, {}, invalid=True, raw=raw, query=query) for raw, query in spelled[: 3 if quick else None]]
    cases += [Case(changes, optics, invalid=True) for changes, optics in (typed[:3] + typed[-4:-3] if quick else typed)]
    return cases


def full_matrix():
    cases = []
    grid = product(range(len(PROFILES)), (0, 1), FEEDBACKS)
    for i, (profile, founders, feedback) in enumerate(grid):
        detailed = 1 + 7 * i % 32  # one seed of each combination is compared particle by particle
        cases += [
            Case(dict(profile=profile, founders=founders, feedback=feedback, seed=seed), {}, seed == detailed)
            for seed in range(1, 33)
        ]
    for i, (cooperativity, feedback) in enumerate(product((1, 2, 8), FEEDBACKS[1:])):
        detailed = 1 + (7 * i + 3) % 32
        cases += [
            Case(dict(founders=1, cooperativity=cooperativity, feedback=feedback, seed=seed), {}, seed == detailed)
            for seed in range(1, 33)
        ]
    return cases + edge_cases() + invalid_cases()


def quick_matrix():
    sampled = dict(founders=1, seed=2)
    detailed = [
        Case({}, {}),
        Case(sampled, dict(ph=7.7, cadence=1)),
        Case(dict(profile=1)),
        Case(dict(profile=2, founders=1, seed=5, feedback=0.35)),
        Case(dict(profile=4, founders=1, seed=2, cooperativity=2), dict(core_weight=10.0)),
        Case(dict(ions=0.0)),
        Case(dict(shear=1.0)),
        Case(dict(seed=1_000_000)),
    ]
    reduced = [
        Case(dict(profile=3, founders=1, seed=9, feedback=0.65)),
        Case(dict(founders=1, seed=26, feedback=0.0)),
        Case(dict(founders=1, seed=4, cooperativity=1)),
        Case(dict(founders=1, seed=11, cooperativity=8, feedback=0.65)),
        Case(dict(ions=1.0)),
        Case(dict(shear=0.0)),
        Case(dict(exchange=0.0)),
        Case(dict(exchange=1.0)),
        Case(dict(seed=0)),
        Case(sampled, dict(temperature=40.0, ph=7.3, cadence=10)),
        Case(sampled, dict(temperature=22.0, diameter_floor=0.1)),
        Case(sampled, dict(diameter_floor=10.0, core_weight=1.0)),
    ]
    return [case._replace(full=True) for case in detailed] + reduced + invalid_cases(quick=True)


def document(changes, optics):
    """The /run response of app.py for these settings. Raises ValueError where app.py answers 400."""
    inputs = {**PHYSICS, **changes}
    instrument = {**INSTRUMENT, **optics}
    result = chamber(**inputs, record=True)
    result["observation"] = observe(result, **instrument)
    result["observation"]["size_check"] = dict(mae_um=app.SIZE_CHECK["mae_um"], worst=app.SIZE_CHECK["worst"])
    result.update(inputs=inputs, profiles=PROFILES, steps=STEPS, target=TARGET,
                  model_sha256=app.HASHES["model.py"], source_sha256=app.HASHES)
    return result


def compact(doc):
    """The reduced record of `chamber-run batch --detail compact`, taken from a full document."""
    obs = doc["observation"]
    return dict(
        summary=doc["summary"],
        founder_packing=doc["founder_packing"],
        events=doc["events"],
        frames=[
            {**{k: f[k] for k in FRAME_SCALARS}, "count": len(f["particles"]), "ids": [p["id"] for p in f["particles"]]}
            for f in doc["frames"]
        ],
        observation={
            **{k: obs[k] for k in OBSERVATION_SCALARS},
            "spot_counts": [len(f["spots"]) for f in obs["frames"] if f["spots"] is not None],
            "readout": obs["frames"][-1]["readout"],
            "conditions": obs["conditions"],
        },
        inputs=doc["inputs"],
    )


def render(path):
    text = "".join(f"[{part}]" if isinstance(part, int) else f".{part}" for part in path)
    return text.lstrip(".") or "whole answer"


class Report:
    """What differed between the Python reference and the answers of the other side."""

    def __init__(self):
        self.mismatches = []
        self.total = 0
        self.per_run = Counter()
        self.largest = (0.0, None, None)
        self.floats = 0
        self.full = self.compact = self.rejected = 0
        self.stale = Counter()

    def note(self, where, path, message):
        self.total += 1
        self.per_run[where] += 1
        if self.per_run[where] <= LISTED_PER_RUN:
            self.mismatches.append(f"[{where}] {render(path)}: {message}")

    def compare(self, where, want, got, path=()):
        """Ints, bools, strings, null, lengths and key sets must be equal. Floats may differ by TOLERANCE."""
        if isinstance(want, float):
            # Go writes a whole float without a fraction, so an integer may stand for a float but not the reverse.
            if type(got) not in (int, float):
                return self.note(where, path, f"python {want!r}, native {got!r}")
            self.floats += 1
            difference = abs(got - want)
            if difference > self.largest[0]:
                self.largest = (difference, where, path)
            if not difference <= TOLERANCE * max(1.0, abs(want)):
                self.note(where, path, f"python {want!r}, native {got!r}, difference {difference:.3g}")
        elif isinstance(want, dict):
            if not isinstance(got, dict):
                return self.note(where, path, f"python has an object, native {got!r}")
            for key in got.keys() - want.keys():
                self.note(where, path + (key,), "only in the native answer")
            for key, value in want.items():
                if key in got:
                    self.compare(where, value, got[key], path + (key,))
                else:
                    self.note(where, path + (key,), "missing from the native answer")
        elif isinstance(want, (list, tuple)):
            if not isinstance(got, list):
                return self.note(where, path, f"python has a list, native {got!r}")
            if len(want) != len(got):
                return self.note(where, path, f"python has {len(want)} items, native {len(got)}")
            for i, (a, b) in enumerate(zip(want, got)):
                self.compare(where, a, b, path + (i,))
        elif type(got) is not type(want) or got != want:
            self.note(where, path, f"python {want!r}, native {got!r}")

    def compare_document(self, where, doc, answer):
        """A full document. The reference hashes are a separate check and native-only keys are left out."""
        if not isinstance(answer, dict):
            return self.note(where, (), f"python has a document, native {answer!r}")
        self.compare(
            where,
            {k: v for k, v in doc.items() if k not in PROVENANCE},
            {k: v for k, v in answer.items() if k not in PROVENANCE + NATIVE_ONLY},
        )
        if answer.get("model_sha256") != doc["model_sha256"]:
            self.stale["model_sha256"] += 1
        embedded = answer.get("source_sha256")
        for name, digest in doc["source_sha256"].items():
            if not isinstance(embedded, dict) or embedded.get(name) != digest:
                self.stale[name] += 1
        if isinstance(embedded, dict):
            for name in embedded.keys() - doc["source_sha256"].keys():
                self.stale[name] += 1

    def lines(self):
        yield f"floats compared: {self.floats}"
        difference, where, path = self.largest
        if where is None:
            yield "largest absolute float difference: 0"
        else:
            yield f"largest absolute float difference: {difference:.3g} at [{where}] {render(path)}"
        if self.stale:
            names = ", ".join(sorted(self.stale))
            yield f"reference hashes: DIFFERENT for {names}. The native command embeds other files than those on disk."
        else:
            yield f"reference hashes: equal in {self.full} documents"
        yield f"mismatches: {self.total}"
        for text in self.mismatches[:LISTED]:
            yield "  " + text
        if self.total > min(len(self.mismatches), LISTED):
            yield f"  ... and {self.total - min(len(self.mismatches), LISTED)} more"

    @property
    def passed(self):
        return not self.total and not self.stale


def web_error(query):
    """What app.py answers to a /run query that it refuses."""
    for response in served([query]):
        return response
    raise AssertionError("no response")


def python_document(case):
    """The reference document. Raises ValueError with the message of the Python reference."""
    if case.raw is not None:
        # Keys the reference does not know are refused by app.py before any value is read, so the
        # query goes through the server itself.
        response = web_error(case.query)
        raise ValueError(response["error"])
    return document(case.changes, case.optics)


def reference(case):
    """The Python reference for one case, in a form that can cross a process boundary.

    Returns ("doc", document) or ("error", message). A case that carries a raw query goes through
    app.py's own server and is left to the calling process, so this returns None for it.
    """
    if case.raw is not None:
        return None
    try:
        return "doc", document(case.changes, case.optics)
    except ValueError as error:
        return "error", str(error)


def references(cases):
    """reference(case) for every case, computed side by side.

    The reference runs are independent: each call of the chamber builds its own generator from the
    seed in its inputs and reads nothing another run wrote. They used to be computed one after
    another in this process and took 53 of the 57 seconds of a full check, against 3 seconds for
    all the native runs. Three quarters of the logical processors are used, for the reason given
    in the README section on how much of the machine an ensemble takes. The answers are the same
    documents, and the native command they are compared with is the independent witness of that.
    """
    import os
    from concurrent.futures import ProcessPoolExecutor

    workers = max(1, (os.cpu_count() or 1) * 3 // 4)
    with ProcessPoolExecutor(max_workers=workers) as pool:
        return list(pool.map(reference, cases, chunksize=8))


def judge(report, case, answer, known=None):
    """Compare one native answer with the Python reference for the same request.

    known is the outcome of reference(case) when it was computed beforehand; without it the
    reference is computed here.
    """
    where = label(case)
    refused = isinstance(answer, dict) and answer.keys() == {"error"}
    try:
        if known is None:
            doc = python_document(case)
        elif known[0] == "error":
            raise ValueError(known[1])
        else:
            doc = known[1]
    except ValueError as error:
        if not case.invalid:
            raise
        if not refused:
            report.note(where, (), f"python rejects with {str(error)!r}, native accepts")
        elif str(error) not in answer["error"]:
            report.note(where, ("error",), f"python {str(error)!r}, native {answer['error']!r}")
        else:
            report.rejected += 1
        return
    if case.invalid:
        report.note(where, (), "python accepts a request listed as invalid")
    elif refused:
        report.note(where, (), f"native rejects with {answer['error']!r}")
    elif case.full:
        report.compare_document(where, doc, answer)
        report.full += 1
    else:
        report.compare(where, compact(doc), answer)
        report.compact += 1


def request(case):
    """A batch line. An empty group is left out, so the command must supply every default."""
    return {key: value for key, value in (("inputs", case.changes), ("instrument", case.optics)) if value}


def build(folder):
    go = shutil.which("go")
    if go is None:
        sys.exit("parity.py: go is not on PATH, so the native command cannot be built")
    exe = folder / "chamber-run.exe"
    command = [go, "build", "-o", str(exe), "./native/cmd/chamber-run"]
    proc = subprocess.run(command, cwd=ROOT, capture_output=True, text=True, encoding="utf-8", errors="replace")
    if proc.returncode and "-buildvcs=false" in proc.stderr:
        # go could not read the repository status. The revision stamp is not compared, so build without it.
        print("note: go could not read the repository status, so the command is built with -buildvcs=false")
        command.insert(2, "-buildvcs=false")
        proc = subprocess.run(command, cwd=ROOT, capture_output=True, text=True, encoding="utf-8", errors="replace")
    if proc.returncode:
        sys.exit(f"parity.py: go build failed\n{proc.stderr}")
    return exe


def start_batch(exe, folder, detail, cases):
    """Start one batch process. Files stand in for pipes, so large answers cannot stall it."""
    lines = "".join((case.raw if case.raw is not None else dump(request(case))) + "\n" for case in cases)
    (folder / f"{detail}.requests.jsonl").write_text(lines, encoding="utf-8", newline="\n")
    with (
        (folder / f"{detail}.requests.jsonl").open("rb") as src,
        (folder / f"{detail}.answers.jsonl").open("wb") as dst,
        (folder / f"{detail}.stderr.txt").open("wb") as err,
    ):
        return subprocess.Popen([str(exe), "batch", "--detail", detail], stdin=src, stdout=dst, stderr=err)


def run_command(exe, *args):
    proc = subprocess.run([str(exe), *args], capture_output=True)
    return proc.returncode, proc.stdout.decode("utf-8"), proc.stderr.decode("utf-8", errors="replace").strip()


def check_command_line(report, exe, folder):
    """The run mode: its flags, the summary, a replayed schedule and a rejected input."""
    changes, optics = dict(founders=1, seed=2), dict(ph=7.7, cadence=1)
    flags = ["--founders", "1", "--seed", "2", "--ph", "7.7", "--cadence", "1"]
    doc = document(changes, optics)
    # Restating the starting conditions at step 40 must leave a replayed run identical to the reference.
    entries = [dict(step=40, **{k: PHYSICS[k] for k in ("ions", "shear", "exchange", "feedback")})]
    (folder / "schedule.json").write_text(dump(entries), encoding="utf-8")
    replayed = ["--schedule", str(folder / "schedule.json")]
    for extra, want in (([], doc), (["--summary"], doc["summary"]), (replayed, doc)):
        where = " ".join(["run", *flags, *extra[:1]])
        code, out, err = run_command(exe, "run", *flags, *extra)
        if code:
            report.note(where, (), f"exit code {code}: {err}")
            continue
        answer = json.loads(out)
        if want is doc:
            report.compare_document(where, doc, answer)
            if extra and answer.get("schedule") != entries:
                report.note(where, ("schedule",), f"sent {entries!r}, exported {answer.get('schedule')!r}")
        else:
            report.compare(where, want, answer)
    try:
        chamber(**{**PHYSICS, "ions": 1.5})
    except ValueError as error:
        code, out, err = run_command(exe, "run", "--ions", "1.5")
        if not code or out or str(error) not in err:
            report.note("run --ions 1.5", (), f"exit code {code}, stdout {out[:40]!r}, stderr {err!r}")


def check_sweep(report, exe):
    """The native table against sweep.py's, then the command's own check of the saved table."""
    code, out, err = run_command(exe, "sweep")
    if code:
        report.note("sweep", (), f"exit code {code}: {err}")
    elif out != sweep.table():
        report.note("sweep", (), "the native table differs from table() in sweep.py")
    code, out, err = run_command(exe, "sweep", "--check", "--file", str(ROOT / "sweep.tsv"))
    if code:
        report.note("sweep --check", (), f"exit code {code}: {err}")


def check(quick):
    cases = quick_matrix() if quick else full_matrix()
    groups = {"full": [c for c in cases if c.full], "compact": [c for c in cases if not c.full]}
    report = Report()
    clock = [time.perf_counter()]
    with tempfile.TemporaryDirectory(prefix="chamber-parity-") as tmp:
        folder = Path(tmp)
        exe = build(folder)
        clock.append(time.perf_counter())
        batches = {detail: start_batch(exe, folder, detail, group) for detail, group in groups.items()}
        for detail, batch in batches.items():
            if batch.wait():
                stderr = (folder / f"{detail}.stderr.txt").read_text(encoding="utf-8", errors="replace")
                sys.exit(f"parity.py: chamber-run batch --detail {detail} exited with {batch.returncode}\n{stderr}")
        clock.append(time.perf_counter())
        # The quick matrix is about twenty runs, fewer than it costs to start the worker processes.
        known = {detail: [None] * len(group) if quick else references(group) for detail, group in groups.items()}
        for detail, group in groups.items():
            with (folder / f"{detail}.answers.jsonl").open(encoding="utf-8") as answers:
                for index, (case, line) in enumerate(zip_longest(group, answers)):
                    if case is None:
                        report.note(f"{detail} batch", (), "more answers than requests")
                        break
                    if line is None:
                        report.note(label(case), (), "no answer")
                        continue
                    judge(report, case, json.loads(line), known[detail][index])
        check_command_line(report, exe, folder)
        check_sweep(report, exe)
        clock.append(time.perf_counter())
    invalid = sum(c.invalid for c in cases)
    print(f"{'quick' if quick else 'full'} matrix: {len(cases) - invalid} runs and {invalid} invalid requests")
    print(f"compared: {report.full} in full detail, {report.compact} compact, {report.rejected} rejected by both")
    for line in report.lines():
        print(line)
    build_s, native_s, python_s = (b - a for a, b in zip(clock, clock[1:]))
    print(f"time: build {build_s:.1f} s, native batches {native_s:.1f} s, python and comparison {python_s:.1f} s")
    print("PASS" if report.passed else "FAIL")
    return report.passed


def golike(value):
    """A JSON round trip that also writes whole floats without a fraction, as Go's encoder does."""
    def walk(v):
        if isinstance(v, float) and v.is_integer():
            return int(v)
        if isinstance(v, list):
            return [walk(item) for item in v]
        if isinstance(v, dict):
            return {key: walk(item) for key, item in v.items()}
        return v

    return walk(json.loads(dump(value)))


def stand_in(case):
    """What a faithful native command would answer, computed by the Python reference."""
    try:
        doc = python_document(case)
    except ValueError as error:
        return dict(error=str(error))
    return golike({**doc, "implementation": dict(language="go")} if case.full else compact(doc))


def served(queries):
    """The /run responses of app.py itself, from a server on a local port."""
    class Quiet(app.Handler):
        def log_message(self, *args):
            pass

    with ThreadingHTTPServer(("127.0.0.1", 0), Quiet) as server:
        # serve_forever looks for a shutdown request once per poll interval, and shutdown()
        # waits for it to look. At the default half second, the self-test's 35 servers spent
        # 18 of its 22 seconds waiting to be allowed to stop. The interval changes when the
        # loop notices the request and nothing about what the server answers.
        thread = threading.Thread(target=server.serve_forever, kwargs=dict(poll_interval=0.01), daemon=True)
        thread.start()
        try:
            for query in queries:
                try:
                    with urlopen(f"http://127.0.0.1:{server.server_port}/run?{urlencode(query)}", timeout=30) as response:
                        yield json.loads(response.read())
                except HTTPError as refusal:
                    # send_error puts the message in an HTML page.
                    with refusal:
                        page = refusal.read().decode("utf-8")
                    yield dict(error=html.unescape(re.search(r"explanation: 400 - (.*)\.</p>", page, re.S).group(1)))
        finally:
            server.shutdown()
            thread.join()


def perturbations():
    """Single changes to a faithful answer, by detail. The comparison must report each of them."""
    def last(answer):
        return answer["frames"][-1]

    def particle(answer):
        return last(answer)["particles"][0]

    full = {
        "a particle coordinate moved by 1e-6": lambda a: particle(a).update(x=particle(a)["x"] + 1e-6),
        "the free pool moved by 1e-6": lambda a: last(a).update(free=last(a)["free"] + 1e-6),
        "a count changed by one": lambda a: a["summary"].update(splits=a["summary"]["splits"] + 1),
        "a particle id changed": lambda a: particle(a).update(id=particle(a)["id"] + 1),
        "an integer written as a float": lambda a: last(a).update(step=last(a)["step"] + 0.0),
        "a boolean in place of a count": lambda a: a["summary"].update(eligible=True),
        "null replaced by zero": lambda a: a["frames"][0].update(contrast=0.0),
        "a contrast replaced by null": lambda a: last(a).update(contrast=None),
        "an exposure replaced by null": lambda a: a["observation"]["frames"][0].update(spots=None),
        "a particle dropped": lambda a: last(a)["particles"].pop(),
        "an event dropped": lambda a: a["events"].pop(),
        "a key dropped": lambda a: particle(a).pop("fresh_mass"),
        "a key added": lambda a: a["summary"].update(extra=1),
        "an event kind changed": lambda a: a["events"][0].update(kind="split"),
        "an answer that is an error": lambda a: (a.clear(), a.update(error="chamber: not implemented")),
    }
    reduced = {
        "the free pool moved by 1e-6": full["the free pool moved by 1e-6"],
        "a particle id dropped": lambda a: last(a)["ids"].pop(),
        "a particle id changed": lambda a: last(a)["ids"].append(last(a)["ids"].pop() + 1),
        "a spot count changed": lambda a: a["observation"]["spot_counts"].append(a["observation"]["spot_counts"].pop() + 1),
        "a readout count changed": lambda a: a["observation"]["readout"]["counts"].reverse(),
        "a key dropped": lambda a: a["observation"].pop("bracketed"),
    }
    return full, reduced


def self_test():
    """Exercise the comparison with Python on both sides. Returns the problems found."""
    problems = []
    cases = quick_matrix()
    faithful = Report()
    for case in cases:
        judge(faithful, case, stand_in(case))
    counts = (faithful.full, faithful.compact, faithful.rejected)
    expected = (sum(c.full for c in cases), sum(not c.full and not c.invalid for c in cases), sum(c.invalid for c in cases))
    if not faithful.passed or faithful.largest[0] or counts != expected or not faithful.floats:
        problems.append(f"a faithful copy was not accepted: {counts} of {expected}, {list(faithful.lines())}")

    # A sampled run with descendants in both families, so every perturbed value exists.
    detailed = Case(dict(founders=1, seed=2), {}, full=True)
    reduced = detailed._replace(full=False)
    if stand_in(detailed)["frames"][-1]["contrast"] is None or stand_in(detailed)["frames"][0]["contrast"] is not None:
        problems.append("the perturbed run lost its comparison, so the perturbations need another run")
        return problems
    for case, changes in zip((detailed, reduced), perturbations()):
        for name, change in changes.items():
            answer, report = stand_in(case), Report()
            change(answer)
            judge(report, case, answer)
            if report.passed:
                problems.append(f"not detected in {'full' if case.full else 'compact'} detail: {name}")

    # Differences inside the tolerance pass and are still reported as the largest difference.
    answer, report = stand_in(detailed), Report()
    answer["frames"][-1]["particles"][0]["x"] += 1e-12
    answer["frames"][-1]["free"] *= 1 + 5e-10
    judge(report, detailed, answer)
    if not report.passed or not 0 < report.largest[0] < 1e-7 or report.largest[2] != ("frames", STEPS, "free"):
        problems.append(f"tolerated differences were handled wrongly: {list(report.lines())}")

    answer, report = stand_in(detailed), Report()
    answer["source_sha256"]["model.py"] = answer["model_sha256"] = "0" * 64
    judge(report, detailed, answer)
    if report.total or set(report.stale) != {"model.py", "model_sha256"} or report.passed:
        problems.append(f"changed reference hashes were handled wrongly: {list(report.lines())}")

    for case in invalid_cases():
        message = stand_in(case).get("error")
        if message is None:
            problems.append(f"python accepts the invalid request {label(case)}")
            continue
        outcomes = []
        for answer in (dict(error="chamber-run: " + message), dict(error="another message"), stand_in(Case({}))):
            report = Report()
            judge(report, case, answer)
            outcomes.append(report.passed)
        if outcomes != [True, False, False]:
            problems.append(f"rejection of {label(case)} was judged {outcomes}")

    # The reference document built here must be the response app.py serves.
    queries = ({}, dict(founders=1, seed=2, ph=7.7, cadence=1), dict(profile=4, cooperativity=2, core_weight=10.0))
    for query, response in zip(queries, served(queries)):
        changes = {k: v for k, v in query.items() if k in PHYSICS}
        optics = {k: v for k, v in query.items() if k in INSTRUMENT}
        if json.loads(dump(document(changes, optics))) != response:
            problems.append(f"document() differs from the /run response of app.py for {query}")
    return problems


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write-golden", action="store_true", help="regenerate native/testdata from the Python reference")
    parser.add_argument("--check", action="store_true", help="build the native command and compare it with the Python reference")
    parser.add_argument("--quick", action="store_true", help="with --check, compare about 20 runs instead of the full matrix")
    parser.add_argument("--self-test", action="store_true", help="test the comparison itself with Python on both sides")
    args = parser.parse_args()
    if not (args.write_golden or args.check or args.self_test):
        parser.error("choose --write-golden, --check or --self-test")
    if args.quick and not args.check:
        parser.error("--quick goes with --check")
    # Validation messages contain characters that a legacy console code page cannot print.
    sys.stdout.reconfigure(errors="backslashreplace")
    if args.write_golden:
        write_golden()
    passed = True
    if args.self_test:
        found = self_test()
        print("\n".join(found) if found else "self-test: the comparison accepts a faithful copy and reports every perturbed one")
        passed = not found
    if args.check:
        passed = check(args.quick) and passed
    sys.exit(0 if passed else 1)
