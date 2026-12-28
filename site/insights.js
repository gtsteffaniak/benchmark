(function (global) {
  "use strict";

  const L = global.BenchmarkLabels || {};

  function formatGiB(n) {
    if (n == null || Number.isNaN(Number(n))) return "—";
    return `${Number(n).toFixed(1)} GiB`;
  }

  function avg(values) {
    const v = values.filter((x) => x != null && !Number.isNaN(x) && x >= 0);
    if (!v.length) return null;
    return v.reduce((a, b) => a + b, 0) / v.length;
  }

  /** Ignore values that look like missing measurements (not failed trials). */
  function metricSampleOk(row, metric, value) {
    if (value == null || Number.isNaN(value)) return false;
    if (metric === "build_dev_ms") {
      if (row.lang === "python") return false;
      return value >= 50;
    }
    if (metric === "runtime" || metric === "warm_wall_ms" || metric === "median_wall_ms") {
      return value > 0;
    }
    return value > 0;
  }

  function avgByLang(rows, pick, metricId) {
    const out = new Map();
    for (const lang of new Set(rows.map((r) => r.lang))) {
      const vals = rows
        .filter((r) => r.lang === lang)
        .map((r) => {
          const v = pick(r);
          if (metricId && !metricSampleOk(r, metricId, v)) return null;
          return v;
        })
        .filter((x) => x != null && x > 0);
      const a = avg(vals);
      if (a != null) out.set(lang, a);
    }
    return out;
  }

  function parseVersionSelection(param) {
    const sel = {};
    if (!param) return sel;
    for (const part of param.split(",")) {
      const colon = part.indexOf(":");
      if (colon < 0) continue;
      const lang = part.slice(0, colon);
      const ver = part.slice(colon + 1);
      if (!lang || !ver) continue;
      if (!sel[lang]) sel[lang] = new Set();
      if (ver === "-") {
        sel[lang] = new Set();
        continue;
      }
      sel[lang].add(ver);
    }
    return sel;
  }

  function serializeVersionSelection(sel, report) {
    const parts = [];
    const measuredByLang = new Map();
    if (report?.toolchains) {
      for (const t of report.toolchains) {
        if (!t.measured) continue;
        if (!measuredByLang.has(t.lang)) measuredByLang.set(t.lang, new Set());
        measuredByLang.get(t.lang).add(t.version_id);
      }
    }
    for (const lang of Object.keys(sel).sort()) {
      const set = sel[lang];
      if (!set) continue;
      const all = measuredByLang.get(lang);
      if (all && set.size === all.size && [...all].every((v) => set.has(v))) continue;
      if (set.size === 0) {
        parts.push(`${lang}:-`);
        continue;
      }
      for (const ver of [...set].sort()) parts.push(`${lang}:${ver}`);
    }
    return parts.join(",");
  }

  function defaultVersionSelection(catalog) {
    const sel = {};
    for (const t of catalog) {
      if (!t.measured) continue;
      if (!sel[t.lang]) sel[t.lang] = new Set();
      sel[t.lang].add(t.version_id);
    }
    return sel;
  }

  function rowPassesVersions(r, sel) {
    if (!sel || typeof sel !== "object") return true;
    if (!Object.prototype.hasOwnProperty.call(sel, r.lang)) return true;
    const set = sel[r.lang];
    if (!set || set.size === 0) return false;
    return set.has(r.version);
  }

  function sortRows(rows, key, dir, pickers) {
    const mul = dir < 0 ? -1 : 1;
    const copy = rows.slice();
    copy.sort((a, b) => {
      let va;
      let vb;
      switch (key) {
        case "lang":
          va = a.lang;
          vb = b.lang;
          break;
        case "version":
          va = L.rowVersionLabel ? L.rowVersionLabel(a) : a.version;
          vb = L.rowVersionLabel ? L.rowVersionLabel(b) : b.version;
          break;
        case "program":
          va = a.program;
          vb = b.program;
          break;
        case "category":
          va = a.category || "";
          vb = b.category || "";
          break;
        case "runtime":
          va = L.runtimeMs ? L.runtimeMs(a) : a.median_wall_ms;
          vb = L.runtimeMs ? L.runtimeMs(b) : b.median_wall_ms;
          break;
        default:
          va = a[key];
          vb = b[key];
      }
      if (va == null && vb == null) return 0;
      if (va == null) return 1;
      if (vb == null) return -1;
      if (typeof va === "number" && typeof vb === "number") return mul * (va - vb);
      return mul * String(va).localeCompare(String(vb));
    });
    return copy;
  }

  /** Delta % from newer version to next older (positive = regression). */
  function versionDeltasForProgram(rows, program, catalogVersions) {
    const byVer = new Map();
    for (const r of rows) {
      if (r.program !== program) continue;
      byVer.set(r.version, r);
    }
    const deltas = [];
    for (let i = 0; i < catalogVersions.length - 1; i++) {
      const newer = catalogVersions[i];
      const older = catalogVersions[i + 1];
      const rn = byVer.get(newer.version_id);
      const ro = byVer.get(older.version_id);
      if (!rn || !ro) continue;
      const vn = L.runtimeMs ? L.runtimeMs(rn) : rn.median_wall_ms;
      const vo = L.runtimeMs ? L.runtimeMs(ro) : ro.median_wall_ms;
      if (vn == null || vo == null || vo === 0) continue;
      deltas.push({
        program,
        newer: newer.display_label || newer.version_id,
        older: older.display_label || older.version_id,
        newerMs: vn,
        olderMs: vo,
        deltaPct: (100 * (vn - vo)) / vo,
      });
    }
    return deltas;
  }

  global.BenchmarkInsights = {
    formatGiB,
    avg,
    avgByLang,
    parseVersionSelection,
    serializeVersionSelection,
    defaultVersionSelection,
    rowPassesVersions,
    sortRows,
    versionDeltasForProgram,
  };
})(typeof globalThis !== "undefined" ? globalThis : window);