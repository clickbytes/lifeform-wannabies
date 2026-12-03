"""Run connected LIFE simulation models or inspect research coverage."""

import argparse
from graphlib import TopologicalSorter
import hashlib
import json
import math
from pathlib import Path
import re
import runpy
import sys


ROOT = Path(__file__).resolve().parent
SLUG = re.compile(r"[a-z0-9]+(?:-[a-z0-9]+)*")
FIELD = {
    "open": "decisive observation missing",
    "partial": "some observations available",
    "observed": "criterion observed",
    "counterevidence": "contrary observation recorded",
}


def unique_keys(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"duplicate JSON key: {key}")
        result[key] = value
    return result


AXES = ("foundation", "decidability", "leverage")


def check_rating(key, rating):
    """Every question carries a dated rating on three axes, each 0 to 3.

    The scale is fixed in iterations/plan-question-ratings.md. The axes stay
    separate on purpose: a central question that nothing can decide and a
    decidable one that changes nothing would share a single score.
    """
    if not isinstance(rating, dict):
        raise ValueError(f"{key}: missing rating")
    for axis in AXES:
        value = rating.get(axis)
        if isinstance(value, bool) or not isinstance(value, int) or not 0 <= value <= 3:
            raise ValueError(f"{key}: rating {axis} must be an integer from 0 to 3")
    if rating.get("answered_elsewhere") not in ("no", "partly", "yes"):
        raise ValueError(f"{key}: rating answered_elsewhere must be no, partly or yes")
    for field in ("basis", "depth", "date"):
        if not isinstance(rating.get(field), str) or not rating[field].strip():
            raise ValueError(f"{key}: rating missing {field}")
    if not re.fullmatch(r"\d{4}-\d{2}-\d{2}", rating["date"]):
        raise ValueError(f"{key}: rating date must be YYYY-MM-DD")
    # A rating that names neither what it found nor where it looked cannot be rechecked.
    if not rating.get("sources") and not rating.get("queries"):
        raise ValueError(f"{key}: rating needs a source or a recorded query")


def load_coverage(root):
    register = json.loads((root / "questions.json").read_bytes(), object_pairs_hook=unique_keys)
    assessment = register["assessment"]
    for field in ("status", "revision", "plain", "source"):
        if not isinstance(assessment[field], str) or not assessment[field].strip():
            raise ValueError(f"programme assessment: missing {field}")
    goals = {}
    mapped = set()
    for record in register["questions"]:
        key = record["id"]
        if key in goals or record["field"] not in FIELD:
            raise ValueError(f"duplicate goal or unknown evidence state: {key}")
        planned = record["models"]
        if not isinstance(planned, list) or any(not SLUG.fullmatch(name) for name in planned):
            raise ValueError(f"{key}: expected distinct model folder names")
        if len(planned) != len(set(planned)):
            raise ValueError(f"{key}: duplicate model folder")
        for field in ("question", "method", "known", "next", "source"):
            if not isinstance(record[field], str) or not record[field].strip():
                raise ValueError(f"{key}: missing {field}")
        if not (root.parent / record["source"].split("#")[0]).is_file():
            raise ValueError(f"{key}: missing evidence source {record['source']}")
        check_rating(key, record.get("rating"))
        goals[key] = record
        mapped.update(record["models"])
    available = {path.parent.name for path in root.glob("*/model.py")}
    missing_axes = {"persistence", "heredity", "independence", "timing"} - goals.keys()
    if missing_axes:
        raise ValueError(f"missing core research questions: {sorted(missing_axes)}")
    if available - mapped:
        raise ValueError(f"models without a research question: {sorted(available - mapped)}")
    return assessment, goals, available


def finite(value, label):
    if isinstance(value, bool) or not isinstance(value, (float, int)) or not math.isfinite(value):
        raise ValueError(f"{label}: expected a finite number")
    return value


def port(ref):
    model, separator, name = ref.partition(".")
    if not separator or not SLUG.fullmatch(model) or not name.isidentifier():
        raise ValueError(f"expected model.output, got {ref!r}")
    return model, name


