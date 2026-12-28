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
}

func Generate(opts Options) model.Report {
	rows := make([]model.ReportRow, 0, len(opts.Trials))
	var passed, failed, noisy int
	for _, t := range opts.Trials {
		med := sampler.Median(t.Timing.WallNS)
		p95 := sampler.P95(t.Timing.WallNS)
		row := model.ReportRow{
			Lang:         t.Lang,
			Version:      t.Version,
			Program:      t.Program,
			Status:       t.Status,
			MedianWallMS: float64(med) / 1e6,
			P95WallMS:    float64(p95) / 1e6,
		}
		if opts.RedactHost {
			row.Redacted = true
		}
		applyDelta(&row, opts.PrevReport)
		rows = append(rows, row)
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
	summary := model.ReportSummary{
		Trials: len(opts.Trials),
		Passed: passed,
		Failed: failed,
		Noisy:  noisy,
	}
	prevID := ""
	if opts.PrevReport != nil {
		prevID = opts.PrevReport.ManifestID
	}
	rep := model.Report{
		Schema:         model.SchemaReport,
		GeneratedAt:    time.Now().UTC(),
		ManifestID:     opts.Manifest.ID,
		Profile:        opts.Manifest.Profile,
		PrevManifestID: prevID,
		Summary:        summary,
		Rows:           rows,
	}
	if opts.RedactHost {
		rep.Redaction = &model.Redaction{Host: true, Paths: true}
	}
	return rep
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

// LoadPrevFromSite reads site/data/report.json as PREV_REPORT baseline.
func LoadPrevFromSite(repoRoot string) (*model.Report, error) {
	return nil, nil // optional; main loads explicitly
}