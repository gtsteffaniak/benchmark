"""Run the entire Pages matrix sequentially on one fresh Linux CI host."""

import json
import os
import subprocess
import tempfile
from datetime import datetime, timezone
from pathlib import Path

import yaml

RUNNER = "bin/bench-runner"


def run(*args):
    subprocess.run(args, check=True)


def measure(lang, version, output):
    for path in ("results", ".scratch"):
        Path(path).mkdir(exist_ok=True)
    image = version["image"]
    if version.get("derived"):
        run("docker", "build", "-f", version["dockerfile"], "-t", image, ".")
    else:
        run("docker", "pull", image)
    try:
        # Keep the compiler cache within one version. Override the derived
        # Rust image's shell entrypoint and prevent Go toolchain auto-upgrades.
        run("docker", "run", "--rm", "--network=none", "-e", "GOTOOLCHAIN=local",
            "--user", f"{os.getuid()}:{os.getgid()}", "-e", "HOME=/tmp",
            "--tmpfs", "/run/lock/benchmarks:mode=1777",
            "-v", f"{Path.cwd()}:/work:ro", "-v", f"{output}:/work/results",
            "--tmpfs", "/work/.scratch:exec,mode=1777", "-w", "/work",
            "--entrypoint", f"/work/{RUNNER}", image,
            "verify", "--profile", "full", "--lang", lang, "--ver", version["id"])
        trials, = output.glob("*/trials.jsonl")
        return [json.loads(line) for line in trials.read_text().splitlines()]
    except subprocess.CalledProcessError:
        for path in output.glob("*/trials.jsonl"):
            for trial in map(json.loads, path.read_text().splitlines()):
                if trial["status"] != "ok":
                    print(cell(trial), trial.get("error", trial["status"]), flush=True)
        raise
    finally:
        # The hosted runner cannot keep all compiler images on disk.
        run("docker", "image", "rm", image)


def cell(row):
    return row["lang"], row["version"], row["program"]


def assemble(plan, trials):
    expected = {cell(row) for row in plan["matrix"]}
    actual = {cell(row) for row in trials if row["status"] == "ok" and row.get("verify", {}).get("ok")}
    if actual != expected or len(trials) != len(expected):
        raise ValueError(f"Invalid matrix: missing {expected - actual}, unexpected {actual - expected}, "
                         f"{len(trials)} trials for {len(expected)} cells")
    for index, trial in enumerate(trials):
        trial.update(manifest_id=plan["id"], trial_index=index)
    # Full selects the inventory. Verify measures one golden sample per cell.
    plan.update(profile="verify", finished_at=datetime.now(timezone.utc).isoformat(),
                protocol=dict(driver="docker", samples_per_trial=1, trials=1,
                              rounds=1, determinism_ok=True))
    directory = Path("results") / plan["id"]
    directory.mkdir(parents=True)
    (directory / "trials.jsonl").write_text("".join(json.dumps(t) + "\n" for t in trials))
    (directory / "manifest.json").write_text(json.dumps(plan))


def main():
    plan = json.loads(subprocess.check_output([RUNNER, "plan", "--profile", "full"]))
    inventory = yaml.safe_load(Path("config/toolchains.yaml").read_text())
    trials = []
    for lang, spec in inventory["languages"].items():
        for version in spec["versions"]:
            print(f"::group::{lang} {version['id']}", flush=True)
            try:
                with tempfile.TemporaryDirectory() as output:
                    trials.extend(measure(lang, version, Path(output)))
            except (subprocess.CalledProcessError, ValueError) as error:
                print(f"::error::{error}", flush=True)
            finally:
                print("::endgroup::", flush=True)
    assemble(plan, trials)
    run(RUNNER, "report")
    report = json.loads(Path("site/data/report.json").read_text())
    if report["manifest_id"] != plan["id"] or len(report["rows"]) != len(plan["matrix"]):
        raise ValueError("Report does not match this run")


if __name__ == "__main__":
    main()
