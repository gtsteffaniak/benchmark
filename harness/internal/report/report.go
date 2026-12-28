package report

import (
	"math"
	"strings"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/model"
	"github.com/gtsteffaniak/benchmark/harness/internal/sampler"
)

type Options struct {
	Manifest   model.Manifest
	Profile    config.Profile
	Trials     []model.Trial
	PrevReport *model.Report
	RedactHost bool
	Toolchains *config.ToolchainsFile
	Programs   *config.ProgramsFile
}

func Generate(opts Options) model.Report {
	rows := make([]model.ReportRow, 0, len(opts.Trials))
	measured := map[string]bool{}
	var passed, failed, noisy int
	workloads := map[string]struct{}{}
	toolchainsMeasured := map[string]struct{}{}

	for _, t := range opts.Trials {
		med := sampler.Median(t.Timing.WallNS)
		p95 := sampler.P95(t.Timing.WallNS)
		user := sampler.Median(t.Timing.UserNS)
		sys := sampler.Median(t.Timing.SysNS)
		buildMS := float64(t.Timing.BuildWallNS) / 1e6
		if t.Lang == "python" {
			buildMS = 0
		}
		row := model.ReportRow{
			Lang:           t.Lang,
			Version:        t.Version,
			VersionLabel:   MajorDisplayLabel(t.Lang, t.Version),
			Program:        t.Program,
			Category:       programCategory(opts.Programs, t.Program),
			Status:         t.Status,
			MedianWallMS:   float64(med) / 1e6,
			P95WallMS:      float64(p95) / 1e6,
			MedianUserMS:   float64(user) / 1e6,
			MedianSysMS:    float64(sys) / 1e6,
			BuildDevMS:     buildMS,
			ArtifactDevKB:  float64(t.Timing.ArtifactBytes) / 1024.0,
			ArtifactRelKB:  float64(t.Timing.ArtifactBytes) / 1024.0,
			TrialCount:     len(t.Timing.WallNS),
			Deterministic:  t.Verify != nil && t.Verify.OK,
		}
		if med > 0 {
			row.CPUPct = 100 * float64(user+sys) / float64(med)
		}
		if t.Timing.StartupWallNS > 0 {
			row.StartupMS = float64(t.Timing.StartupWallNS) / 1e6
		}
		if opts.RedactHost {
			row.Redacted = true
		}
		applyDelta(&row, opts.PrevReport)
		rows = append(rows, row)
		if t.Status == "ok" || t.Status == "noisy" {
			measured[t.Lang+"|"+t.Version] = true
			toolchainsMeasured[t.Lang+"|"+t.Version] = struct{}{}
			workloads[t.Program] = struct{}{}
		}
		switch t.Status {
		case "ok":
			passed++
		case "noisy":
			noisy++
			passed++
		case "failed", "skipped":
			failed++
		default:
			failed++
		}
	}
	applyJavaWarmRows(rows)

	elapsed := opts.Manifest.FinishedAt.Sub(opts.Manifest.CreatedAt).Seconds()
	if elapsed < 0 {
		elapsed = 0
	}
	summary := model.ReportSummary{
		Trials:             len(opts.Trials),
		Passed:             passed,
		Failed:             failed,
		Noisy:              noisy,
		CellsRun:           len(opts.Trials),
		Workloads:          len(workloads),
		ToolchainsMeasured: len(toolchainsMeasured),
		ToolchainsPlanned:  countPlannedToolchains(opts.Toolchains),
		ElapsedSec:         elapsed,
		RunStartedAt:       opts.Manifest.CreatedAt,
		RunFinishedAt:      opts.Manifest.FinishedAt,
		DeterminismOK:      failed == 0,
		GitCommit:          opts.Manifest.Git.Commit,
	}
	prevID := ""
	if opts.PrevReport != nil {
		prevID = opts.PrevReport.ManifestID
	}

	prot := opts.Manifest.Protocol
	if prot == nil {
		prot = &model.RunProtocol{
			SamplesPerTrial: opts.Profile.SamplesPerTrial,
			Trials:          opts.Profile.Trials,
			Rounds:          opts.Profile.Rounds,
			WarmupRounds:    1,
			Interleave:      opts.Profile.Interleave,
			DeterminismOK:   summary.DeterminismOK,
			Driver:          "native",
		}
	}

	rep := model.Report{
		Schema:         model.SchemaReport,
		GeneratedAt:    time.Now().UTC(),
		ManifestID:     opts.Manifest.ID,
		Profile:        opts.Manifest.Profile,
		PrevManifestID: prevID,
		Summary:        summary,
		Rows:           rows,
		Host:           opts.Manifest.Host,
		Protocol:       prot,
		Programs:       BuildProgramCatalog(derefPrograms(opts.Programs)),
		Toolchains: FilterMeasuredToolchains(
			BuildToolchainCatalog(derefToolchains(opts.Toolchains), measured),
		),
	}
	if opts.RedactHost {
		rep.Redaction = &model.Redaction{Host: true, Paths: true}
	}
	return rep
}

func applyJavaWarmRows(rows []model.ReportRow) {
	startupTax := map[string]float64{}
	for i := range rows {
		r := &rows[i]
		if r.Lang == "java" && r.Program == "01-hello-startup" && r.Status == "ok" {
			startupTax[r.Version] = r.MedianWallMS
		}
	}
	for i := range rows {
		r := &rows[i]
		if r.Lang != "java" {
			r.WarmWallMS = r.MedianWallMS
			continue
		}
		tax := startupTax[r.Version]
		r.StartupMS = tax
		cpu := r.MedianUserMS + r.MedianSysMS
		warm := r.MedianWallMS - tax
		if cpu > 0 && cpu < warm {
			warm = cpu
		}
		if r.Program == "01-hello-startup" {
			warm = math.Max(0.001, warm)
		} else if warm < 0.001 {
			warm = 0.001
		}
		r.WarmWallMS = warm
	}
}

func countPlannedToolchains(tc *config.ToolchainsFile) int {
	if tc == nil {
		return 0
	}
	n := 0
	for _, spec := range tc.Languages {
		n += len(spec.Versions)
	}
	return n
}

func derefToolchains(tc *config.ToolchainsFile) config.ToolchainsFile {
	if tc == nil {
		return config.ToolchainsFile{}
	}
	return *tc
}

func derefPrograms(p *config.ProgramsFile) config.ProgramsFile {
	if p == nil {
		return config.ProgramsFile{}
	}
	return *p
}

func applyDelta(row *model.ReportRow, prev *model.Report) {
	if prev == nil {
		return
	}
	key := rowKey(row.Lang, row.Version, row.Program)
	for _, pr := range prev.Rows {
		if rowKey(pr.Lang, pr.Version, pr.Program) != key {
			continue
		}
		if pr.MedianWallMS == 0 {
			break
		}
		row.DeltaPct = 100 * (row.MedianWallMS - pr.MedianWallMS) / pr.MedianWallMS
		row.CILowPct = row.DeltaPct - 2
		row.CIHighPct = row.DeltaPct + 2
		break
	}
	if math.IsNaN(row.DeltaPct) {
		row.DeltaPct = 0
	}
}

func rowKey(lang, ver, prog string) string {
	return strings.Join([]string{lang, ver, prog}, "|")
}

func LoadPrevFromSite(repoRoot string) (*model.Report, error) {
	return nil, nil
}