def run_scenario(path, goals, available, root=ROOT):
    raw = path.read_bytes()
    scenario = json.loads(raw, object_pairs_hook=unique_keys)
    goal = goals[scenario["goal"]]
    wiring = scenario["models"]
    models = {}
    dependencies = {}
    hashes = {}
    for name, inputs in wiring.items():
        if name not in available:
            raise ValueError(f"model unavailable in this checkout: {name}")
        file = root / name / "model.py"
        models[name] = runpy.run_path(str(file))
        hashes[name] = hashlib.sha256(file.read_bytes()).hexdigest()
        if set(inputs) != set(models[name]["INPUTS"]):
            raise ValueError(f"{name}: expected input ports {sorted(models[name]['INPUTS'])}")
        dependencies[name] = {port(binding["from"])[0] for binding in inputs.values() if "from" in binding}
        if dependencies[name] - wiring.keys():
            raise ValueError(f"{name}: upstream model missing from scenario: {dependencies[name] - wiring.keys()}")

    target = scenario["target"]
    target_model, output = port(target["from"])
    if target_model not in wiring or target_model not in goal["models"]:
        raise ValueError("the target must belong to a scenario model mapped to this question")
    target_quantity, target_unit = models[target_model]["OUTPUTS"][output]
    bounds = target.keys() & {"at_least", "at_most"}
    if len(bounds) != 1:
        raise ValueError("specify one target bound: at_least or at_most")
    bound = bounds.pop()
    threshold = finite(target[bound], f"target.{bound}")
    if target_unit != target["unit"]:
        raise ValueError(f"target unit must be {target_unit}")
    if target_quantity.endswith("_probability") and not 0 <= threshold <= 1:
        raise ValueError("a probability target must be between zero and one")
    if not isinstance(target["question"], str) or not target["question"].strip():
        raise ValueError("target.question is required")

    runs = {}
    for name in TopologicalSorter(dependencies).static_order():
        model = models[name]
        inputs = {}
        for key, binding in wiring[name].items():
            quantity, unit = model["INPUTS"][key]
            where = f"{name}.{key}"
            if "from" in binding:
                if set(binding) != {"from"}:
                    raise ValueError(f"{where}: use one upstream reference per input")
                producer, field = port(binding["from"])
                source = runs[producer]["outputs"][field]
                if (source["quantity"], source["unit"]) != (quantity, unit):
                    raise ValueError(f"{where}: incompatible upstream quantity or unit")
                inputs[key] = {**source, "from": binding["from"]}
            else:
                if set(binding) != {"value", "unit", "basis", "source"} or binding["unit"] != unit:
                    raise ValueError(f"{where}: expected value, unit ({unit}), basis and source")
                if binding["basis"] not in ("assumed", "nominal", "measured"):
                    raise ValueError(f"{where}: unknown input basis")
                if not isinstance(binding["source"], str) or not binding["source"].strip():
                    raise ValueError(f"{where}: invalid provenance")
                finite(binding["value"], where)
                inputs[key] = {**binding, "quantity": quantity}
        values = model["simulate"](**{key: item["value"] for key, item in inputs.items()})
        if set(values) != set(model["OUTPUTS"]):
            raise ValueError(f"{name}: returned outputs differ from declared ports")
        outputs = {}
        for key, (quantity, unit) in model["OUTPUTS"].items():
            value = finite(values[key], f"{name}.{key}")
            if quantity.endswith("_probability") and not 0 <= value <= 1:
                raise ValueError(f"{name}.{key}: probability outside [0, 1]")
            outputs[key] = {"value": value, "quantity": quantity, "unit": unit}
        runs[name] = {"model_sha256": hashes[name], "inputs": inputs, "outputs": outputs}
        if model.get("DEPENDENCIES"):
            runs[name]["dependency_sha256"] = {
                file.relative_to(root.parent).as_posix(): hashlib.sha256(file.read_bytes()).hexdigest()
                for file in model["DEPENDENCIES"]
            }

    actual = runs[target_model]["outputs"][output]["value"]
    met = actual >= threshold if bound == "at_least" else actual <= threshold
    return {"scenario_sha256": hashlib.sha256(raw).hexdigest(), "goal": goal, "models": runs,
            "criterion": {**target, "actual": actual, "quantity": target_quantity, "met_in_model": met}}


def print_run(report):
    goal, criterion = report["goal"], report["criterion"]
    print(criterion["question"])
    verdict = "MET" if criterion["met_in_model"] else "MISSED"
    print(f"Simulation threshold: {verdict}")
    actual = criterion["actual"]
    if "at_least" in criterion:
        label, threshold = "minimum", criterion["at_least"]
    else:
        label, threshold = "maximum", criterion["at_most"]
    if criterion["quantity"].endswith("_probability"):
        print(f"{actual:.2%}  ({label} {threshold:.2%})")
    else:
        print(f"{actual:g} {criterion['unit']}  ({label} {threshold:g} {criterion['unit']})")
    print("Empirical evidence: " + FIELD[goal["field"]])
    print(goal["next"])
    print(goal["method"])
    for name, model in report["models"].items():
        for key, item in model["inputs"].items():
            if "basis" in item:
                value = item["value"]
                display = str(value) if isinstance(value, int) else f"{value:g}"
                print(f"  {key} = {display} [{item['unit']}] ({item['basis']})")
        for key, output in model["outputs"].items():
            print(f"  {name}.{key} = {output['value']:g} [{output['unit']}]")


