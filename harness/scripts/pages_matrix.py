"""Prepare one language per CI job, then verify all versions on a single host."""

import argparse
import json
import math
import os
import subprocess
import tempfile
from datetime import datetime, timezone
from pathlib import Path

RUNNER = "bin/bench-runner"
BUNDLES = Path("bundles")
SAMPLES = 3
NATIVE = {"cpp", "rust", "go"}
# Python first: longest, most fragile in containerized measure runs.
LANG_ORDER = ("python", "go", "rust", "cpp", "java")


def run(*args):
    subprocess.run(args, check=True)


def ordered_inventory(inventory):
    for lang in LANG_ORDER:
        spec = inventory.get(lang)
        if not spec:
            continue
        for version in spec["versions"]:
            yield lang, version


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
    cmd = [
        "docker", "run", "--rm", "--pull=never", "--network=none",
        "-e", "GOTOOLCHAIN=local", "--user", f"{os.getuid()}:{os.getgid()}", "-e", "HOME=/tmp",
        "--tmpfs", "/run/lock/benchmarks:mode=1777", "--tmpfs", "/tmp:exec,mode=1777",
        "-v", f"{Path.cwd()}:/work:ro", "-v", f"{output}:/work/results",
        "-v", f"{Path.cwd()}/.scratch:/work/.scratch:{access}", "-w", "/work",
        "--entrypoint", f"/work/{RUNNER}", image, "verify", "--stage", phase,
        "--profile", "full", "--lang", lang, "--ver", version["id"],
    ]
    try:
        proc = subprocess.run(cmd, check=True, capture_output=True, text=True)
    except subprocess.CalledProcessError as error:
        raise RuntimeError(
            f"{lang} {version['id']} bench-runner verify failed (exit {error.returncode})\n"
            f"stdout:\n{error.stdout}\nstderr:\n{error.stderr}"
        ) from error
    if proc.stdout.strip():
        print(proc.stdout.strip(), flush=True)
    if proc.stderr.strip():
        print(proc.stderr.strip(), flush=True)
    matches = list(output.glob("*/trials.jsonl"))
    if len(matches) != 1:
        raise RuntimeError(
            f"{lang} {version['id']}: expected exactly one trials.jsonl under {output}, "
            f"found {len(matches)}"
        )
    lines = [line for line in matches[0].read_text().splitlines() if line.strip()]
    if not lines:
        raise RuntimeError(f"{lang} {version['id']}: empty trials.jsonl at {matches[0]}")
    return [json.loads(line) for line in lines]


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
        timing = trial.get("timing", {})
        for key in ("wall_ns", "user_ns", "sys_ns"):
            values = timing.get(key, [])
            minimum = 1 if key == "wall_ns" else 0
            if (not isinstance(values, list) or len(values) != SAMPLES
                    or any(type(v) is not int or v < minimum for v in values)):
                raise ValueError(f"{cell(trial)}: invalid {key} samples {values}")
    # Each measured process and the discarded launch passed golden verification.
    plan.update(profile="verify", finished_at=datetime.now(timezone.utc).isoformat(),
                protocol=dict(driver="docker", samples_per_trial=SAMPLES, warmup_rounds=1, trials=1,
                              rounds=1, determinism_ok=True))
    directory = Path("results") / plan["id"]
    directory.mkdir(parents=True)
    (directory / "trials.jsonl").write_text("".join(json.dumps(t) + "\n" for t in trials))
    (directory / "manifest.json").write_text(json.dumps(plan))


def validate_report(plan, report):
    rows = report["rows"]
    expected = {cell(item) for item in plan["matrix"]}
    if (report["manifest_id"] != plan["id"] or len(rows) != len(expected)
            or {cell(r) for r in rows} != expected):
        raise ValueError("Report does not match this run")
    for row in rows:
        fields = ["median_wall_ms", "p95_wall_ms", "artifact_dev_kb", "median_cpu_ms", "cpu_pct"]
        if row["lang"] != "python":
            fields.append("build_dev_ms")
        if row["lang"] == "go":
            fields.append("import_setup_ms")
        if row["program"] == "01-hello-startup":
            fields.append("startup_ms")
        for field in fields:
            value = row.get(field)
            if type(value) not in (int, float) or not math.isfinite(value) or value <= 0:
                raise ValueError(f"{cell(row)}: invalid {field}={value}")
        if row.get("trial_count") != SAMPLES or row["p95_wall_ms"] < row["median_wall_ms"]:
            raise ValueError(f"{cell(row)}: inconsistent sample count or timings")


def measure(inventory):
    plan = json.loads(subprocess.check_output([RUNNER, "plan", "--profile", "full"]))
    trials = []
    for lang, version in ordered_inventory(inventory):
        print(f"::group::{lang} {version['id']}", flush=True)
        try:
            with tempfile.TemporaryDirectory() as output:
                batch = stage(lang, version, Path(output), "prebuilt")
                trials.extend(batch)
                print(f"::notice::{lang} {version['id']}: {len(batch)} trials", flush=True)
        finally:
            print("::endgroup::", flush=True)
    assemble(plan, trials)
    run(RUNNER, "report")
    report = json.loads(Path("site/data/report.json").read_text())
    validate_report(plan, report)
    print("::group::Validated timings in milliseconds")
    for row in report["rows"]:
        print(*cell(row), "median", row["median_wall_ms"], "build", row.get("build_dev_ms", "N/A"))
    print("::endgroup::")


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
