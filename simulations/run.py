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
    "open": ("decisive observation missing", "brakuje rozstrzygającej obserwacji"),
    "partial": ("some observations available", "mamy część potrzebnych obserwacji"),
    "observed": ("criterion observed", "kryterium zaobserwowano"),
    "counterevidence": ("contrary observation recorded", "zapisano obserwację przeciwną"),
}


def unique_keys(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"duplicate JSON key: {key}")
        result[key] = value
    return result


def load_coverage(root):
    register = json.loads((root / "questions.json").read_bytes(), object_pairs_hook=unique_keys)
    assessment = register["assessment"]
    for field in ("status", "revision", "plain", "plain_pl", "source"):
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
        for field in ("question", "question_pl", "method", "known", "known_pl", "next", "next_pl", "source"):
            if not isinstance(record[field], str) or not record[field].strip():
                raise ValueError(f"{key}: missing {field}")
        if not (root.parent / record["source"].split("#")[0]).is_file():
            raise ValueError(f"{key}: missing evidence source {record['source']}")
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
    for label in ("question", "question_pl"):
        if not isinstance(target[label], str) or not target[label].strip():
            raise ValueError(f"target.{label} is required")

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


def print_run(report, pl):
    goal, criterion = report["goal"], report["criterion"]
    print(criterion["question_pl" if pl else "question"])
    if pl:
        verdict = "OSIĄGNIĘTY" if criterion["met_in_model"] else "NIEOSIĄGNIĘTY"
        print(f"Próg w symulacji: {verdict}")
    else:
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
    print(("Dowody w badaniu: " if pl else "Empirical evidence: ") + FIELD[goal["field"]][int(pl)])
    print(goal["next_pl" if pl else "next"])
    print(goal["method"])
    for name, model in report["models"].items():
        for key, item in model["inputs"].items():
            if "basis" in item:
                basis = item["basis"]
                if pl:
                    basis = {"assumed": "założenie", "nominal": "nominalne", "measured": "pomiar"}[basis]
                value = item["value"]
                display = str(value) if isinstance(value, int) else f"{value:g}"
                print(f"  {key} = {display} [{item['unit']}] ({basis})")
        for key, output in model["outputs"].items():
            print(f"  {name}.{key} = {output['value']:g} [{output['unit']}]")


def print_coverage(report, pl):
    assessment = report["assessment"]
    print("# " + ("Czego szukamy i co już wiemy?" if pl else "What are we looking for and what do we know?"))
    print()
    print(assessment["plain_pl" if pl else "plain"], f"[LIFE {assessment['revision']}](../{assessment['source']})")
    if pl:
        print("\n[Co to znaczy śledzić jedną drobinę i jej potomków? Przykład i hasła do wyszukania](JAK-CZYTAC.pl.md)")
    for item in report["questions"]:
        print("\n## " + item["question_pl" if pl else "question"] + "\n")
        print(("**Stan dowodów** — " if pl else "**Evidence** — ") + FIELD[item["field"]][int(pl)] + ".")
        print(item["known_pl" if pl else "known"])
        print()
        print(item["next_pl" if pl else "next"] + f" [LIFE](../{item['source']})")
        print("\n" + ("Metoda" if pl else "Method") + f" · {item['method']}")
        for label, key in [(("Dostępne" if pl else "Implemented"), "implemented"),
                           (("Planowane" if pl else "Planned"), "planned")]:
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


def print_examples(report, pl):
    print("# " + ("Wyniki scenariuszy LIFE" if pl else "LIFE scenario results") + "\n")
    print(report["assessment"]["plain_pl" if pl else "plain"])
    if pl:
        print("\n[Co nazywamy drobiną, podziałem i dziedziczeniem?](JAK-CZYTAC.pl.md)")
        print("\nFR2 zestawia odczyty z doświadczenia z modelem biernego transferu. Pozostałe wartości są prognozami dla założeń przykładowych. Progi dotyczą osobnych pytań.")
        print("\n| Pytanie | Wynik | Próg | Spełniony w scenariuszu |")
    else:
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
        passed = ("tak" if pl else "yes") if c["met_in_model"] else ("nie" if pl else "no")
        print(f"| [{c['question_pl' if pl else 'question']}]({run['file']}) | {value} | {sign} {limit} | {passed} |")
    print("\n" + ("[Stan obserwacji i brakujące pomiary](STATUS.pl.md)" if pl else "[Evidence and outstanding measurements](questions.json)"))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--scenario", type=Path, help="scenario JSON (default: arrival-example.json)")
    mode.add_argument("--coverage", action="store_true", help="show current evidence and missing models")
    mode.add_argument("--all", action="store_true", help="run every checked-in example scenario")
    parser.add_argument("--lang", choices=("en", "pl"), default="en")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args()
    pl = args.lang == "pl"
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
        print_coverage(report, pl)
    elif args.all:
        print_examples(report, pl)
    else:
        print_run(report, pl)


if __name__ == "__main__":
    sys.path.insert(0, str(ROOT.parent))
    sys.stdout.reconfigure(encoding="utf-8")
    main()
