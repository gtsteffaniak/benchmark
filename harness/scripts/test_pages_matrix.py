"""Exercise the real planner and report writer without downloading compiler images."""

import json
import os
import shutil
import subprocess
import tempfile
import unittest
from contextlib import chdir
from pathlib import Path
from unittest.mock import patch

import yaml

import pages_matrix as matrix


class PagesMatrixTest(unittest.TestCase):
    def test_prebuilt_requires_preparation(self):
        root = Path(__file__).resolve().parents[2]
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            shutil.copytree(root / "config", "config")
            program = "01-hello-startup"
            shutil.copytree(root / "programs" / program, Path("programs") / program)
            runner = str(root / matrix.RUNNER)
            args = [runner, "verify", "--lang", "cpp", "--prog", program, "--stage"]
            with self.assertRaises(subprocess.CalledProcessError):
                matrix.run(*args, "prebuilt")
            matrix.run(*args, "prepare")
            metadata, = Path(".scratch").glob("cpp/*/*/prepared.json")
            build = json.loads(metadata.read_text())
            # A runtime job has no compiler and must retain the preparation timing.
            with patch.dict(os.environ, PATH=""):
                matrix.run(*args, "prebuilt")
            trials = [json.loads(p.read_text()) for p in Path("results").glob("*/trials.jsonl")]
            verified, = [t for t in trials if t["status"] == "ok"]
            self.assertTrue(verified["verify"]["ok"])
            self.assertEqual(len(verified["timing"]["wall_ns"]), 3)
            self.assertEqual(verified["timing"]["build_wall_ns"], build["BuildWallNS"])
            self.assertEqual(verified["timing"]["artifact_bytes"], build["ArtifactBytes"])

    def test_measure_orders_python_first(self):
        root = Path(__file__).resolve().parents[2]
        languages = yaml.safe_load((root / "config/toolchains.yaml").read_text())["languages"]
        order = [lang for lang, _ in matrix.ordered_inventory(languages)]
        self.assertEqual(order[0], "python")
        self.assertGreater(len(order), 10)

    def test_full_report(self):
        root = Path(__file__).resolve().parents[2]
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            shutil.copytree(root / "config", "config")
            runner = str(root / matrix.RUNNER)
            programs = yaml.safe_load(Path("config/programs.yaml").read_text())["programs"]

            def fake_measure(lang, version, output, phase):
                self.assertEqual(phase, "prebuilt")
                return [dict(lang=lang, version=version["id"], program=p["id"], status="ok",
                             verify={"ok": True}, timing={"wall_ns": [1000000] * 3,
                             "user_ns": [0] * 3, "sys_ns": [200000] * 3,
                             "build_wall_ns": 8000000, "import_setup_ns": 4000000 if lang == "go" else 0,
                             "artifact_bytes": 1024}) for p in programs]

            with patch.object(matrix, "RUNNER", runner), patch.object(matrix, "stage", fake_measure):
                matrix.measure(yaml.safe_load(Path("config/toolchains.yaml").read_text())["languages"])
            report = json.loads(Path("site/data/report.json").read_text())
            self.assertEqual(report["summary"]["toolchains_measured"], 33)
            self.assertEqual(report["summary"]["passed"], 660)
            self.assertEqual(report["profile"], "verify")
            self.assertEqual(report["protocol"]["driver"], "docker")

    def test_reject_bad_measurements(self):
        row = dict(lang="go", version="1.21.13", program="01-hello-startup", trial_count=3,
                   median_wall_ms=1, p95_wall_ms=2, startup_ms=1, median_cpu_ms=0.5,
                   cpu_pct=50, artifact_dev_kb=100, build_dev_ms=8, import_setup_ms=4)
        plan = dict(id="run", matrix=[row])
        for key in ("median_wall_ms", "p95_wall_ms", "startup_ms", "median_cpu_ms",
                    "cpu_pct", "artifact_dev_kb", "build_dev_ms", "import_setup_ms", "trial_count"):
            for value in (0, None):
                with self.subTest(key=key, value=value), self.assertRaises(ValueError):
                    matrix.validate_report(plan, dict(manifest_id="run", rows=[dict(row, **{key: value})]))

    def test_reject_incomplete_results(self):
        row = dict(lang="go", version="1.21.13", program="hello", status="ok", verify={"ok": True})
        for trials in ([], [row, row], [dict(row, status="failed")], [dict(row, version="wrong")],
                       [dict(row, verify={"ok": False})]):
            with self.subTest(trials=trials), self.assertRaises(ValueError):
                matrix.assemble({"matrix": [row]}, trials)


if __name__ == "__main__":
    unittest.main()
