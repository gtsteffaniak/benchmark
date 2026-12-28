(function () {
  "use strict";

  const VIEWS = [
    "overview",
    "trends",
    "matrix",
    "tradeoffs",
    "health",
    "export",
  ];

  const state = {
    report: null,
    view: "overview",
    filters: { lang: "", program: "", status: "" },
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

  function destroyCharts() {
    for (const c of state.charts) c.destroy();
    state.charts = [];
  }

  function filteredRows() {
    const rows = state.report?.rows || [];
    return rows.filter((r) => {
      if (state.filters.lang && r.lang !== state.filters.lang) return false;
      if (state.filters.program && r.program !== state.filters.program) return false;
      if (state.filters.status && r.status !== state.filters.status) return false;
      return true;
    });
  }

  function readFiltersFromUrl() {
    const hash = location.hash.replace(/^#/, "");
    const params = new URLSearchParams(hash);
    state.filters.lang = params.get("lang") || "";
    state.filters.program = params.get("program") || "";
    state.filters.status = params.get("status") || "";
    const v = params.get("view");
    if (v && VIEWS.includes(v)) state.view = v;
  }

  function writeFiltersToUrl() {
    const params = new URLSearchParams();
    if (state.view !== "overview") params.set("view", state.view);
    if (state.filters.lang) params.set("lang", state.filters.lang);
    if (state.filters.program) params.set("program", state.filters.program);
    if (state.filters.status) params.set("status", state.filters.status);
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
    writeFiltersToUrl();
    render();
  }

  function filterControls() {
    const rows = state.report?.rows || [];
    const langs = [...new Set(rows.map((r) => r.lang).filter(Boolean))].sort();
    const programs = [...new Set(rows.map((r) => r.program).filter(Boolean))].sort();
    const statuses = [...new Set(rows.map((r) => r.status).filter(Boolean))].sort();

    const mkSelect = (id, label, options, current) => {
      const sel = el("select", { id });
      sel.appendChild(el("option", { value: "", text: "All" }));
      for (const o of options) {
        const opt = el("option", { value: o, text: o });
        if (o === current) opt.selected = true;
        sel.appendChild(opt);
      }
      sel.addEventListener("change", () => {
        if (id === "f-lang") state.filters.lang = sel.value;
        if (id === "f-program") state.filters.program = sel.value;
        if (id === "f-status") state.filters.status = sel.value;
        writeFiltersToUrl();
        render();
      });
      return el("label", {}, label, sel);
    };

    return el(
      "div",
      { className: "filter-bar" },
      mkSelect("f-lang", "Language", langs, state.filters.lang),
      mkSelect("f-program", "Program", programs, state.filters.program),
      mkSelect("f-status", "Status", statuses, state.filters.status),
    );
  }

  function renderMainComparison(cmp) {
    const summary = el("p", {
      className: "muted",
      text: `Compared to main (${cmp.baseline_manifest_id || "baseline"}): ${cmp.faster ?? 0} faster, ${cmp.slower ?? 0} slower, ${cmp.status_changes ?? 0} status changes, ${cmp.added ?? 0} added, ${cmp.removed ?? 0} removed.`,
    });
    const table = el("table");
    const head = el("thead", {}, el("tr", {}, ...["Change", "Lang", "Program", "Main ms", "Branch ms", "Δ%", "Status"].map((h) => el("th", { text: h, scope: "col" }))));
    const tbody = el("tbody");
    const rows = (cmp.rows || []).filter((r) => r.change && r.change !== "unchanged").slice(0, 50);
    for (const r of rows) {
      tbody.appendChild(
        el(
          "tr",
          {},
          el("td", { text: escapeCell(r.change) }),
          el("td", { text: escapeCell(r.lang) }),
          el("td", { text: escapeCell(r.program) }),
          el("td", { text: numericOrDash(r.main_median_wall_ms, 2) }),
          el("td", { text: numericOrDash(r.branch_median_wall_ms, 2) }),
          el("td", { text: numericOrDash(r.delta_pct, 1) }),
          el("td", { text: escapeCell(`${r.main_status || "—"} → ${r.branch_status || "—"}`) }),
        ),
      );
    }
    table.appendChild(head);
    table.appendChild(tbody);
    if (rows.length === 0) {
      table.appendChild(el("caption", { text: "No material differences vs main (or metrics match within 1%)." }));
    }
    return el("section", { className: "panel" }, el("h2", { text: "Differences from latest main" }), summary, el("div", { className: "table-wrap" }, table));
  }

  function renderOverview(main) {
    const s = state.report.summary || {};
    const dl = el("dl", { className: "kv" });
    const entries = [
      ["Trials", s.trials],
      ["Passed", s.passed],
      ["Failed", s.failed],
      ["Noisy", s.noisy],
    ];
    for (const [k, v] of entries) {
      dl.appendChild(el("dt", { text: k }));
      dl.appendChild(el("dd", { text: v == null ? "—" : v }));
    }
    if (state.report.prev_manifest_id) {
      dl.appendChild(el("dt", { text: "Previous manifest" }));
      dl.appendChild(el("dd", { text: state.report.prev_manifest_id }));
    }
    if (state.report.build) {
      const b = state.report.build;
      dl.appendChild(el("dt", { text: "Build branch" }));
      dl.appendChild(el("dd", { text: b.branch || "—" }));
      if (b.ref) {
        dl.appendChild(el("dt", { text: "Build ref" }));
        dl.appendChild(el("dd", { text: b.ref.slice(0, 12) }));
      }
    }

    const canvas = el("canvas", { id: "chart-overview", height: "120" });
    main.appendChild(el("section", { className: "panel", "data-view": "overview" }, el("h2", { text: "Summary" }), dl));
    const cmp = state.report.comparison_to_main;
    if (cmp && !state.report.build?.is_main) {
      main.appendChild(renderMainComparison(cmp));
    }
    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: "Median wall time by language" }),
        el("div", { className: "chart-box" }, canvas),
      ),
    );
    main.appendChild(renderTrialsTable("Overview trials"));

    const rows = filteredRows().filter((r) => r.status === "ok" || r.status === "noisy");
    const byLang = new Map();
    for (const r of rows) {
      const cur = byLang.get(r.lang);
      if (cur == null || r.median_wall_ms < cur) byLang.set(r.lang, r.median_wall_ms);
    }
    const labels = [...byLang.keys()].sort();
    if (labels.length && typeof Chart !== "undefined") {
      const chart = new Chart(canvas, {
        type: "bar",
        data: {
          labels,
          datasets: [
            {
              label: "Median wall ms",
              data: labels.map((l) => byLang.get(l)),
              backgroundColor: "rgba(91, 155, 213, 0.7)",
              borderRadius: 6,
            },
          ],
        },
        options: {
          responsive: true,
          plugins: { legend: { display: false } },
          scales: { y: { beginAtZero: true, title: { display: true, text: "ms" } } },
        },
      });
      state.charts.push(chart);
    }
  }

  function renderTrialsTable(title) {
    const table = el("table");
    const thead = el("thead", {}, el("tr", {}, ...["Language", "Version", "Program", "Status", "Median (ms)", "P95 (ms)", "Δ%"].map((h) => el("th", { text: h, scope: "col" }))));
    const tbody = el("tbody");
    for (const r of filteredRows()) {
      let statusClass = "status-failed";
      if (r.status === "ok") statusClass = "status-ok";
      else if (r.status === "noisy") statusClass = "status-noisy";
      tbody.appendChild(
        el(
          "tr",
          {},
          ...[r.lang, r.version, r.program].map((c) => el("td", { text: escapeCell(c) })),
          el("td", { className: statusClass, text: escapeCell(r.status) }),
          el("td", { text: numericOrDash(r.median_wall_ms, 2) }),
          el("td", { text: numericOrDash(r.p95_wall_ms, 2) }),
          el("td", { text: r.delta_pct == null ? "—" : `${numericOrDash(r.delta_pct, 1)}` }),
        ),
      );
    }
    table.appendChild(thead);
    table.appendChild(tbody);
    return el(
      "section",
      { className: "panel" },
      el("h2", { text: title }),
      el("div", { className: "table-wrap" }, table),
    );
  }

  function renderTrends(main) {
    const canvas = el("canvas", { id: "chart-trends", height: "160" });
    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: "Version trends" }),
        el("p", { className: "muted", text: "Medians and p95 dispersion per toolchain version (filtered)." }),
        el("div", { className: "chart-box" }, canvas),
      ),
    );
    main.appendChild(renderTrialsTable("Trend detail"));

    const rows = filteredRows();
    const byKey = new Map();
    for (const r of rows) {
      const key = `${r.lang} ${r.version}`;
      if (!byKey.has(key)) byKey.set(key, []);
      byKey.get(key).push(r);
    }
    const labels = [...byKey.keys()].sort();
    const medians = labels.map((k) => {
      const vals = byKey.get(k).map((r) => r.median_wall_ms).filter((v) => v != null);
      if (!vals.length) return null;
      vals.sort((a, b) => a - b);
      return vals[Math.floor(vals.length / 2)];
    });
  const p95s = labels.map((k) => {
      const vals = byKey.get(k).map((r) => r.p95_wall_ms).filter((v) => v != null);
      if (!vals.length) return null;
      vals.sort((a, b) => a - b);
      return vals[Math.floor(vals.length / 2)];
    });

    if (labels.length && typeof Chart !== "undefined") {
      const chart = new Chart(canvas, {
        type: "line",
        data: {
          labels,
          datasets: [
            {
              label: "Median wall ms",
              data: medians,
              borderColor: "rgb(91, 155, 213)",
              backgroundColor: "rgba(91, 155, 213, 0.15)",
              tension: 0.2,
              spanGaps: false,
            },
            {
              label: "P95 wall ms",
              data: p95s,
              borderColor: "rgb(245, 197, 66)",
              backgroundColor: "rgba(245, 197, 66, 0.12)",
              tension: 0.2,
              spanGaps: false,
            },
          ],
        },
        options: {
          responsive: true,
          scales: { y: { beginAtZero: true } },
        },
      });
      state.charts.push(chart);
    }
  }

  function renderMatrix(main) {
    const rows = filteredRows();
    const programs = [...new Set(rows.map((r) => r.program))].sort();
    const toolchains = [...new Set(rows.map((r) => `${r.lang}:${r.version}`))].sort();
    const lookup = new Map();
    let max = 0;
    for (const r of rows) {
      if (r.median_wall_ms == null) continue;
      const key = `${r.program}|${r.lang}:${r.version}`;
      lookup.set(key, r.median_wall_ms);
      if (r.median_wall_ms > max) max = r.median_wall_ms;
    }

    const table = el("table");
    const headRow = el("tr", {}, el("th", { text: "Program", scope: "col" }));
    for (const tc of toolchains) headRow.appendChild(el("th", { text: tc, scope: "col" }));
    table.appendChild(el("thead", {}, headRow));
    const tbody = el("tbody");
    for (const p of programs) {
      const tr = el("tr", {}, el("th", { text: p, scope: "row" }));
      for (const tc of toolchains) {
        const v = lookup.get(`${p}|${tc}`);
        const td = el("td", { text: v == null ? "—" : numericOrDash(v, 1) });
        if (v != null && max > 0) {
          const pct = 1 - v / max;
          td.style.background = `color-mix(in srgb, var(--accent) ${Math.round(pct * 45)}%, transparent)`;
        }
        tr.appendChild(td);
      }
      tbody.appendChild(tr);
    }
    table.appendChild(tbody);
    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: "Program × toolchain matrix" }),
        el("p", { className: "muted", text: "Cell values are median wall ms; darker accent = faster within this slice." }),
        el("div", { className: "table-wrap" }, table),
      ),
    );
  }

  function renderTradeoffs(main) {
    const canvas = el("canvas", { id: "chart-trade", height: "180" });
    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: "Speed vs tail latency" }),
        el("p", { className: "muted", text: "Pareto-style view: median vs p95 (lower-left is better)." }),
        el("div", { className: "chart-box" }, canvas),
      ),
    );

    const points = filteredRows()
      .filter((r) => r.median_wall_ms != null && r.p95_wall_ms != null)
      .map((r) => ({
        x: r.median_wall_ms,
        y: r.p95_wall_ms,
        label: `${r.lang}/${r.version}/${r.program}`,
      }));

    if (points.length && typeof Chart !== "undefined") {
      const chart = new Chart(canvas, {
        type: "scatter",
        data: {
          datasets: [
            {
              label: "Trials",
              data: points,
              backgroundColor: "rgba(61, 214, 140, 0.65)",
            },
          ],
        },
        options: {
          responsive: true,
          plugins: {
            tooltip: {
              callbacks: {
                label(ctx) {
                  const p = ctx.raw;
                  return p.label ? `${p.label}: med ${p.x.toFixed(1)} ms, p95 ${p.y.toFixed(1)} ms` : "";
                },
              },
            },
          },
          scales: {
            x: { title: { display: true, text: "Median ms" } },
            y: { title: { display: true, text: "P95 ms" } },
          },
        },
      });
      state.charts.push(chart);
    }
  }

  function renderHealth(main) {
    const s = state.report.summary || {};
    const dl = el("dl", { className: "kv" });
    const drift = s.control_drift_ratio;
    dl.appendChild(el("dt", { text: "Control drift ratio" }));
    dl.appendChild(el("dd", { text: drift == null ? "—" : Number(drift).toFixed(4) }));
    dl.appendChild(el("dt", { text: "Noisy trials" }));
    dl.appendChild(el("dd", { text: s.noisy == null ? "—" : s.noisy }));
    dl.appendChild(el("dt", { text: "Failed trials" }));
    dl.appendChild(el("dd", { text: s.failed == null ? "—" : s.failed }));

    main.appendChild(el("section", { className: "panel" }, el("h2", { text: "Runner health" }), dl, el("p", { className: "hint", text: "Deferrals, cache hits, and reservation metrics are recorded in full manifests on the worker." })));
    main.appendChild(renderTrialsTable("Trials affecting health"));
  }

  function renderExport(main) {
    const manifest = {
      schema: state.report.schema,
      manifest_id: state.report.manifest_id,
      profile: state.report.profile,
      generated_at: state.report.generated_at,
      prev_manifest_id: state.report.prev_manifest_id || null,
      redaction: state.report.redaction || { host: true, paths: true },
      row_count: (state.report.rows || []).length,
    };
    const jsonTa = el("textarea", { className: "export", readonly: "readonly" });
    jsonTa.value = JSON.stringify(manifest, null, 2);

    const rows = filteredRows();
    const header = ["lang", "version", "program", "status", "median_wall_ms", "p95_wall_ms", "delta_pct"];
    const csvLines = [header.join(",")];
    for (const r of rows) {
      csvLines.push(
        header
          .map((k) => {
            const v = r[k];
            if (v == null) return "";
            const s = String(v);
            return s.includes(",") ? `"${s.replace(/"/g, '""')}"` : s;
          })
          .join(","),
      );
    }
    const csvTa = el("textarea", { className: "export", readonly: "readonly" });
    csvTa.value = csvLines.join("\n");

    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: "Sanitized manifest" }),
        jsonTa,
      ),
    );
    main.appendChild(
      el(
        "section",
        { className: "panel" },
        el("h2", { text: "CSV export (filtered)" }),
        csvTa,
        el("p", { className: "hint", text: "Filters sync to the URL hash (#view=…&lang=…)." }),
      ),
    );
  }

  function render() {
    const main = document.getElementById("main");
    if (!main || !state.report) return;
    destroyCharts();
    main.replaceChildren(filterControls());
    if (state.view === "overview") renderOverview(main);
    else if (state.view === "trends") renderTrends(main);
    else if (state.view === "matrix") renderMatrix(main);
    else if (state.view === "tradeoffs") renderTradeoffs(main);
    else if (state.view === "health") renderHealth(main);
    else if (state.view === "export") renderExport(main);
  }

  function updateSubtitle() {
    const sub = document.getElementById("subtitle");
    if (!sub || !state.report) return;
    sub.textContent = `Manifest ${state.report.manifest_id} · profile ${state.report.profile} · generated ${state.report.generated_at}`;
  }

  async function boot() {
    readFiltersFromUrl();
    document.querySelectorAll(".nav-btn").forEach((btn) => {
      btn.addEventListener("click", () => setView(btn.dataset.view));
    });

    window.addEventListener("hashchange", () => {
      readFiltersFromUrl();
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