async function loadReport() {
  const res = await fetch("data/report.json", { cache: "no-store" });
  if (!res.ok) throw new Error(`Failed to load report: ${res.status}`);
  return res.json();
}

function formatTs(iso) {
  try {
    return new Date(iso).toLocaleString();
  } catch {
    return iso;
  }
}

function renderSummary(report) {
  const sub = document.getElementById("subtitle");
  sub.textContent = `Manifest ${report.manifest_id} · profile ${report.profile} · generated ${formatTs(report.generated_at)}`;

  const dl = document.getElementById("summary");
  const s = report.summary || {};
  const entries = [
    ["Trials", s.trials ?? 0],
    ["Passed", s.passed ?? 0],
    ["Failed", s.failed ?? 0],
    ["Noisy", s.noisy ?? 0],
  ];
  if (report.prev_manifest_id) entries.push(["Previous manifest", report.prev_manifest_id]);
  dl.innerHTML = entries.map(([k, v]) => `<dt>${k}</dt><dd>${v}</dd>`).join("");
}

function renderTable(report) {
  const tbody = document.querySelector("#trials tbody");
  const rows = report.rows || [];
  tbody.innerHTML = rows
    .map((r) => {
      const statusClass = r.status === "ok" || r.status === "noisy" ? "status-ok" : "status-failed";
      const delta = r.delta_pct != null ? `${r.delta_pct.toFixed(1)}%` : "—";
      return `<tr>
        <td>${r.lang}</td>
        <td>${r.version}</td>
        <td>${r.program}</td>
        <td class="${statusClass}">${r.status}</td>
        <td>${Number(r.median_wall_ms).toFixed(2)}</td>
        <td>${r.p95_wall_ms != null ? Number(r.p95_wall_ms).toFixed(2) : "—"}</td>
        <td>${delta}</td>
      </tr>`;
    })
    .join("");
}

function renderChart(report) {
  const ctx = document.getElementById("chart");
  const rows = (report.rows || []).filter((r) => r.status === "ok" || r.status === "noisy");
  const byLang = new Map();
  for (const r of rows) {
    const cur = byLang.get(r.lang);
    if (!cur || r.median_wall_ms < cur) byLang.set(r.lang, r.median_wall_ms);
  }
  const labels = [...byLang.keys()].sort();
  const data = labels.map((l) => byLang.get(l));
  if (!labels.length) {
    ctx.parentElement.innerHTML = "<p class=\"muted\">No trial data yet. Run <code>make report</code> after a bench profile.</p>";
    return;
  }
  // eslint-disable-next-line no-undef
  new Chart(ctx, {
    type: "bar",
    data: {
      labels,
      datasets: [
        {
          label: "Median wall ms (best per language)",
          data,
          backgroundColor: "rgba(61, 139, 253, 0.65)",
          borderRadius: 6,
        },
      ],
    },
    options: {
      responsive: true,
      plugins: { legend: { display: false } },
      scales: {
        y: { beginAtZero: true, title: { display: true, text: "ms" } },
      },
    },
  });
}

loadReport()
  .then((report) => {
    renderSummary(report);
    renderTable(report);
    renderChart(report);
  })
  .catch((err) => {
    document.getElementById("subtitle").textContent = err.message;
  });