def print_coverage(report):
    assessment = report["assessment"]
    print("# What are we looking for and what do we know?")
    print()
    print(assessment["plain"], f"[LIFE {assessment['revision']}](../{assessment['source']})")
    print("\n[What does it mean to follow one particle and its descendants? An example and search terms](HOW-TO-READ.md)")
    for item in report["questions"]:
        print("\n## " + item["question"] + "\n")
        print("**Evidence** — " + FIELD[item["field"]] + ".")
        print(item["known"])
        print()
        print(item["next"] + f" [LIFE](../{item['source']})")
        print(f"\nMethod · {item['method']}")
        rating = item["rating"]
        scores = ", ".join(f"{axis} {rating[axis]}" for axis in AXES)
        print(f"\nRating · {scores} of 3; answered elsewhere: {rating['answered_elsewhere']} "
              f"({rating['date']}, [scale](../iterations/plan-question-ratings.md)). {rating['basis']}")
        for label, key in [("Implemented", "implemented"), ("Planned", "planned")]:
            if item[key]:
                names = ", ".join(f"`{name}`" for name in item[key])
                print(f"\n{label} · {names}")


def run_examples(goals, available):
    examples = []
    covered = set()
    for path in [ROOT / "arrival-example.json", *sorted(ROOT.glob("*/example.json"))]:
        run = run_scenario(path, goals, available)
        run["file"] = path.relative_to(ROOT).as_posix()
        examples.append(run)
        covered.update(run["models"])
    if covered != available:
        raise ValueError(f"models without an example: {sorted(available - covered)}")
    order = {goal: i for i, goal in enumerate(goals)}
    return sorted(examples, key=lambda run: order[run["goal"]["id"]])


def print_examples(report):
    print("# LIFE scenario results\n")
    print(report["assessment"]["plain"])
    print("\n[What do we mean by a particle, a division and inheritance?](HOW-TO-READ.md)")
    print("\nFR2 compares measured well readings with a passive null. The other results are predictions under illustrative assumptions. Each threshold addresses a separate question.")
    print("\n| Question | Result | Threshold | Met in scenario |")
    print("| --- | ---: | ---: | --- |")
    for run in report["scenarios"]:
        c = run["criterion"]
        bound = "at_least" if "at_least" in c else "at_most"
        sign = "≥" if bound == "at_least" else "≤"
        if c["quantity"].endswith("_probability"):
            value, limit = f"{c['actual']:.2%}", f"{c[bound]:.2%}"
        else:
            value, limit = f"{c['actual']:.6g} {c['unit']}", f"{c[bound]:g} {c['unit']}"
        passed = "yes" if c["met_in_model"] else "no"
        print(f"| [{c['question']}]({run['file']}) | {value} | {sign} {limit} | {passed} |")
    print("\n[Evidence and outstanding measurements](STATUS.md)")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--scenario", type=Path, help="scenario JSON (default: arrival-example.json)")
    mode.add_argument("--coverage", action="store_true", help="show current evidence and missing models")
    mode.add_argument("--all", action="store_true", help="run every checked-in example scenario")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args()
    try:
        assessment, goals, available = load_coverage(ROOT)
        if args.coverage:
            coverage = [{**g, "implemented": [m for m in g["models"] if m in available],
                         "planned": [m for m in g["models"] if m not in available]} for g in goals.values()]
            report = {"assessment": assessment, "questions": coverage}
        elif args.all:
            report = {"assessment": assessment, "scenarios": run_examples(goals, available)}
        else:
            report = run_scenario(args.scenario or ROOT / "arrival-example.json", goals, available)
            report["assessment"] = assessment
    except (OSError, ValueError, KeyError, TypeError, AttributeError, ArithmeticError, ImportError) as error:
        parser.exit(1, f"Simulation framework: {error}\n")
    if args.json:
        print(json.dumps(report, indent=2, allow_nan=False))
    elif args.coverage:
        print_coverage(report)
    elif args.all:
        print_examples(report)
    else:
        print_run(report)


if __name__ == "__main__":
    sys.path.insert(0, str(ROOT.parent))
    sys.stdout.reconfigure(encoding="utf-8")
    main()
