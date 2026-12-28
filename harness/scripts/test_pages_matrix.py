"""Exercise the real planner and report writer without downloading compiler images."""

import json
import os
import shutil
import tempfile
import unittest
from contextlib import chdir
from pathlib import Path
from unittest.mock import patch

import yaml

import pages_matrix as matrix


class PagesMatrixTest(unittest.TestCase):
    @unittest.skipUnless(os.getenv("GITHUB_ACTIONS"), "requires a disposable Docker runner")
    def test_python_container(self):
        inventory = yaml.safe_load(Path("config/toolchains.yaml").read_text())
        versions = inventory["languages"]["python"]["versions"]
        version = next(v for v in versions if not v.get("verify_pin"))
        with tempfile.TemporaryDirectory() as tmp:
            trials = matrix.measure("python", version, Path(tmp))
        self.assertEqual(len(trials), 18)
        for trial in trials:
            self.assertEqual(trial["version"], version["id"])
            self.assertTrue(trial["verify"]["ok"])

    def test_full_report(self):
        root = Path(__file__).resolve().parents[2]
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            shutil.copytree(root / "config", "config")
            runner = str(root / matrix.RUNNER)
            programs = yaml.safe_load(Path("config/programs.yaml").read_text())["programs"]

            def fake_measure(lang, version, output):
                return [dict(lang=lang, version=version["id"], program=p["id"], status="ok",
                             verify={"ok": True}, timing={"wall_ns": [1000000]}) for p in programs]

            with patch.object(matrix, "RUNNER", runner), patch.object(matrix, "measure", fake_measure):
                matrix.main()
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
