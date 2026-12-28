import assert from "node:assert/strict";
import test from "node:test";
import labels from "../../site/version-labels.js";
import "../../site/insights.js";

const insights = globalThis.BenchmarkInsights;

test("legacy Java floors cannot replace measured wall time", () => {
  const row = { lang: "java", median_wall_ms: 82.348, warm_wall_ms: 0.001 };
  assert.equal(labels.runtimeMs(row), 82.348);
  assert.equal(labels.runtimeMs({ ...row, median_wall_ms: 0 }), null);
  assert.equal(labels.cpuMs({ median_user_ms: 0, median_sys_ms: 1.2 }), 1.2);
});

test("fast measurements count and invalid durations cannot skew a mean", () => {
  const rows = [8, 62, 0, undefined, Infinity].map((build_dev_ms) => ({ lang: "go", build_dev_ms }));
  assert.equal(insights.avgByLang(rows, (r) => r.build_dev_ms).get("go"), 35);
});

test("empty and single version selections survive a shared link", () => {
  const selections = { go: new Set(["1.28rc1"]), java: new Set() };
  const param = insights.serializeVersionSelection(selections, {});
  assert.deepEqual(insights.parseVersionSelection(param), selections);
});
