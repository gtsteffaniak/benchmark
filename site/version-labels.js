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
    smoke: "Smoke",
    parse: "Parse",
    alloc: "Allocation",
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

  /** Clock elapsed time (ms) for cross-language comparisons (Java uses warm path when present). */
  function runtimeMs(row) {
    if (!row) return null;
    const warm = row.warm_wall_ms;
    if (warm != null && !Number.isNaN(Number(warm))) return Number(warm);
    const med = row.median_wall_ms;
    if (med != null && !Number.isNaN(Number(med))) return Number(med);
    return null;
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
    majorDisplayLabel,
    rowVersionLabel,
  };

  if (typeof module !== "undefined" && module.exports) {
    module.exports = api;
  }
  global.BenchmarkLabels = api;
})(typeof globalThis !== "undefined" ? globalThis : typeof window !== "undefined" ? window : this);