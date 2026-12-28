(function (global) {
  "use strict";

  const LANG_COLORS = {
    go: "#38bdf8",
    rust: "#fb923c",
    cpp: "#a99bff",
    java: "#ff8198",
    python: "#4ade80",
  };

  const categoryLabels = {
    smoke: "Startup check",
    parse: "Parse",
    alloc: "Memory allocation",
    compute: "Compute",
    graph: "Graph",
    io: "I/O",
    datastructures: "Data structures",
    concurrency: "Concurrency",
    network: "Network",
    storage: "Storage",
  };

  function langColor(lang) {
    if (!lang) return "#94a3b8";
    return LANG_COLORS[String(lang).toLowerCase()] || "#94a3b8";
  }

  function categoryLabel(key) {
    if (!key) return "—";
    return categoryLabels[key] || key;
  }

  // Older reports contain clamped Java estimates. Compare the measured
  // process duration for every language, including those historical reports.
  function runtimeMs(row) {
    const ms = row?.median_wall_ms;
    return Number.isFinite(ms) && ms > 0 ? ms : null;
  }

  function cpuMs(row) {
    const ms = row.median_cpu_ms ?? ((row.median_user_ms ?? 0) + (row.median_sys_ms ?? 0));
    return Number.isFinite(ms) && ms > 0 ? ms : null;
  }

  function goMajorLabel(versionID) {
    let id = String(versionID).replace(/\.$/, "");
    if (id.includes("rc")) {
      const parts = id.split("rc");
      const m = /^(\d+)\.(\d+)/.exec(parts[0]);
      if (m) return `Go ${m[1]}.${m[2]} RC`;
      return `Go ${id}`;
    }
    const m = /^(\d+)\.(\d+)/.exec(id);
    if (m) return `Go ${m[1]}.${m[2]}`;
    return `Go ${versionID}`;
  }

  function majorDisplayLabel(lang, versionID) {
    const l = String(lang || "").toLowerCase();
    const id = String(versionID || "");
    switch (l) {
      case "go":
        return goMajorLabel(id);
      case "rust": {
        const m = /^(\d+)\.(\d+)/.exec(id);
        return m ? `Rust ${m[1]}.${m[2]}` : `Rust ${id}`;
      }
      case "cpp": {
        const m = /gcc-(\d+)/.exec(id);
        return m ? `GCC ${m[1]}` : id;
      }
      case "java": {
        const m = /temurin-(\d+)/.exec(id);
        return m ? `Java ${m[1]}` : `Java ${id}`;
      }
      case "python": {
        const m = /^(\d+)\.(\d+)/.exec(id);
        return m ? `Python ${m[1]}.${m[2]}` : `Python ${id}`;
      }
      default:
        return id || "—";
    }
  }

  function rowVersionLabel(row) {
    if (row.version_label) return row.version_label;
    return majorDisplayLabel(row.lang, row.version);
  }

  const api = {
    LANG_COLORS,
    categoryLabels,
    categoryLabel,
    langColor,
    runtimeMs,
    cpuMs,
    majorDisplayLabel,
    rowVersionLabel,
  };

  if (typeof module !== "undefined" && module.exports) {
    module.exports = api;
  }
  global.BenchmarkLabels = api;
})(typeof globalThis !== "undefined" ? globalThis : typeof window !== "undefined" ? window : this);
