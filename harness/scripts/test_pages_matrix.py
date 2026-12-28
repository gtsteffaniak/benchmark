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
            self.assertEqual(verified["timing"]["build_wall_ns"], build["BuildWallNS"])
            self.assertEqual(verified["timing"]["artifact_bytes"], build["ArtifactBytes"])

    def test_full_report(self):
        root = Path(__file__).resolve().parents[2]
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            shutil.copytree(root / "config", "config")
            runner = str(root / matrix.RUNNER)
            programs = yaml.safe_load(Path("config/programs.yaml").read_text())["programs"]

            def fake_measure(lang, version, output, phase):
                self.assertEqual(phase, "prebuilt")
                return [dict(lang=lang, version=version["id"], program=p["id"], status="ok",
                             verify={"ok": True}, timing={"wall_ns": [1000000]}) for p in programs]

            with patch.object(matrix, "RUNNER", runner), patch.object(matrix, "stage", fake_measure):
                matrix.measure(yaml.safe_load(Path("config/toolchains.yaml").read_text())["languages"])
            report = json.loads(Path("site/data/report.json").read_text())
            self.assertEqual(report["summary"]["toolchains_measured"], 33)
            self.assertEqual(report["summary"]["passed"], 594)
            self.assertEqual(report["profile"], "verify")
            self.assertEqual(report["protocol"]["driver"], "docker")

    def test_reject_incomplete_results(self):
        row = dict(lang="go", version="1.21.13", program="hello", status="ok", verify={"ok": True})
        for trials in ([], [row, row], [dict(row, status="failed")], [dict(row, version="wrong")],
                       [dict(row, verify={"ok": False})]):
            with self.subTest(trials=trials), self.assertRaises(ValueError):
                matrix.assemble({"matrix": [row]}, trials)


if __name__ == "__main__":
    unittest.main()
