"""Prepare one language per CI job, then verify all versions on a single host."""

import argparse
import json
import os
import subprocess
import tempfile
from datetime import datetime, timezone
from pathlib import Path

RUNNER = "bin/bench-runner"
BUNDLES = Path("bundles")
NATIVE = {"cpp", "rust", "go"}


def run(*args):
    subprocess.run(args, check=True)


def runtime_image(lang, version):
    if lang in NATIVE:
        return f"bench-runtime/{lang}:{version['id']}"
    return version["image"]


def stage(lang, version, output, phase):
    for path in ("results", ".scratch"):
        Path(path).mkdir(exist_ok=True)
    preparing = phase == "prepare"
    image = version["image"] if preparing else runtime_image(lang, version)
    access = "rw" if preparing else "ro"
    run("docker", "run", "--rm", "--pull=never", "--network=none",
        "-e", "GOTOOLCHAIN=local", "--user", f"{os.getuid()}:{os.getgid()}", "-e", "HOME=/tmp",
        "--tmpfs", "/run/lock/benchmarks:mode=1777", "--tmpfs", "/tmp:exec,mode=1777",
        "-v", f"{Path.cwd()}:/work:ro", "-v", f"{output}:/work/results",
        "-v", f"{Path.cwd()}/.scratch:/work/.scratch:{access}", "-w", "/work",
        "--entrypoint", f"/work/{RUNNER}", image, "verify", "--stage", phase,
        "--profile", "full", "--lang", lang, "--ver", version["id"])
    trials, = output.glob("*/trials.jsonl")
    return [json.loads(line) for line in trials.read_text().splitlines()]


def prepare(lang, versions):
    BUNDLES.mkdir(exist_ok=True)
    for version in versions:
        image = version["image"]
        print(f"::group::Prepare {lang} {version['id']}", flush=True)
        if version.get("derived"):
            run("docker", "build", "-f", version["dockerfile"], "-t", image, ".")
        else:
            run("docker", "pull", image)
        with tempfile.TemporaryDirectory() as tmp:
            stage(lang, version, Path(tmp), "prepare")
            if lang in NATIVE:
                # Keep each compiler's own libc and C++ runtime, without shipping
                # the compiler or requiring it on the measurement host.
                archive = Path(tmp) / "runtime.tar"
                with archive.open("wb") as stream:
                    subprocess.run([
                        "docker", "run", "--rm", "--network=none", "-v", f"{Path.cwd()}:/work:ro",
                        "--entrypoint", "/bin/bash", image, "/work/harness/scripts/native-runtime.sh",
                        f"/work/.scratch/{lang}/{version['id']}",
                    ], stdout=stream, check=True)
                run("docker", "import", archive, runtime_image(lang, version))
                run("docker", "image", "rm", image)
        print("::endgroup::", flush=True)

    # Save related images together so shared layers are transferred only once.
    images = [runtime_image(lang, v) for v in versions]
    run("bash", "-o", "pipefail", "-c", 'docker save "$@" | zstd -T0 -3 > "$0"',
        BUNDLES / f"{lang}.images.tar.zst", *images)
    run("tar", "--zstd", "-cf", BUNDLES / f"{lang}.builds.tar.zst", f".scratch/{lang}")


def restore(inventory):
    for lang in inventory:
        images = BUNDLES / f"{lang}.images.tar.zst"
        builds = BUNDLES / f"{lang}.builds.tar.zst"
        run("docker", "load", "-i", images)
        run("tar", "--zstd", "-xf", builds)
        images.unlink()
        builds.unlink()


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


def measure(inventory):
    plan = json.loads(subprocess.check_output([RUNNER, "plan", "--profile", "full"]))
    trials = []
    for lang, spec in inventory.items():
        for version in spec["versions"]:
            print(f"::group::{lang} {version['id']}", flush=True)
            try:
                with tempfile.TemporaryDirectory() as output:
                    trials.extend(stage(lang, version, Path(output), "prebuilt"))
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
    parser = argparse.ArgumentParser()
    parser.add_argument("command", choices=["prepare", "restore", "measure"])
    parser.add_argument("--lang")
    args = parser.parse_args()
    languages = json.loads(Path("bin/languages.json").read_text())
    if args.command == "prepare":
        prepare(args.lang, languages[args.lang]["versions"])
    elif args.command == "restore":
        restore(languages)
    else:
        measure(languages)
