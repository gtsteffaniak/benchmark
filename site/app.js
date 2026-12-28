(function () {
  "use strict";

  const L = typeof BenchmarkLabels !== "undefined" ? BenchmarkLabels : {};
  const BI = typeof BenchmarkInsights !== "undefined" ? BenchmarkInsights : {};

  const languageName = (lang) => ({ cpp: "C++", go: "Go", rust: "Rust", java: "Java", python: "Python" })[lang] || lang;

  const VIEWS = ["overview", "tables", "graphs", "versions", "trends"];

  const METRICS = [
    { id: "runtime", label: "Median run time (ms)", pick: L.runtimeMs },
    { id: "p95_wall_ms", label: "Elapsed time, P95 (ms)", pick: (r) => r.p95_wall_ms },
    { id: "startup_ms", label: "Startup check (ms)", pick: L.runtimeMs },
    { id: "build_dev_ms", label: "Build time (ms)", pick: (r) => r.lang === "python" ? null : r.build_dev_ms },
    { id: "artifact_dev_kb", label: "Artifact (KiB)", pick: (r) => r.artifact_dev_kb },
    { id: "median_cpu_ms", label: "Total CPU time (ms)", pick: L.cpuMs },
    { id: "cpu_pct", label: "CPU %", pick: (r) => r.cpu_pct },
  ];

  const state = {
    report: null,
    view: "overview",
    tables: {
      category: "",
      query: "",
      langs: new Set(),
      langsTouched: false,
      sortKey: "program",
      sortDir: 1,
    },
    graphs: {
      metric: "runtime",
      category: "",
      showAll: true,
      sortAsc: true,
    },
    versions: {},
    versionCompareLang: "go",
    trendsLang: "go",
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
    const n = Number(value);
    return n && Math.abs(n) < 10 ** -digits ? n.toPrecision(2) : n.toFixed(digits);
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

  if (typeof Chart !== "undefined") {
    const theme = getComputedStyle(document.documentElement);
    Chart.defaults.color = theme.getPropertyValue("--muted").trim();
    Chart.defaults.borderColor = theme.getPropertyValue("--border").trim();
    Chart.defaults.font.family = theme.fontFamily;
    Chart.defaults.datasets.bar.maxBarThickness = 56;
  }

  function chartBaseOptions(extra) {
    const opts = {
      responsive: true,
      maintainAspectRatio: false,
      plugins: { legend: { labels: { boxWidth: 12 } } },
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

  function programTitleEl(p) {
    const w = BI.programWeight ? BI.programWeight(p) : 1;
    if (w <= 1) return el("span", { text: p.id });
    return el(
      "span",
      { className: "program-title" },
      el("span", { text: p.id }),
      el("span", {
        className: "weight-badge",
        text: `${w}× weight`,
        title: "Counts twice in weighted overall averages, geometric means, and win totals.",
      }),
    );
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

  function measuredToolchains(report) {
    return toolchainCatalog(report).filter((t) => t.measured);
  }

  function visibleToolchains(report) {
    return measuredToolchains(report).filter((t) => {
      if (!langVisible(t.lang)) return false;
      if (!Object.prototype.hasOwnProperty.call(state.versions, t.lang)) return true;
      const sel = state.versions[t.lang];
      return sel && sel.has(t.version_id);
    });
  }

  function styledSelect(props, options, onChange) {
    const sel = el("select", { className: "field-select", ...props });
    for (const o of options) {
      const opt = el("option", { value: o.value, text: o.label });
      if (o.selected) opt.selected = true;
      sel.appendChild(opt);
    }
    sel.addEventListener("change", () => onChange(sel.value));
    return sel;
  }

  function toggleSwitch(label, checked, onChange) {
    const wrap = el("label", { className: "fb-switch" });
    const input = el("input", { type: "checkbox", role: "switch" });
    input.checked = checked;
    input.addEventListener("change", () => onChange(input.checked));
    const track = el("span", { className: "fb-switch-track", "aria-hidden": "true" });
    wrap.append(input, track, el("span", { className: "fb-switch-label", text: label }));
    return wrap;
  }

  function sortBarSeries(labels, data, colors, ascending) {
    const triples = labels.map((l, i) => ({ l, d: data[i], c: colors?.[i] }));
    triples.sort((a, b) => {
      const av = a.d == null || Number.isNaN(a.d) ? Infinity : a.d;
      const bv = b.d == null || Number.isNaN(b.d) ? Infinity : b.d;
      return ascending ? av - bv : bv - av;
    });
    return {
      labels: triples.map((t) => t.l),
      data: triples.map((t) => t.d),
      colors: triples.map((t) => t.c),
    };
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
    const cells = s.cells_run != null ? s.cells_run : (report.rows || []).length;
    return { workloads, measured, cells };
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
    state.view = VIEWS.includes(v) ? v : "overview";
    state.tables.category = params.get("cat") || "";
    state.tables.query = params.get("q") || "";
    state.tables.langsTouched = false;
    state.tables.langs.clear();
    state.versions = {};
    const langs = params.get("langs");
    if (langs !== null) {
      state.tables.langs = new Set(langs.split(",").filter(Boolean));
      state.tables.langsTouched = true;
    }
    const metric = params.get("metric");
    state.graphs.metric = METRICS.some((m) => m.id === metric) ? metric : "runtime";
    state.graphs.category = params.get("gcat") || "";
    state.graphs.showAll = params.get("allgraphs") !== "0";
    state.graphs.sortAsc = params.get("gsort") !== "desc";
    state.versionCompareLang = params.get("vclang") || "go";
    state.trendsLang = params.get("tlang") || "go";
    state.tables.sortKey = params.get("sort") || state.tables.sortKey;
    state.tables.sortDir = params.get("dir") === "desc" ? -1 : 1;
    if (state.report && BI.parseVersionSelection) {
      const vers = params.get("vers");
      if (vers) {
        const parsed = BI.parseVersionSelection(vers);
        for (const [lang, set] of Object.entries(parsed)) {
          state.versions[lang] = set;
        }
      }
    }
  }

  function writeStateToUrl() {
    const params = new URLSearchParams();
    if (state.view !== "overview") params.set("view", state.view);
    if (state.tables.category) params.set("cat", state.tables.category);
    if (state.tables.query) params.set("q", state.tables.query);
    if (state.report && !langSetIsAllSelected(state.report)) {
      params.set("langs", [...state.tables.langs].sort().join(","));
    }
    if (state.graphs.metric !== "runtime") params.set("metric", state.graphs.metric);
    if (state.graphs.category) params.set("gcat", state.graphs.category);
    if (!state.graphs.showAll) params.set("allgraphs", "0");
    if (!state.graphs.sortAsc) params.set("gsort", "desc");
    if (state.versionCompareLang && state.versionCompareLang !== "go") params.set("vclang", state.versionCompareLang);
    if (state.trendsLang && state.trendsLang !== "go") params.set("tlang", state.trendsLang);
    if (state.tables.sortKey && state.tables.sortKey !== "program") params.set("sort", state.tables.sortKey);
    if (state.tables.sortDir < 0) params.set("dir", "desc");
    if (state.report && BI.serializeVersionSelection) {
      const ser = BI.serializeVersionSelection(state.versions, state.report);
      if (ser) params.set("vers", ser);
    }
    const s = params.toString();
    if (document.activeElement?.id === "tbl-q") {
      history.replaceState(null, "", s ? `#${s}` : location.pathname + location.search);
    } else {
      history.pushState(null, "", s ? `#${s}` : location.pathname + location.search);
    }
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

  function catalogMap(report) {
    const m = new Map();
    for (const t of toolchainCatalog(report)) m.set(`${t.lang}|${t.version_id}`, t);
    return m;
  }

  function measuredLangs(report) {
    return [...new Set(measuredToolchains(report).map((t) => t.lang))].sort();
  }

  function langSetIsAllSelected(report) {
    const all = measuredLangs(report);
    if (!all.length) return true;
    if (!state.tables.langsTouched) return true;
    if (state.tables.langs.size !== all.length) return false;
    return all.every((l) => state.tables.langs.has(l));
  }

  function ensureLangDefaults(report) {
    const all = measuredLangs(report);
    if (!all.length) return;
    if (!state.tables.langsTouched && state.tables.langs.size === 0) {
      state.tables.langs = new Set(all);
    }
  }

  function filteredOkRows(report) {
    return okRows(report).filter((r) => langVisible(r.lang) && (BI.rowPassesVersions ? BI.rowPassesVersions(r, state.versions) : true));
  }

  function versionIdsForLang(report, lang) {
    return measuredToolchains(report)
      .filter((t) => t.lang === lang)
      .map((t) => t.version_id);
  }

  function ensureLangVersions(report, lang) {
    if (!state.versions[lang]) {
      state.versions[lang] = new Set(versionIdsForLang(report, lang));
    }
  }

  function versionIsSelected(lang, versionId) {
    const set = state.versions[lang];
    return !!(set && set.has(versionId));
  }

  function ensureVersionDefaults(report) {
    for (const lang of measuredLangs(report)) {
      if (!Object.prototype.hasOwnProperty.call(state.versions, lang)) {
        state.versions[lang] = new Set(versionIdsForLang(report, lang));
      }
    }
  }

  function versionPickerUI(activeLang) {
    const report = state.report;
    const catalog = measuredToolchains(report).filter((t) => !activeLang || t.lang === activeLang);
    const langs = [...new Set(catalog.map((t) => t.lang))].sort();
    const wrap = el("details", { className: "version-toolbar" });
    wrap.open = state.versionsOpen ?? !!activeLang;
    wrap.ontoggle = () => { if (wrap.isConnected) state.versionsOpen = wrap.open; };
    const selected = catalog.filter((t) => versionIsSelected(t.lang, t.version_id)).length;
    wrap.appendChild(el("summary", { text: `Versions · ${selected} of ${catalog.length} selected` }));
    for (const lang of langs) {
      const row = el("div", { className: "version-lang-row" });
      row.appendChild(
        el("span", { className: "version-lang-label", text: languageName(lang), style: `color:${L.langColor ? L.langColor(lang) : ""}` }),
      );
      const versions = catalog.filter((t) => t.lang === lang);
      const actions = el("div", { className: "version-actions" });
      for (const action of ["All", "Latest", "None"]) {
        const button = el("button", {
          type: "button", text: action, "aria-label": `${languageName(lang)} versions, ${action}`,
          title: action === "Latest" ? versions[0].version_id : action,
        });
        button.addEventListener("click", () => {
          const chosen = action === "All" ? versions : action === "Latest" ? versions.slice(0, 1) : [];
          state.versions[lang] = new Set(chosen.map((v) => v.version_id));
          writeStateToUrl();
          render();
        });
        actions.appendChild(button);
      }
      row.appendChild(actions);
      const pills = el("div", { className: "version-pills" });
      for (const t of versions) {
        const on = versionIsSelected(lang, t.version_id);
        const btn = el("button", {
          type: "button",
          className: `version-pill${on ? " active" : ""}`,
          text: t.display_label || t.version_id,
          title: t.exact_version || t.version_id,
          "aria-pressed": on ? "true" : "false",
        });
        btn.addEventListener("click", () => {
          ensureLangVersions(report, lang);
          if (state.versions[lang].has(t.version_id)) state.versions[lang].delete(t.version_id);
          else state.versions[lang].add(t.version_id);
          writeStateToUrl();
          render();
        });
        pills.appendChild(btn);
      }
      row.appendChild(pills);
      wrap.appendChild(row);
    }
    return wrap;
  }

  function sortHeader(label, key) {
    const active = state.tables.sortKey === key;
    const arrow = active ? (state.tables.sortDir < 0 ? " ↓" : " ↑") : "";
    const btn = el("button", { type: "button", className: `th-sort${active ? " active" : ""}`, text: label + arrow });
    btn.addEventListener("click", () => {
      if (state.tables.sortKey === key) state.tables.sortDir *= -1;
      else {
        state.tables.sortKey = key;
        state.tables.sortDir = 1;
      }
      writeStateToUrl();
      render();
    });
    return btn;
  }

  function renderRunSummary() {
    const report = state.report;
    const s = report.summary || {};
    const cov = summaryCoverage(report);
    const rate = passRate(s);
    const cards = [
      {
        label: "Pass rate",
        value: rate != null ? `${rate.toFixed(1)}%` : "—",
        sub: s.trials != null ? `${s.passed ?? "—"} of ${s.trials} trials passed` : null,
      },
      {
        label: "Toolchains",
        value: s.toolchains_planned ? `${cov.measured} / ${s.toolchains_planned}` : cov.measured,
        sub: `${measuredLangs(report).length} languages measured`,
      },
      { label: "Workloads", value: cov.workloads, sub: `${cov.cells} results` },
      { label: "Elapsed time", value: formatElapsed(s.elapsed_sec), sub: `Commit ${gitCommitShort(report)}` },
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
    if (host || redacted || report.protocol) {
      const hostPanel = el("details", { className: "panel machine" }, el("summary", { text: "Machine & protocol" }));
      const grid = el("div", { className: "host-cards" });
      if (redacted && !host) {
        grid.appendChild(
          el("div", { className: "summary-card" }, el("p", { className: "label", text: "Host" }), el("p", { className: "value", text: "Redacted" })),
        );
      } else if (host) {
        const hostFields = [
          ["CPU", host.cpu_model],
          ["Cores", host.cpu_cores != null ? String(host.cpu_cores) : null],
          ["RAM", host.ram_gib != null ? (BI.formatGiB ? BI.formatGiB(host.ram_gib) : `${Number(host.ram_gib).toFixed(1)} GiB`) : null],
          ["OS", host.os],
          ["Container CPUs", host.container_cpus != null ? String(host.container_cpus) : null],
          ["Container memory", host.container_memory_gib != null ? (BI.formatGiB ? BI.formatGiB(host.container_memory_gib) : `${Number(host.container_memory_gib).toFixed(1)} GiB`) : null],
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
      hostPanel.appendChild(el("p", { className: "hint", text: `Manifest ${report.manifest_id} · Started ${formatTime(s.run_started_at)} · Finished ${formatTime(s.run_finished_at)}` }));
      return [wrap, hostPanel];
    }
    return [wrap];
  }

  function computeLangWins(report) {
    const catalog = programCatalog(report);
    const weightById = new Map(catalog.map((p) => [p.id, BI.programWeight ? BI.programWeight(p) : 1]));
    const byProg = new Map();
    for (const r of okRows(report)) {
      const rt = L.runtimeMs ? L.runtimeMs(r) : r.median_wall_ms;
      if (rt == null) continue;
      const cur = byProg.get(r.program);
      if (!cur || rt < cur.rt) byProg.set(r.program, { lang: r.lang, rt });
    }
    const wins = new Map();
    for (const [program, { lang }] of byProg) {
      const w = weightById.get(program) || (BI.rowWeight ? BI.rowWeight({ program }, report) : 1);
      wins.set(lang, (wins.get(lang) || 0) + w);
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
        el("p", { className: "value" }, el("span", { className: "winner-lang", text: languageName(lang), style: `color:${color}` }), ` · ${count} programs`),
      );
      grid.appendChild(card);
    }
    return el(
      "section",
      { className: "panel" },
      el("h2", { text: "KPI winners" }),
      el("p", {
        className: "muted",
        text: "Weighted program wins (20-full-finale counts 2×) by lowest median run time per workload.",
      }),
      grid,
    );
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
      el("p", {
        className: "muted",
        text: "Weighted geometric mean of per-program medians (20-full-finale counts 2×) for runtime, build, and artifact size; normalized per metric (lower raw values are better).",
      }),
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
        const pairs = okRows(report)
          .filter((r) => r.lang === lang)
          .map((r) => ({ value: asp.pick(r), weight: BI.rowWeight ? BI.rowWeight(r, report) : 1 }))
          .filter((p) => p.value != null && p.value > 0);
        return BI.weightedGeometricMean ? BI.weightedGeometricMean(pairs) : null;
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

  function langAvgChart(title, yLabel, pick, subtitle) {
    const canvas = el("canvas", {});
    const section = el(
      "section",
      { className: "panel" },
      el("h2", { text: title }),
      el("p", {
        className: "muted",
        text:
          subtitle ||
          "Weighted average across measured workloads (20-full-finale counts 2×). Elapsed time is clock time from start to finish of the process.",
      }),
      el("div", { className: "chart-box" }, canvas),
    );
    const rows = filteredOkRows(state.report);
    const avgs = BI.avgByLang ? BI.avgByLang(rows, pick, state.report) : new Map();
    if (!avgs.size) {
      section.querySelector(".chart-box").replaceWith(el("p", { className: "hint", text: "No applicable measurements for this selection." }));
      return section;
    }
    let langs = [...avgs.keys()];
    const labels0 = langs.map(languageName);
    const data0 = langs.map((l) => avgs.get(l));
    const colors0 = langs.map((l) => (L.langColor ? L.langColor(l) : "#94a3b8"));
    const sorted = sortBarSeries(labels0, data0, colors0, true);
    registerChart({
      canvas,
      config: {
        type: "bar",
        data: {
          labels: sorted.labels,
          datasets: [
            {
              label: yLabel,
              data: sorted.data,
              backgroundColor: sorted.colors,
              borderRadius: 6,
            },
          ],
        },
        options: chartBaseOptions({
          plugins: { legend: { display: false } },
          scales: { y: { beginAtZero: true, title: { display: true, text: yLabel } } },
        }),
      },
    });
    return section;
  }

  function methodology(report) {
    const section = el("details", { className: "panel methodology" },
      el("summary", { text: "Methodology" }));
    const setup = new Map();
    for (const r of okRows(report)) {
      if (r.lang === "go" && r.import_setup_ms > 0) {
        setup.set(r.version, (setup.get(r.version) || 0) + r.import_setup_ms);
      }
    }
    section.append(
      el("h3", { text: "Build time" }),
      el("p", { text: "Pages prepares each toolchain before timing the compiler command. The container runs offline. Downloads, file setup and packaging are excluded. Native builds include linking." }),
      el("p", { text: "Go compiles standard-library imports separately so the first program to use a package does not pay for it in the chart. Rust and Java use installed libraries. C++ processes headers during compilation. Python has no build step." }),
      el("p", { text: "Each language builds on its own runner. Rust uses -O and C++ uses -O0. Compare these specific commands with those differences in mind." }),
    );
    if (setup.size) {
      section.append(el("h3", { text: "Go import preparation outside the build timer" }),
        el("p", { text: "Total across all workloads for each version, including cache checks. Packages are reused within a version." }));
      const totals = el("dl", { className: "kv" });
      for (const [version, ms] of setup) {
        totals.append(el("dt", { text: `Go ${version}` }), el("dd", { text: `${numericOrDash(ms, 1)} ms` }));
      }
      section.append(totals);
    }
    section.append(
      el("h3", { text: "Run time" }),
      el("p", {
        text: "The same host runs one program at a time. Each sample includes process startup through exit, including JVM startup. The hello program measures a minimal launch and is never subtracted from another workload.",
      }),
      el("p", {
        text: "Overall language averages, geometric comparisons, and KPI win totals use workload weights from config/programs.yaml (default 1). 20-full-finale counts twice in those aggregates.",
      }),
      el("p", {
        text: "Workload categories describe the task. Memory allocation means creating and discarding objects. The metric tells you what the chart measures.",
      }),
    );
    const protocol = report.protocol;
    if (protocol?.samples_per_trial) {
      section.append(el("p", { text: `${protocol.warmup_rounds ?? 0} discarded launches and ${protocol.samples_per_trial} measured launches per result. Charts use the median by default.` }));
    }
    return section;
  }

  function renderOverview(main) {
    const [summary, machine] = renderRunSummary();
    main.appendChild(summary);
    main.appendChild(filtersToolbar());
    const charts = el("div", { className: "overview-charts" });
    main.appendChild(charts);
    charts.append(
      langAvgChart(
        "Average run time",
        "ms",
        L.runtimeMs,
        "Weighted mean of per-workload medians (20-full-finale counts 2×), including process startup.",
      ),
      langAvgChart("Average build time", "ms", (r) => r.lang === "python" ? null : r.build_dev_ms,
        "Compiler command including native linking. See Methodology below for Go preparation costs."),
      langAvgChart("Average artifact size", "KiB", (r) => r.artifact_dev_kb,
        "Native binaries, Java class files or Python source. Excludes shared libraries."),
      langAvgChart("Average startup time", "ms", (r) => r.program === "01-hello-startup" ? L.runtimeMs(r) : null,
        "Only the hello workload, from process launch to exit."),
      langAvgChart("Average CPU use", "%", (r) => r.cpu_pct, "User and system CPU time as a share of elapsed time."),
    );
    main.appendChild(methodology(state.report));
    if (machine) main.appendChild(machine);
    const cmp = renderKeyDifferences(state.report);
    if (cmp) main.appendChild(cmp);
  }

  function langIsOn(report, lang) {
    if (!state.tables.langsTouched) return true;
    return state.tables.langs.has(lang);
  }

  function langPickerUI(selectionKey) {
    const report = state.report;
    const langs = measuredLangs(report);
    const pills = el("div", { className: "lang-pills" });
    pills.appendChild(el("span", { className: "muted", text: "Languages" }));
    for (const lang of langs) {
      const on = selectionKey ? state[selectionKey] === lang : langIsOn(report, lang);
      const btn = el("button", {
        type: "button",
        className: `pill${on ? " active" : ""}`,
        text: languageName(lang),
        "aria-pressed": on ? "true" : "false",
        style: `color:${L.langColor ? L.langColor(lang) : ""}`,
      });
      btn.addEventListener("click", () => {
        if (selectionKey) {
          state[selectionKey] = lang;
        } else {
          state.tables.langsTouched = true;
          if (state.tables.langs.has(lang)) state.tables.langs.delete(lang);
          else state.tables.langs.add(lang);
        }
        writeStateToUrl();
        render();
      });
      pills.appendChild(btn);
    }
    const reset = el("button", { type: "button", className: "reset-chips", text: "Reset", title: "Reset languages and versions" });
    reset.addEventListener("click", () => {
      state.tables.langsTouched = false;
      state.tables.langs = new Set(langs);
      state.versions = {};
      state.versionCompareLang = state.trendsLang = langs.includes("go") ? "go" : langs[0];
      ensureVersionDefaults(report);
      writeStateToUrl();
      render();
    });
    pills.appendChild(reset);
    return pills;
  }

  function tableFilterControls() {
    const report = state.report;
    const programs = programCatalog(report);
    const categories = [...new Set(programs.map((p) => p.category).filter(Boolean))].sort();

    const catSel = styledSelect(
      { id: "tbl-cat" },
      [
        { value: "", label: "All categories", selected: !state.tables.category },
        ...categories.map((c) => ({
          value: c,
          label: L.categoryLabel ? L.categoryLabel(c) : c,
          selected: c === state.tables.category,
        })),
      ],
      (value) => {
        state.tables.category = value;
        writeStateToUrl();
        render();
      },
    );

    const search = el("input", { type: "search", id: "tbl-q", placeholder: "Program…", value: state.tables.query });
    search.addEventListener("input", () => {
      const cursor = search.selectionStart;
      state.tables.query = search.value;
      writeStateToUrl();
      render();
      const next = document.getElementById("tbl-q");
      next.focus({ preventScroll: true });
      next.setSelectionRange(cursor, cursor);
    });

    return el("div", { className: "filter-bar" }, el("label", {}, "Category", catSel), el("label", {}, "Search", search));
  }

  function langVisible(lang) {
    if (!state.report) return true;
    return langIsOn(state.report, lang);
  }

  function filtersToolbar(selectionKey) {
    return el("div", { className: "filter-stack" }, langPickerUI(selectionKey), versionPickerUI(state[selectionKey]));
  }

  function filteredPrograms(report) {
    const query = state.tables.query.toLowerCase();
    return programCatalog(report).filter((p) =>
      (!state.tables.category || p.category === state.tables.category) && p.id.toLowerCase().includes(query));
  }

  function renderTables(main) {
    const report = state.report;
    main.appendChild(filtersToolbar());
    main.appendChild(tableFilterControls());

    const programs = filteredPrograms(report);

    const toolchains = visibleToolchains(report);
    const lookup = rowLookup(report);

    const table = el("table");
    const headers = [
      "Program",
      "Category",
      "Lang",
      "Toolchain",
      "Elapsed median (ms)",
      "Elapsed P95 (ms)",
      "Build (ms)",
      "Artifact (KiB)",
      "Total CPU (ms)",
      "CPU %",
      "Δ%",
    ];
    const headRow = el("tr", {}, el("th", { className: "sticky", scope: "col" }, sortHeader("Program", "program")));
    for (const h of headers.slice(1)) {
      const keyMap = {
        Category: "category",
        Lang: "lang",
        Toolchain: "version",
        "Elapsed median (ms)": "median_wall_ms",
        "Build (ms)": "build_dev_ms",
        "Artifact (KiB)": "artifact_dev_kb",
      };
      const key = keyMap[h];
      headRow.appendChild(key ? el("th", { scope: "col" }, sortHeader(h, key)) : el("th", { text: h, scope: "col" }));
    }
    table.appendChild(el("thead", {}, headRow));
    const tbody = el("tbody");

    const flat = [];
    for (const p of programs) {
      for (const tc of toolchains) {
        const r = lookup.get(`${p.id}|${tc.lang}|${tc.version_id}`);
        if (!r) continue;
        const label = tc.display_label || (L.majorDisplayLabel ? L.majorDisplayLabel(tc.lang, tc.version_id) : tc.version_id);
        flat.push({ p, tc, r, label });
      }
    }
    const sorted = BI.sortRows ? BI.sortRows(flat.map((x) => x.r), state.tables.sortKey, state.tables.sortDir) : flat.map((x) => x.r);
    const flatByKey = new Map(flat.map((x) => [`${x.p.id}|${x.tc.lang}|${x.tc.version_id}`, x]));
    for (const ro of sorted) {
      const x = flatByKey.get(`${ro.program}|${ro.lang}|${ro.version}`);
      if (!x) continue;
      const { p, tc, r, label } = x;
      tbody.appendChild(
        el(
          "tr",
          {},
          el("td", { className: "sticky" }, programTitleEl(p)),
          el("td", { text: L.categoryLabel ? L.categoryLabel(p.category || r?.category) : escapeCell(p.category) }),
          el("td", { text: languageName(tc.lang) }),
          el("td", { text: label, title: tc.version_id }),
          el("td", { text: numericOrDash(L.runtimeMs(r), 2) }),
          el("td", { text: r ? numericOrDash(r.p95_wall_ms, 2) : "—" }),
          el("td", { text: r.lang === "python" ? "N/A" : numericOrDash(r.build_dev_ms, 2) }),
          el("td", { text: r ? numericOrDash(r.artifact_dev_kb, 1) : "—" }),
          el("td", { text: r ? numericOrDash(L.cpuMs(r), 2) : "—" }),
          el("td", { text: r ? numericOrDash(r.cpu_pct, 1) : "—" }),
          el("td", { text: r.delta_pct != null ? numericOrDash(r.delta_pct, 1) : "No baseline" }),
        ),
      );
    }
    table.appendChild(tbody);
    main.appendChild(
      el("section", { className: "panel" }, el("h2", { text: "Full results" }), el("p", { className: "muted", text: "Run time includes process startup. Python has no build step. Deltas require a matching baseline." }), el("div", { className: "table-wrap" }, table)),
    );
  }

  function graphControls() {
    const programs = programCatalog(state.report);
    const categories = [...new Set(programs.map((p) => p.category).filter(Boolean))].sort();

    const metricSel = styledSelect(
      { id: "g-metric" },
      METRICS.map((m) => ({ value: m.id, label: m.label, selected: m.id === state.graphs.metric })),
      (value) => {
        state.graphs.metric = value;
        if (value === "startup_ms") state.graphs.category = "";
        writeStateToUrl();
        render();
      },
    );

    const catSel = styledSelect(
      { id: "g-cat" },
      [
        { value: "", label: "All categories", selected: !state.graphs.category },
        ...categories.map((c) => ({
          value: c,
          label: L.categoryLabel ? L.categoryLabel(c) : c,
          selected: c === state.graphs.category,
        })),
      ],
      (value) => {
        state.graphs.category = value;
        writeStateToUrl();
        render();
      },
    );

    const sortToggle = toggleSwitch("Smallest → largest", state.graphs.sortAsc, (on) => {
      state.graphs.sortAsc = on;
      writeStateToUrl();
      render();
    });

    const allToggle = toggleSwitch("Show all program graphs", state.graphs.showAll, (on) => {
      state.graphs.showAll = on;
      writeStateToUrl();
      render();
    });

    return el(
      "div",
      { className: "filter-bar" },
      el("label", {}, "Metric", metricSel),
      state.graphs.metric === "startup_ms" ? null : el("label", {}, "Workload category", catSel),
      sortToggle,
      allToggle,
    );
  }

  function renderOneProgramGraph(programId, pick, container) {
    const report = state.report;
    const rows = filteredOkRows(report).filter((r) => r.program === programId && Number.isFinite(pick(r)) && pick(r) > 0);
    if (!rows.length) {
      container.appendChild(el("p", { className: "hint", text: "No applicable measurements for this selection." }));
      return;
    }
    const labels = rows.map((r) => (L.rowVersionLabel ? L.rowVersionLabel(r) : `${r.lang} ${r.version}`));
    const data = rows.map((r) => pick(r));
    const colors = rows.map((r) => (L.langColor ? L.langColor(r.lang) : "#94a3b8"));
    const sorted = sortBarSeries(labels, data, colors, state.graphs.sortAsc);
    const canvas = el("canvas", {});
    container.appendChild(canvas);
    const values = el("details", { className: "graph-values" }, el("summary", { text: `View ${rows.length} values` }));
    const list = el("dl", { className: "kv" });
    sorted.labels.forEach((label, i) => list.append(
      el("dt", { text: label }), el("dd", { text: numericOrDash(sorted.data[i], 3) })));
    values.appendChild(list);
    container.after(values);
    registerChart({
      canvas,
      config: {
        type: "bar",
        data: {
          labels: sorted.labels,
          datasets: [{ data: sorted.data, backgroundColor: sorted.colors, borderRadius: 4 }],
        },
        options: chartBaseOptions({
          plugins: { legend: { display: false } },
          scales: { y: { beginAtZero: true } },
        }),
      },
    });
  }

  function renderGraphs(main) {
    main.appendChild(filtersToolbar());
    main.appendChild(graphControls());
    const report = state.report;
    const pick = metricPick(state.graphs.metric);
    let programs = programCatalog(report);
    if (state.graphs.metric === "startup_ms") {
      programs = programs.filter((p) => p.id === "01-hello-startup");
    } else if (state.graphs.category) {
      programs = programs.filter((p) => p.category === state.graphs.category);
    }

    const help = {
      runtime: "Each run starts a new process. The median includes startup, the workload and shutdown.",
      startup_ms: "The hello program prints a greeting and exits. Its duration is a startup check for each version.",
      build_dev_ms: "Compiler command with dependencies ready. Native builds include linking. Python has no build step. See Methodology on Overview.",
      median_cpu_ms: "Median user and system CPU time combined.",
      p95_wall_ms: "95th percentile of process durations. With three samples this is the longest run.",
      cpu_pct: "User and system CPU time divided by elapsed time. Multiple cores can push this above 100%.",
      artifact_dev_kb: "Size of the executable, Java classes or Python source.",
    };
    main.appendChild(el("p", { className: "muted", text: help[state.graphs.metric] }));
    if (state.graphs.showAll) {
      const grid = el("div", { className: "graph-grid" });
      for (const p of programs) {
        const cell = el("div", { className: "graph-cell" });
        cell.appendChild(el("h4", { text: p.id }));
        cell.appendChild(el("span", { className: "muted", text: `Workload · ${L.categoryLabel(p.category)}` }));
        const box = el("div", { className: "chart-box" });
        cell.appendChild(box);
        grid.appendChild(cell);
      }
      main.appendChild(el("section", { className: "panel" }, el("h2", { text: metricLabel(state.graphs.metric) }), grid));
      grid.querySelectorAll(".chart-box").forEach((box, i) => renderOneProgramGraph(programs[i].id, pick, box));
      return;
    }

    if (!programs.length) {
      main.appendChild(el("section", { className: "panel" }, el("p", { className: "muted", text: "No programs match the category filter." })));
      return;
    }
    const p = programs[0];
    const box = el("div", { className: "chart-box" });
    main.appendChild(el("section", { className: "panel" },
      el("h2", { text: `${metricLabel(state.graphs.metric)} — ${p.id}` }), box));
    renderOneProgramGraph(p.id, pick, box);
  }

  function renderVersionCompare(main) {
    const report = state.report;
    const catalog = measuredToolchains(report);
    const langs = measuredLangs(report);
    const lang = langs.includes(state.versionCompareLang) ? state.versionCompareLang : langs[0];
    state.versionCompareLang = lang;
    main.appendChild(filtersToolbar("versionCompareLang"));
    if (!state.versions[lang]?.size) {
      main.appendChild(el("p", { className: "muted", text: "Select at least one version to show results." }));
      return;
    }
    const panel = el("section", { className: "panel" });
    panel.appendChild(el("h2", { text: `${languageName(lang)} · Median run time (ms)` }));
    panel.appendChild(
      el("p", {
        className: "muted",
        text: "Each value includes process startup. Versions run from oldest to newest. Percentages compare adjacent selected versions.",
      }),
    );

    const vers = catalog
      .filter((t) => t.lang === lang)
      .sort((a, b) => (a.major_order || 0) - (b.major_order || 0));
    const visibleVers = vers.filter((t) => versionIsSelected(lang, t.version_id));
    const programs = programCatalog(report);
    const pick = L.runtimeMs;
    const lookup = rowLookup(report);

    const table = el("table", { className: "sortable" });
    const head = el("tr", {}, el("th", { className: "sticky", text: "Program" }));
    for (const v of visibleVers) {
      head.appendChild(el("th", { text: v.display_label || v.version_id, title: v.version_id }));
    }
    head.appendChild(el("th", { text: "oldest → newest" }));
    table.appendChild(el("thead", {}, head));
    const tbody = el("tbody");

    for (const p of programs) {
      const tr = el("tr", {}, el("th", { className: "sticky", scope: "row" }, programTitleEl(p)));
      let prevMs = null;
      let firstMs = null;
      let lastMs = null;
      for (const v of visibleVers) {
        const r = lookup.get(`${p.id}|${lang}|${v.version_id}`);
        const ms = r ? pick(r) : null;
        const td = el("td", { className: "num-cell" });
        if (ms == null) {
          td.textContent = "—";
        } else {
          lastMs = ms;
          if (firstMs == null) firstMs = ms;
          const main = el("span", { className: "num-main", text: numericOrDash(ms, 3) });
          td.appendChild(main);
          if (prevMs != null && prevMs > 0) {
            const d = (100 * (ms - prevMs)) / prevMs;
            const chip = el("span", {
              className: `delta-chip${d <= -1 ? " improved" : d >= 1 ? " regressed" : ""}`,
              text: `${d > 0 ? "+" : ""}${d.toFixed(1)}%`,
              title: d <= -1 ? "Faster than previous major" : d >= 1 ? "Slower than previous major" : "Similar to previous major",
            });
            td.appendChild(chip);
          }
          prevMs = ms;
        }
        tr.appendChild(td);
      }
      let summary = "—";
      let summaryClass = "";
      if (firstMs != null && lastMs != null && visibleVers.length > 1 && firstMs > 0) {
        const d = (100 * (lastMs - firstMs)) / firstMs;
        const word = d <= -1 ? "faster overall" : d >= 1 ? "slower overall" : "similar overall";
        summary = `${d > 0 ? "+" : ""}${d.toFixed(1)}% ${word}`;
        summaryClass = d <= -1 ? "status-ok" : d >= 1 ? "status-failed" : "";
      }
      tr.appendChild(el("td", { className: summaryClass, text: summary }));
      tbody.appendChild(tr);
    }
    table.appendChild(tbody);

    const canvas = el("canvas", {});
    const programSelect = styledSelect({ id: "compare-program" },
      programs.map((p) => ({ value: p.id, label: p.id, selected: p.id === state.compareProgram })),
      (value) => { state.compareProgram = value; render(); });
    panel.appendChild(el("div", { className: "view-toolbar" }, el("label", {}, "Chart workload", programSelect)));
    panel.appendChild(el("div", { className: "chart-box tall" }, canvas));
    panel.appendChild(el("div", { className: "table-wrap" }, table));
    main.appendChild(panel);

    const labels = visibleVers.map((v) => v.display_label || v.version_id);
    const data = visibleVers.map((v) => pick(lookup.get(`${programSelect.value}|${lang}|${v.version_id}`)));
    registerChart({
      canvas,
      config: {
        type: "line",
        data: { labels, datasets: [{ label: programSelect.value, data, borderColor: L.langColor(lang) }] },
        options: chartBaseOptions({ plugins: { legend: { display: false } }, scales: { y: { title: { display: true, text: "milliseconds" } } } }),
      },
    });
  }

  function renderTrends(main) {
    const report = state.report;
    const catalog = measuredToolchains(report);
    const langs = measuredLangs(report);
    const lang = langs.includes(state.trendsLang) ? state.trendsLang : langs[0];
    state.trendsLang = lang;
    main.appendChild(filtersToolbar("trendsLang"));
    if (!state.versions[lang]?.size) {
      main.appendChild(el("p", { className: "muted", text: "Select at least one version to show results." }));
      return;
    }
    const panel = el("section", { className: "panel" });
    panel.appendChild(el("h2", { text: "Version trends" }));
    panel.appendChild(
      el("p", {
        className: "muted",
        text: "Weighted mean of workload medians (20-full-finale counts 2×) for each version, including process startup.",
      }),
    );

    const vers = catalog
      .filter((t) => t.lang === lang)
      .sort((a, b) => (a.major_order || 0) - (b.major_order || 0));
    const visible = vers.filter((t) => versionIsSelected(lang, t.version_id));
    const pick = L.runtimeMs;
    const canvas = el("canvas", {});
    panel.appendChild(el("h3", { className: "panel-subhead", text: `Average run time — ${languageName(lang)}` }));
    panel.appendChild(el("div", { className: "chart-box tall" }, canvas));
    main.appendChild(panel);

    const labels = visible.map((v) => v.display_label || v.version_id);
    const data = visible.map((v) => {
      const rows = okRows(report).filter((r) => r.lang === lang && r.version === v.version_id);
      const pairs = rows
        .map((r) => ({ value: pick(r), weight: BI.rowWeight ? BI.rowWeight(r, report) : 1 }))
        .filter((p) => p.value != null && p.value > 0);
      return BI.weightedArithmeticMean ? BI.weightedArithmeticMean(pairs) : null;
    });

    registerChart({
      canvas,
      config: {
        type: "line",
        data: {
          labels,
          datasets: [
            {
              label: "Average run time (ms)",
              data,
              borderColor: L.langColor ? L.langColor(lang) : "#38bdf8",
              backgroundColor: L.langColor ? L.langColor(lang) + "33" : "#38bdf833",
              fill: true,
              tension: 0.25,
            },
          ],
        },
        options: chartBaseOptions({
          plugins: { legend: { display: true } },
          scales: { y: { beginAtZero: true, title: { display: true, text: "milliseconds" } } },
        }),
      },
    });
  }

  function renderTradeoffs(main) {
    const canvas = el("canvas", { id: "chart-trade" });
    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: "Runtime vs build time" }),
        el("p", { className: "muted", text: "Each point is one measured cell: median run time (x) vs dev build time (y). Lower-left is better." }),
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
            x: { title: { display: true, text: "Median run time (ms)" } },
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

  function render() {
    const main = document.getElementById("main");
    if (!main || !state.report) return;
    ensureLangDefaults(state.report);
    ensureVersionDefaults(state.report);
    destroyCharts();
    main.replaceChildren();
    if (state.view === "overview") renderOverview(main);
    else if (state.view === "tables") renderTables(main);
    else if (state.view === "graphs") renderGraphs(main);
    else if (state.view === "versions") renderVersionCompare(main);
    else if (state.view === "trends") renderTrends(main);
  }

  function updateSubtitle() {
    const sub = document.getElementById("subtitle");
    if (!sub || !state.report) return;
    const s = state.report.summary || {};
    const bits = [
      `${state.report.profile} run`,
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
      if (state.report) {
        ensureLangDefaults(state.report);
        ensureVersionDefaults(state.report);
      }
      document.querySelectorAll(".nav-btn").forEach((btn) => {
        btn.setAttribute("aria-current", btn.dataset.view === state.view ? "page" : "false");
      });
      render();
    });

    document.addEventListener("keydown", (ev) => {
      if (ev.target.matches("input, select, textarea") || ev.altKey || ev.ctrlKey || ev.metaKey) return;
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
      readStateFromUrl();
      ensureLangDefaults(state.report);
      ensureVersionDefaults(state.report);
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
