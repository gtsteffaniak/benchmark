(function () {
  "use strict";

  const L = typeof BenchmarkLabels !== "undefined" ? BenchmarkLabels : {};

  const VIEWS = [
    "overview",
    "tables",
    "graphs",
    "trends",
    "matrix",
    "tradeoffs",
    "health",
    "methodology",
  ];

  const METRICS = [
    { id: "runtime", label: "Runtime (warm)", pick: (r) => L.runtimeMs && L.runtimeMs(r) },
    { id: "median_wall_ms", label: "Median wall (ms)", pick: (r) => r.median_wall_ms },
    { id: "p95_wall_ms", label: "P95 wall (ms)", pick: (r) => r.p95_wall_ms },
    { id: "startup_ms", label: "Startup (ms)", pick: (r) => r.startup_ms },
    { id: "build_dev_ms", label: "Dev build (ms)", pick: (r) => r.build_dev_ms },
    { id: "artifact_dev_kb", label: "Artifact (KiB)", pick: (r) => r.artifact_dev_kb },
    { id: "median_user_ms", label: "User CPU (ms)", pick: (r) => r.median_user_ms },
    { id: "cpu_pct", label: "CPU %", pick: (r) => r.cpu_pct },
  ];

  const state = {
    report: null,
    view: "overview",
    tables: {
      category: "",
      query: "",
      langs: new Set(),
      measuredOnly: true,
      showPendingCatalog: false,
    },
    graphs: {
      metric: "runtime",
      category: "",
      showAll: false,
    },
    charts: [],
  };

  function el(tag, props, ...children) {
    const node = document.createElement(tag);
    if (props) {
      for (const [k, v] of Object.entries(props)) {
        if (k === "className") node.className = v;
        else if (k === "text") node.textContent = v == null ? "" : String(v);
        else if (k === "html") node.innerHTML = v;
        else if (k.startsWith("on") && typeof v === "function")
          node.addEventListener(k.slice(2).toLowerCase(), v);
        else if (v != null) node.setAttribute(k, v);
      }
    }
    for (const ch of children) {
      if (ch == null) continue;
      node.appendChild(typeof ch === "string" ? document.createTextNode(ch) : ch);
    }
    return node;
  }

  function escapeCell(value) {
    if (value == null || value === "") return "—";
    return String(value);
  }

  function numericOrDash(value, digits) {
    if (value == null || Number.isNaN(Number(value))) return "—";
    return Number(value).toFixed(digits);
  }

  function formatTime(iso) {
    if (!iso) return "—";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso);
    return d.toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" });
  }

  function formatElapsed(sec) {
    if (sec == null || Number.isNaN(Number(sec))) return "—";
    const s = Number(sec);
    if (s < 120) return `${s.toFixed(0)} s`;
    const m = Math.floor(s / 60);
    const r = Math.round(s % 60);
    return `${m} min ${r} s`;
  }

  function passRate(summary) {
    const trials = summary?.trials;
    const passed = summary?.passed;
    if (trials == null || passed == null || trials === 0) return null;
    return (100 * passed) / trials;
  }

  function destroyCharts() {
    for (const c of state.charts) {
      try {
        c.destroy();
      } catch (_) {
        /* ignore */
      }
    }
    state.charts = [];
  }

  function chartBaseOptions(extra) {
    const opts = {
      responsive: true,
      maintainAspectRatio: false,
      plugins: { legend: { labels: { color: "#8b9cb3", boxWidth: 12 } } },
    };
    if (extra) Object.assign(opts, extra);
    return opts;
  }

  function registerChart(cfg) {
    if (typeof Chart === "undefined") return null;
    const chart = new Chart(cfg.canvas, cfg.config);
    state.charts.push(chart);
    return chart;
  }

  function programCatalog(report) {
    if (report.programs && report.programs.length) {
      return report.programs.slice().sort((a, b) => a.id.localeCompare(b.id));
    }
    const map = new Map();
    for (const r of report.rows || []) {
      if (!map.has(r.program)) {
        map.set(r.program, { id: r.program, category: r.category || "", tier: 0 });
      }
    }
    return [...map.values()].sort((a, b) => a.id.localeCompare(b.id));
  }

  function measuredKeys(report) {
    const keys = new Set();
    if (report.toolchains && report.toolchains.length) {
      for (const t of report.toolchains) {
        if (t.measured) keys.add(`${t.lang}|${t.version_id}`);
      }
    }
    for (const r of report.rows || []) {
      if (r.status === "ok" || r.status === "noisy") keys.add(`${r.lang}|${r.version}`);
    }
    return keys;
  }

  function toolchainCatalog(report) {
    if (report.toolchains && report.toolchains.length) {
      return report.toolchains.slice().sort((a, b) => {
        if (a.lang !== b.lang) return a.lang.localeCompare(b.lang);
        return (b.major_order || 0) - (a.major_order || 0);
      });
    }
    const map = new Map();
    for (const r of report.rows || []) {
      const key = `${r.lang}|${r.version}`;
      if (!map.has(key)) {
        map.set(key, {
          lang: r.lang,
          version_id: r.version,
          display_label: L.rowVersionLabel ? L.rowVersionLabel(r) : r.version,
          measured: true,
          major_order: 0,
        });
      }
    }
    return [...map.values()];
  }

  function visibleToolchains(report) {
    const catalog = toolchainCatalog(report);
    const { measuredOnly, showPendingCatalog } = state.tables;
    return catalog.filter((t) => {
      if (measuredOnly) return t.measured;
      if (showPendingCatalog) return true;
      return t.measured;
    });
  }

  function rowLookup(report) {
    const map = new Map();
    for (const r of report.rows || []) {
      map.set(`${r.program}|${r.lang}|${r.version}`, r);
    }
    return map;
  }

  function summaryCoverage(report) {
    const s = report.summary || {};
    const workloads =
      s.workloads != null
        ? s.workloads
        : new Set((report.rows || []).map((r) => r.program)).size;
    const measured =
      s.toolchains_measured != null
        ? s.toolchains_measured
        : measuredKeys(report).size;
    const planned =
      s.toolchains_planned != null
        ? s.toolchains_planned
        : toolchainCatalog(report).length;
    const cells = s.cells_run != null ? s.cells_run : (report.rows || []).length;
    return { workloads, measured, planned, cells };
  }

  function gitCommitShort(report) {
    const ref = report.build?.ref || report.summary?.git_commit;
    if (!ref) return "—";
    return ref.length > 12 ? ref.slice(0, 12) : ref;
  }

  function determinismOk(report) {
    if (report.protocol && report.protocol.determinism_ok != null) {
      return !!report.protocol.determinism_ok;
    }
    if (report.summary && report.summary.determinism_ok != null) {
      return !!report.summary.determinism_ok;
    }
    return (report.summary?.failed || 0) === 0;
  }

  function readStateFromUrl() {
    const hash = location.hash.replace(/^#/, "");
    const params = new URLSearchParams(hash);
    const v = params.get("view");
    if (v && VIEWS.includes(v)) state.view = v;
    state.tables.category = params.get("cat") || "";
    state.tables.query = params.get("q") || "";
    const langs = params.get("langs");
    state.tables.langs = new Set(langs ? langs.split(",").filter(Boolean) : []);
    state.tables.measuredOnly = params.get("measured") !== "0";
    state.tables.showPendingCatalog = params.get("pending") === "1";
    state.graphs.metric = params.get("metric") || "runtime";
    state.graphs.category = params.get("gcat") || "";
    state.graphs.showAll = params.get("allgraphs") === "1";
  }

  function writeStateToUrl() {
    const params = new URLSearchParams();
    if (state.view !== "overview") params.set("view", state.view);
    if (state.tables.category) params.set("cat", state.tables.category);
    if (state.tables.query) params.set("q", state.tables.query);
    if (state.tables.langs.size) params.set("langs", [...state.tables.langs].sort().join(","));
    if (!state.tables.measuredOnly) params.set("measured", "0");
    if (state.tables.showPendingCatalog) params.set("pending", "1");
    if (state.graphs.metric !== "runtime") params.set("metric", state.graphs.metric);
    if (state.graphs.category) params.set("gcat", state.graphs.category);
    if (state.graphs.showAll) params.set("allgraphs", "1");
    const s = params.toString();
    location.hash = s ? s : "";
  }

  function setView(name) {
    if (!VIEWS.includes(name)) return;
    state.view = name;
    document.querySelectorAll(".nav-btn").forEach((btn) => {
      const active = btn.dataset.view === name;
      btn.setAttribute("aria-current", active ? "page" : "false");
    });
    writeStateToUrl();
    render();
  }

  function metricPick(id) {
    const m = METRICS.find((x) => x.id === id) || METRICS[0];
    return m.pick;
  }

  function metricLabel(id) {
    const m = METRICS.find((x) => x.id === id);
    return m ? m.label : id;
  }

  function okRows(report) {
    return (report.rows || []).filter((r) => r.status === "ok" || r.status === "noisy");
  }

  function renderRunSummary() {
    const report = state.report;
    const s = report.summary || {};
    const cov = summaryCoverage(report);
    const rate = passRate(s);
    const det = determinismOk(report);

    const cards = [
      {
        label: "Tests",
        value: rate != null ? `${rate.toFixed(1)}% pass` : "—",
        sub: s.trials != null ? `${s.passed ?? "—"} / ${s.trials} trials` : null,
      },
      {
        label: "Coverage",
        value: `${cov.workloads}×${cov.measured}`,
        sub: cov.planned ? `of ${cov.planned} toolchains · ${cov.cells} cells` : `${cov.cells} cells`,
      },
      {
        label: "Elapsed",
        value: formatElapsed(s.elapsed_sec),
        sub: null,
      },
      {
        label: "Started",
        value: formatTime(s.run_started_at),
        sub: s.run_finished_at ? `Finished ${formatTime(s.run_finished_at)}` : null,
      },
      {
        label: "Profile",
        value: escapeCell(report.profile),
        sub: `Manifest ${escapeCell(report.manifest_id)}`,
      },
      {
        label: "Git",
        value: gitCommitShort(report),
        sub: report.build?.branch ? `Branch ${report.build.branch}` : null,
      },
      {
        label: "Determinism",
        value: det ? "OK" : "Issues",
        sub: null,
        badge: det ? "ok" : "fail",
      },
    ];

    const wrap = el("section", { className: "run-summary", "aria-label": "Run summary" });
    for (const c of cards) {
      const card = el("div", { className: "summary-card" });
      card.appendChild(el("p", { className: "label", text: c.label }));
      const val = el("p", { className: "value", text: c.value });
      if (c.badge) {
        val.appendChild(document.createTextNode(" "));
        val.appendChild(el("span", { className: `badge ${c.badge}`, text: c.badge === "ok" ? "verified" : "check logs" }));
      }
      card.appendChild(val);
      if (c.sub) card.appendChild(el("p", { className: "sub", text: c.sub }));
      wrap.appendChild(card);
    }

    const host = report.host;
    const redacted = report.redaction?.host;
    if (host || redacted) {
      const hostPanel = el("section", { className: "panel" }, el("h2", { text: "Machine & protocol" }));
      const grid = el("div", { className: "host-cards" });
      if (redacted && !host) {
        grid.appendChild(
          el("div", { className: "summary-card" }, el("p", { className: "label", text: "Host" }), el("p", { className: "value", text: "Redacted" })),
        );
      } else if (host) {
        const hostFields = [
          ["CPU", host.cpu_model],
          ["Cores", host.cpu_cores != null ? String(host.cpu_cores) : null],
          ["RAM", host.ram_gib != null ? `${host.ram_gib} GiB` : null],
          ["OS", host.os],
          ["Container CPUs", host.container_cpus != null ? String(host.container_cpus) : null],
          ["Container memory", host.container_memory_gib != null ? `${host.container_memory_gib} GiB` : null],
        ];
        for (const [label, value] of hostFields) {
          if (value == null) continue;
          grid.appendChild(
            el(
              "div",
              { className: "summary-card" },
              el("p", { className: "label", text: label }),
              el("p", { className: "value", text: value }),
            ),
          );
        }
      }
      const prot = report.protocol;
      if (prot) {
        const protBits = [
          prot.samples_per_trial != null ? `${prot.samples_per_trial} samples/trial` : null,
          prot.trials != null ? `${prot.trials} trials` : null,
          prot.rounds != null ? `${prot.rounds} rounds` : null,
          prot.warmup_rounds != null ? `${prot.warmup_rounds} warmup` : null,
          prot.interleave != null ? (prot.interleave ? "interleaved" : "sequential") : null,
          prot.driver ? `driver ${prot.driver}` : null,
        ].filter(Boolean);
        grid.appendChild(
          el(
            "div",
            { className: "summary-card" },
            el("p", { className: "label", text: "Protocol" }),
            el("p", { className: "value", text: protBits.length ? protBits.join(" · ") : "—" }),
          ),
        );
      }
      hostPanel.appendChild(grid);
      return [wrap, hostPanel];
    }
    return [wrap];
  }

  function computeLangWins(report) {
    const byProg = new Map();
    for (const r of okRows(report)) {
      const rt = L.runtimeMs ? L.runtimeMs(r) : r.median_wall_ms;
      if (rt == null) continue;
      const cur = byProg.get(r.program);
      if (!cur || rt < cur.rt) byProg.set(r.program, { lang: r.lang, rt });
    }
    const wins = new Map();
    for (const { lang } of byProg.values()) {
      wins.set(lang, (wins.get(lang) || 0) + 1);
    }
    return [...wins.entries()].sort((a, b) => b[1] - a[1]);
  }

  function renderKpiWinners(report) {
    const wins = computeLangWins(report);
    if (!wins.length) return null;
    const grid = el("div", { className: "kpi-grid" });
    for (const [lang, count] of wins.slice(0, 6)) {
      const color = L.langColor ? L.langColor(lang) : "#94a3b8";
      const card = el("div", { className: "kpi-card" });
      card.style.borderLeftColor = color;
      card.appendChild(el("p", { className: "label muted", text: "Fastest runtime" }));
      card.appendChild(
        el("p", { className: "value" }, el("span", { className: "winner-lang", text: lang, style: `color:${color}` }), ` · ${count} programs`),
      );
      grid.appendChild(card);
    }
    return el("section", { className: "panel" }, el("h2", { text: "KPI winners" }), el("p", { className: "muted", text: "Programs where this language had the lowest warm runtime (Java uses warm_wall_ms)." }), grid);
  }

  function renderDonuts(report) {
    const s = report.summary || {};
    const canvasStatus = el("canvas", { id: "donut-status" });
    const canvasTc = el("canvas", { id: "donut-tc" });
    const section = el(
      "section",
      { className: "panel" },
      el("h2", { text: "At a glance" }),
      el("div", { className: "chart-row" }, el("div", {}, el("h3", { text: "Trial outcomes" }), el("div", { className: "chart-box sm" }, canvasStatus)), el("div", {}, el("h3", { text: "Toolchain coverage" }), el("div", { className: "chart-box sm" }, canvasTc))),
    );

    const failed = s.failed ?? 0;
    const noisy = s.noisy ?? 0;
    const passedOk = Math.max(0, (s.passed ?? 0) - noisy);

    registerChart({
      canvas: canvasStatus,
      config: {
        type: "doughnut",
        data: {
          labels: ["Passed", "Noisy", "Failed"],
          datasets: [
            {
              data: [passedOk, noisy, failed],
              backgroundColor: ["#4ade80", "#facc15", "#f87171"],
              borderWidth: 0,
            },
          ],
        },
        options: chartBaseOptions({ plugins: { legend: { position: "bottom" } } }),
      },
    });

    const catalog = toolchainCatalog(report);
    let measured = catalog.filter((t) => t.measured).length;
    let pending = catalog.filter((t) => !t.measured).length;
    if (!catalog.length) {
      measured = measuredKeys(report).size;
      pending = 0;
    }
    registerChart({
      canvas: canvasTc,
      config: {
        type: "doughnut",
        data: {
          labels: ["Measured", "Pending"],
          datasets: [
            {
              data: [measured, pending],
              backgroundColor: ["#38bdf8", "#2a3849"],
              borderWidth: 0,
            },
          ],
        },
        options: chartBaseOptions({ plugins: { legend: { position: "bottom" } } }),
      },
    });

    return section;
  }

  function renderMultiAspectBars(report) {
    const canvas = el("canvas", { id: "chart-lang-bars" });
    const section = el(
      "section",
      { className: "panel" },
      el("h2", { text: "Language comparison" }),
      el("p", { className: "muted", text: "Geometric mean of per-program warm runtime, build time, and artifact size (lower is better for each; normalized per metric)." }),
      el("div", { className: "chart-box" }, canvas),
    );

    const langs = [...new Set(okRows(report).map((r) => r.lang))].sort();
    if (!langs.length) return section;

    const aspects = [
      { key: "runtime", label: "Runtime", pick: (r) => L.runtimeMs && L.runtimeMs(r) },
      { key: "build", label: "Build", pick: (r) => r.build_dev_ms },
      { key: "artifact", label: "Artifact KiB", pick: (r) => r.artifact_dev_kb },
    ];

    const datasets = aspects.map((asp) => {
      const geoByLang = langs.map((lang) => {
        const vals = okRows(report)
          .filter((r) => r.lang === lang)
          .map((r) => asp.pick(r))
          .filter((v) => v != null && v > 0);
        if (!vals.length) return null;
        const logSum = vals.reduce((a, v) => a + Math.log(v), 0);
        return Math.exp(logSum / vals.length);
      });
      const max = Math.max(...geoByLang.filter((v) => v != null));
      return {
        label: asp.label,
        data: geoByLang.map((v) => (v == null || !max ? null : (100 * v) / max)),
        backgroundColor: asp.key === "runtime" ? "rgba(56, 189, 248, 0.65)" : asp.key === "build" ? "rgba(251, 146, 60, 0.65)" : "rgba(129, 140, 248, 0.65)",
        borderRadius: 4,
      };
    });

    registerChart({
      canvas,
      config: {
        type: "bar",
        data: { labels: langs, datasets },
        options: chartBaseOptions({
          scales: {
            y: { beginAtZero: true, title: { display: true, text: "Relative (100 = worst in set)" } },
          },
        }),
      },
    });

    return section;
  }

  function renderKeyDifferences(report) {
    const cmp = report.comparison_to_main;
    if (!cmp || report.build?.is_main) return null;
    const rows = (cmp.rows || []).filter((r) => r.change && r.change !== "unchanged").slice(0, 24);
    if (!rows.length) {
      return el(
        "section",
        { className: "panel" },
        el("h2", { text: "Key differences vs main" }),
        el("p", { className: "muted", text: "No material differences vs main baseline." }),
      );
    }
    const grid = el("div", { className: "diff-cards" });
    for (const r of rows) {
      const delta = r.delta_pct != null ? `${r.delta_pct > 0 ? "+" : ""}${numericOrDash(r.delta_pct, 1)}%` : "—";
      const color = L.langColor ? L.langColor(r.lang) : "#94a3b8";
      grid.appendChild(
        el(
          "div",
          { className: "diff-card" },
          el("p", { text: `${r.lang} · ${r.program}` }),
          el("p", { className: "delta", text: `${r.change}: ${delta}`, style: `color:${color}` }),
          el("p", { className: "muted", text: `Main ${numericOrDash(r.main_median_wall_ms, 1)} ms → branch ${numericOrDash(r.branch_median_wall_ms, 1)} ms` }),
        ),
      );
    }
    return el(
      "section",
      { className: "panel" },
      el("h2", { text: "Key differences vs main" }),
      el("p", { className: "muted", text: `Baseline ${cmp.baseline_manifest_id || "main"} · ${cmp.faster ?? 0} faster, ${cmp.slower ?? 0} slower.` }),
      grid,
    );
  }

  function renderOverview(main) {
    for (const part of renderRunSummary()) main.appendChild(part);
    const report = state.report;
    const kpi = renderKpiWinners(report);
    if (kpi) main.appendChild(kpi);
    main.appendChild(renderDonuts(report));
    main.appendChild(renderMultiAspectBars(report));
    const diff = renderKeyDifferences(report);
    if (diff) main.appendChild(diff);
  }

  function tableFilterControls() {
    const report = state.report;
    const programs = programCatalog(report);
    const categories = [...new Set(programs.map((p) => p.category).filter(Boolean))].sort();
    const langs = [...new Set((report.rows || []).map((r) => r.lang).filter(Boolean))].sort();

    const catSel = el("select", { id: "tbl-cat" });
    catSel.appendChild(el("option", { value: "", text: "All categories" }));
    for (const c of categories) {
      const opt = el("option", { value: c, text: L.categoryLabel ? L.categoryLabel(c) : c });
      if (c === state.tables.category) opt.selected = true;
      catSel.appendChild(opt);
    }
    catSel.addEventListener("change", () => {
      state.tables.category = catSel.value;
      writeStateToUrl();
      render();
    });

    const search = el("input", { type: "search", id: "tbl-q", placeholder: "Program…", value: state.tables.query });
    search.addEventListener("input", () => {
      state.tables.query = search.value;
      writeStateToUrl();
      render();
    });

    const pills = el("div", { className: "lang-pills" });
    pills.appendChild(el("span", { className: "muted", text: "Languages:" }));
    for (const lang of langs) {
      const pressed = state.tables.langs.size === 0 || state.tables.langs.has(lang);
      const btn = el("button", {
        type: "button",
        className: "pill",
        text: lang,
        "aria-pressed": state.tables.langs.has(lang) || state.tables.langs.size === 0 ? "true" : "false",
        style: `color:${L.langColor ? L.langColor(lang) : ""}`,
      });
      btn.addEventListener("click", () => {
        if (state.tables.langs.size === 0) {
          const all = new Set(langs);
          all.delete(lang);
          state.tables.langs = all;
        } else if (state.tables.langs.has(lang)) {
          state.tables.langs.delete(lang);
          if (state.tables.langs.size === 0) state.tables.langs = new Set();
        } else {
          state.tables.langs.add(lang);
          if (state.tables.langs.size === langs.length) state.tables.langs = new Set();
        }
        writeStateToUrl();
        render();
      });
      if (!pressed && state.tables.langs.size > 0) btn.setAttribute("aria-pressed", "false");
      pills.appendChild(btn);
    }

    const toggles = el("div", { className: "toggle-row" });
    const measLbl = el("label", {});
    const measCb = el("input", { type: "checkbox" });
    measCb.checked = state.tables.measuredOnly;
    measCb.addEventListener("change", () => {
      state.tables.measuredOnly = measCb.checked;
      writeStateToUrl();
      render();
    });
    measLbl.append(measCb, document.createTextNode(" Measured toolchains only"));
    const pendLbl = el("label", {});
    const pendCb = el("input", { type: "checkbox" });
    pendCb.checked = state.tables.showPendingCatalog;
    pendCb.disabled = !report.toolchains?.length;
    pendCb.addEventListener("change", () => {
      state.tables.showPendingCatalog = pendCb.checked;
      if (pendCb.checked) state.tables.measuredOnly = false;
      writeStateToUrl();
      render();
    });
    pendLbl.append(pendCb, document.createTextNode(" Include pending catalog toolchains"));
    toggles.append(measLbl, pendLbl);

    return el(
      "div",
      { className: "filter-bar" },
      el("label", {}, "Category", catSel),
      el("label", {}, "Search", search),
      pills,
      toggles,
    );
  }

  function langVisible(lang) {
    if (state.tables.langs.size === 0) return true;
    return state.tables.langs.has(lang);
  }

  function renderTables(main) {
    const report = state.report;
    main.appendChild(tableFilterControls());

    const programs = programCatalog(report).filter((p) => {
      if (state.tables.category && p.category !== state.tables.category) return false;
      if (state.tables.query && !p.id.toLowerCase().includes(state.tables.query.toLowerCase())) return false;
      return true;
    });

    const toolchains = visibleToolchains(report).filter((t) => langVisible(t.lang));
    const lookup = rowLookup(report);

    const table = el("table");
    const headers = [
      "Program",
      "Category",
      "Lang",
      "Toolchain",
      "Status",
      "Warm (ms)",
      "Median (ms)",
      "P95 (ms)",
      "Startup (ms)",
      "Build (ms)",
      "Artifact (KiB)",
      "User (ms)",
      "CPU %",
      "Δ%",
    ];
    table.appendChild(
      el("thead", {}, el("tr", {}, ...headers.map((h) => el("th", { text: h, scope: "col" })))),
    );
    const tbody = el("tbody");

    for (const p of programs) {
      for (const tc of toolchains) {
        const r = lookup.get(`${p.id}|${tc.lang}|${tc.version_id}`);
        const pending = !r && !tc.measured;
        const failed = !r && tc.measured;
        let statusClass = "status-pending";
        let status = "pending";
        if (r) {
          status = r.status;
          if (r.status === "ok") statusClass = "status-ok";
          else if (r.status === "noisy") statusClass = "status-noisy";
          else statusClass = "status-failed";
        } else if (failed) {
          status = "missing";
          statusClass = "status-failed";
        }
        const label = tc.display_label || (L.majorDisplayLabel ? L.majorDisplayLabel(tc.lang, tc.version_id) : tc.version_id);
        tbody.appendChild(
          el(
            "tr",
            {},
            el("td", { text: p.id }),
            el("td", { text: L.categoryLabel ? L.categoryLabel(p.category || r?.category) : escapeCell(p.category) }),
            el("td", { text: tc.lang }),
            el("td", { text: label }),
            el("td", { className: statusClass, text: status }),
            el("td", { text: r ? numericOrDash(r.warm_wall_ms ?? L.runtimeMs?.(r), 2) : "—" }),
            el("td", { text: r ? numericOrDash(r.median_wall_ms, 2) : "—" }),
            el("td", { text: r ? numericOrDash(r.p95_wall_ms, 2) : "—" }),
            el("td", { text: r ? numericOrDash(r.startup_ms, 2) : "—" }),
            el("td", { text: r ? numericOrDash(r.build_dev_ms, 2) : "—" }),
            el("td", { text: r ? numericOrDash(r.artifact_dev_kb, 1) : "—" }),
            el("td", { text: r ? numericOrDash(r.median_user_ms, 2) : "—" }),
            el("td", { text: r ? numericOrDash(r.cpu_pct, 1) : "—" }),
            el("td", { text: r && r.delta_pct != null ? numericOrDash(r.delta_pct, 1) : "—" }),
          ),
        );
      }
    }
    table.appendChild(tbody);
    main.appendChild(
      el("section", { className: "panel" }, el("h2", { text: "Full results" }), el("div", { className: "table-wrap" }, table)),
    );
  }

  function graphControls() {
    const programs = programCatalog(state.report);
    const categories = [...new Set(programs.map((p) => p.category).filter(Boolean))].sort();

    const metricSel = el("select", { id: "g-metric" });
    for (const m of METRICS) {
      const opt = el("option", { value: m.id, text: m.label });
      if (m.id === state.graphs.metric) opt.selected = true;
      metricSel.appendChild(opt);
    }
    metricSel.addEventListener("change", () => {
      state.graphs.metric = metricSel.value;
      writeStateToUrl();
      render();
    });

    const catSel = el("select", { id: "g-cat" });
    catSel.appendChild(el("option", { value: "", text: "All categories" }));
    for (const c of categories) {
      const opt = el("option", { value: c, text: L.categoryLabel ? L.categoryLabel(c) : c });
      if (c === state.graphs.category) opt.selected = true;
      catSel.appendChild(opt);
    }
    catSel.addEventListener("change", () => {
      state.graphs.category = catSel.value;
      writeStateToUrl();
      render();
    });

    const allLbl = el("label", {});
    const allCb = el("input", { type: "checkbox" });
    allCb.checked = state.graphs.showAll;
    allCb.addEventListener("change", () => {
      state.graphs.showAll = allCb.checked;
      writeStateToUrl();
      render();
    });
    allLbl.append(allCb, document.createTextNode(" Show all program graphs"));

    return el("div", { className: "filter-bar" }, el("label", {}, "Metric", metricSel), el("label", {}, "Category", catSel), allLbl);
  }

  function renderOneProgramGraph(programId, pick, container) {
    const report = state.report;
    const rows = okRows(report).filter((r) => r.program === programId);
    const labels = rows.map((r) => (L.rowVersionLabel ? L.rowVersionLabel(r) : `${r.lang} ${r.version}`));
    const data = rows.map((r) => pick(r));
    const colors = rows.map((r) => (L.langColor ? L.langColor(r.lang) : "#94a3b8"));
    const canvas = el("canvas", {});
    container.appendChild(canvas);
    registerChart({
      canvas,
      config: {
        type: "bar",
        data: {
          labels,
          datasets: [{ data, backgroundColor: colors, borderRadius: 4 }],
        },
        options: chartBaseOptions({
          plugins: { legend: { display: false } },
          scales: { y: { beginAtZero: true } },
        }),
      },
    });
  }

  function renderGraphs(main) {
    main.appendChild(graphControls());
    const report = state.report;
    const pick = metricPick(state.graphs.metric);
    let programs = programCatalog(report);
    if (state.graphs.category) {
      programs = programs.filter((p) => p.category === state.graphs.category);
    }

    if (state.graphs.showAll) {
      const grid = el("div", { className: "graph-grid" });
      for (const p of programs) {
        const cell = el("div", { className: "graph-cell" });
        cell.appendChild(el("h4", { text: `${p.id} (${L.categoryLabel ? L.categoryLabel(p.category) : p.category})` }));
        const box = el("div", { className: "chart-box" });
        cell.appendChild(box);
        renderOneProgramGraph(p.id, pick, box);
        grid.appendChild(cell);
      }
      main.appendChild(el("section", { className: "panel" }, el("h2", { text: metricLabel(state.graphs.metric) }), grid));
      return;
    }

    if (!programs.length) {
      main.appendChild(el("section", { className: "panel" }, el("p", { className: "muted", text: "No programs match the category filter." })));
      return;
    }
    const p = programs[0];
    const canvas = el("canvas", { id: "graph-primary" });
    const box = el("div", { className: "chart-box" });
    box.appendChild(canvas);
    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: `${metricLabel(state.graphs.metric)} — ${p.id}` }),
        el("p", { className: "muted", text: "Enable “Show all program graphs” for the full grid, or narrow by category." }),
        box,
      ),
    );
    registerChart({
      canvas,
      config: {
        type: "bar",
        data: {
          labels: okRows(report)
            .filter((r) => r.program === p.id)
            .map((r) => (L.rowVersionLabel ? L.rowVersionLabel(r) : `${r.lang} ${r.version}`)),
          datasets: [
            {
              data: okRows(report)
                .filter((r) => r.program === p.id)
                .map((r) => pick(r)),
              backgroundColor: okRows(report)
                .filter((r) => r.program === p.id)
                .map((r) => (L.langColor ? L.langColor(r.lang) : "#94a3b8")),
              borderRadius: 4,
            },
          ],
        },
        options: chartBaseOptions({
          plugins: { legend: { display: false } },
          scales: { y: { beginAtZero: true } },
        }),
      },
    });
  }

  function renderTrends(main) {
    const report = state.report;
    const catalog = toolchainCatalog(report).filter((t) => t.measured);
    const langs = [...new Set(catalog.map((t) => t.lang))].sort();

    for (const lang of langs) {
      const versions = catalog
        .filter((t) => t.lang === lang)
        .sort((a, b) => (b.major_order || 0) - (a.major_order || 0));
      if (versions.length < 2) continue;
      const canvas = el("canvas", {});
      const pick = L.runtimeMs || ((r) => r.median_wall_ms);
      const labels = versions.map((v) => v.display_label || v.version_id);
      const data = versions.map((v) => {
        const rows = okRows(report).filter((r) => r.lang === lang && r.version === v.version_id);
        const vals = rows.map((r) => pick(r)).filter((x) => x != null);
        if (!vals.length) return null;
        vals.sort((a, b) => a - b);
        return vals[Math.floor(vals.length / 2)];
      });
      const panel = el("section", { className: "panel" });
      panel.appendChild(el("h2", { text: `${lang} version trend (median warm runtime)` }));
      const box = el("div", { className: "chart-box" });
      box.appendChild(canvas);
      panel.appendChild(box);
      main.appendChild(panel);
      registerChart({
        canvas,
        config: {
          type: "line",
          data: {
            labels,
            datasets: [
              {
                label: "Median runtime ms",
                data,
                borderColor: L.langColor ? L.langColor(lang) : "#38bdf8",
                backgroundColor: "transparent",
                tension: 0.25,
                spanGaps: false,
              },
            ],
          },
          options: chartBaseOptions({
            plugins: { legend: { display: false } },
            scales: { y: { beginAtZero: true, title: { display: true, text: "ms" } } },
          }),
        },
      });
    }

    if (!main.children.length) {
      main.appendChild(
        el("section", { className: "panel" }, el("h2", { text: "Version trends" }), el("p", { className: "muted", text: "Need multiple measured toolchain versions per language in the catalog." })),
      );
    }
  }

  function renderMatrix(main) {
    const report = state.report;
    const programs = programCatalog(report);
    const toolchains = visibleToolchains(report);
    const pick = L.runtimeMs || ((r) => r.median_wall_ms);
    const lookup = rowLookup(report);
    let max = 0;

    const table = el("table");
    const headRow = el("tr", {}, el("th", { text: "Program", scope: "col" }));
    for (const tc of toolchains) {
      headRow.appendChild(el("th", { text: tc.display_label || tc.version_id, scope: "col" }));
    }
    table.appendChild(el("thead", {}, headRow));
    const tbody = el("tbody");

    for (const p of programs) {
      const tr = el("tr", {}, el("th", { text: p.id, scope: "row" }));
      for (const tc of toolchains) {
        const r = lookup.get(`${p.id}|${tc.lang}|${tc.version_id}`);
        const v = r ? pick(r) : null;
        if (v != null && v > max) max = v;
        const td = el("td", { text: v == null ? (tc.measured ? "—" : "pending") : numericOrDash(v, 1) });
        if (v != null && max > 0) {
          const pct = 1 - v / max;
          td.style.background = `color-mix(in srgb, ${L.langColor ? L.langColor(tc.lang) : "#38bdf8"} ${Math.round(pct * 40)}%, transparent)`;
        }
        tr.appendChild(td);
      }
      tbody.appendChild(tr);
    }
    table.appendChild(tbody);
    main.appendChild(tableFilterControls());
    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: "Program × toolchain matrix" }),
        el("p", { className: "muted", text: "Warm runtime ms (Java subtracts hello-startup JVM tax). Toggle pending catalog to see unmeasured toolchains." }),
        el("div", { className: "table-wrap" }, table),
      ),
    );
  }

  function renderTradeoffs(main) {
    const canvas = el("canvas", { id: "chart-trade" });
    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: "Runtime vs build time" }),
        el("p", { className: "muted", text: "Each point is one measured cell: warm runtime (x) vs dev build time (y). Lower-left is better." }),
        el("div", { className: "chart-box" }, canvas),
      ),
    );

    const points = okRows(state.report)
      .map((r) => ({
        x: L.runtimeMs ? L.runtimeMs(r) : r.median_wall_ms,
        y: r.build_dev_ms,
        label: `${r.lang}/${r.program}`,
        lang: r.lang,
      }))
      .filter((p) => p.x != null && p.y != null);

    const byLang = {};
    for (const p of points) {
      if (!byLang[p.lang]) byLang[p.lang] = [];
      byLang[p.lang].push(p);
    }
    const datasets = Object.entries(byLang).map(([lang, data]) => ({
      label: lang,
      data,
      backgroundColor: L.langColor ? L.langColor(lang) : "#94a3b8",
    }));

    registerChart({
      canvas,
      config: {
        type: "scatter",
        data: { datasets },
        options: chartBaseOptions({
          plugins: {
            tooltip: {
              callbacks: {
                label(ctx) {
                  const p = ctx.raw;
                  return p.label ? `${p.label}: ${p.x.toFixed(1)} ms run, ${p.y.toFixed(1)} ms build` : "";
                },
              },
            },
          },
          scales: {
            x: { title: { display: true, text: "Warm runtime (ms)" } },
            y: { title: { display: true, text: "Dev build (ms)" } },
          },
        }),
      },
    });
  }

  function renderHealth(main) {
    const s = state.report.summary || {};
    const dl = el("dl", { className: "kv" });
    const entries = [
      ["Trials", s.trials],
      ["Passed", s.passed],
      ["Failed", s.failed],
      ["Noisy", s.noisy],
      ["Control drift", s.control_drift_ratio != null ? Number(s.control_drift_ratio).toFixed(4) : null],
      ["Determinism", determinismOk(state.report) ? "OK" : "Failed"],
      ["Cells run", s.cells_run],
    ];
    for (const [k, v] of entries) {
      dl.appendChild(el("dt", { text: k }));
      dl.appendChild(el("dd", { text: escapeCell(v) }));
    }
    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: "Runner health" }),
        dl,
        el("p", { className: "hint", text: "Deferrals, cache hits, and reservation metrics live in worker manifests when enabled." }),
      ),
    );
  }

  function renderMethodology(main) {
    const report = state.report;
    const prot = report.protocol || {};
    const red = report.redaction || {};
    const cov = summaryCoverage(report);

    const prose = el("div", { className: "prose" });
    prose.appendChild(
      el("p", {
        text: "This report compares the same workloads implemented in multiple languages, using pinned toolchain versions and deterministic output verification.",
      }),
    );
    const ul = el("ul");
    ul.appendChild(el("li", { text: `Profile “${report.profile}” controls samples per trial, trial count, rounds, and interleaving.` }));
    if (prot.samples_per_trial != null) {
      ul.appendChild(
        el("li", {
          text: `Sampling: ${prot.samples_per_trial} samples/trial, ${prot.trials ?? "—"} trials, ${prot.rounds ?? "—"} rounds, warmup ${prot.warmup_rounds ?? "—"}.`,
        }),
      );
    }
    ul.appendChild(
      el("li", {
        text: `Matrix coverage this run: ${cov.workloads} workloads × ${cov.measured} measured toolchains (${cov.planned} planned in catalog).`,
      }),
    );
    ul.appendChild(
      el("li", {
        text: "Java comparisons use warm_wall_ms: median wall time minus the JVM startup tax measured on 01-hello-startup for that Java version.",
      }),
    );
    if (red.host || red.paths) {
      ul.appendChild(el("li", { text: `Published redaction: host=${!!red.host}, paths=${!!red.paths}.` }));
    }
    prose.appendChild(ul);

    main.appendChild(el("section", { className: "panel" }, el("h2", { text: "Methodology" }), prose));
  }

  function render() {
    const main = document.getElementById("main");
    if (!main || !state.report) return;
    destroyCharts();
    main.replaceChildren();
    if (state.view === "overview") renderOverview(main);
    else if (state.view === "tables") renderTables(main);
    else if (state.view === "graphs") renderGraphs(main);
    else if (state.view === "trends") renderTrends(main);
    else if (state.view === "matrix") renderMatrix(main);
    else if (state.view === "tradeoffs") renderTradeoffs(main);
    else if (state.view === "health") renderHealth(main);
    else if (state.view === "methodology") renderMethodology(main);
  }

  function updateSubtitle() {
    const sub = document.getElementById("subtitle");
    if (!sub || !state.report) return;
    const s = state.report.summary || {};
    const bits = [
      `Manifest ${state.report.manifest_id}`,
      `profile ${state.report.profile}`,
      s.run_started_at ? formatTime(s.run_started_at) : state.report.generated_at,
    ];
    sub.textContent = bits.join(" · ");
  }

  async function boot() {
    readStateFromUrl();
    document.querySelectorAll(".nav-btn").forEach((btn) => {
      btn.addEventListener("click", () => setView(btn.dataset.view));
    });

    window.addEventListener("hashchange", () => {
      readStateFromUrl();
      document.querySelectorAll(".nav-btn").forEach((btn) => {
        btn.setAttribute("aria-current", btn.dataset.view === state.view ? "page" : "false");
      });
      render();
    });

    document.addEventListener("keydown", (ev) => {
      if (ev.altKey || ev.ctrlKey || ev.metaKey) return;
      const idx = VIEWS.indexOf(state.view);
      if (ev.key === "ArrowRight" || ev.key === "]") {
        setView(VIEWS[(idx + 1) % VIEWS.length]);
        ev.preventDefault();
      } else if (ev.key === "ArrowLeft" || ev.key === "[") {
        setView(VIEWS[(idx + VIEWS.length - 1) % VIEWS.length]);
        ev.preventDefault();
      }
    });

    try {
      const res = await fetch("data/report.json", { cache: "no-store" });
      if (!res.ok) throw new Error(`Failed to load report (${res.status})`);
      state.report = await res.json();
      updateSubtitle();
      document.querySelectorAll(".nav-btn").forEach((btn) => {
        btn.setAttribute("aria-current", btn.dataset.view === state.view ? "page" : "false");
      });
      render();
    } catch (err) {
      const sub = document.getElementById("subtitle");
      if (sub) sub.textContent = err.message;
    }
  }

  boot();
})();