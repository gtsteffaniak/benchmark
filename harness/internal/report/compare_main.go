package report

import (
	"math"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/model"
)

// AttachMainComparison fills ComparisonToMain when this report is not a main build.
func AttachMainComparison(rep *model.Report, baseline *model.Report) {
	if rep == nil || baseline == nil {
		return
	}
	cmp := CompareToMain(*baseline, *rep)
	rep.ComparisonToMain = &cmp
}

// CompareToMain diffs branch (current) rows against the latest main report.
func CompareToMain(main, branch model.Report) model.MainComparison {
	out := model.MainComparison{
		BaselineManifestID:  main.ManifestID,
		BaselineGeneratedAt: main.GeneratedAt,
		BaselineBranch:      "main",
		ComparedAt:          time.Now().UTC(),
	}
	mainByKey := indexRows(main.Rows)
	branchByKey := indexRows(branch.Rows)

	for key, br := range branchByKey {
		mr, ok := mainByKey[key]
		row := model.MainComparisonRow{
			Lang:         br.Lang,
			Version:      br.Version,
			Program:      br.Program,
			BranchStatus: br.Status,
		}
		if br.MedianWallMS > 0 || br.Status == "ok" || br.Status == "noisy" {
			v := br.MedianWallMS
			row.BranchMedianMS = &v
		}
		if !ok {
			row.Change = "added"
			out.Added++
		} else {
			row.MainStatus = mr.Status
			if mr.MedianWallMS > 0 || mr.Status == "ok" || mr.Status == "noisy" {
				v := mr.MedianWallMS
				row.MainMedianMS = &v
			}
			if mr.Status != br.Status {
				row.Change = "status"
				out.StatusChanges++
			} else if row.MainMedianMS != nil && row.BranchMedianMS != nil && *row.MainMedianMS > 0 {
				d := 100 * (*row.BranchMedianMS - *row.MainMedianMS) / *row.MainMedianMS
				row.DeltaPct = &d
				row.Change = classifyDelta(d)
				switch row.Change {
				case "slower":
					out.Slower++
				case "faster":
					out.Faster++
				default:
					out.Unchanged++
				}
			} else {
				row.Change = "unchanged"
				out.Unchanged++
			}
		}
		out.Rows = append(out.Rows, row)
	}
	for key, mr := range mainByKey {
		if _, ok := branchByKey[key]; ok {
			continue
		}
		row := model.MainComparisonRow{
			Lang:       mr.Lang,
			Version:    mr.Version,
			Program:    mr.Program,
			MainStatus: mr.Status,
			Change:     "removed",
		}
		if mr.MedianWallMS > 0 {
			v := mr.MedianWallMS
			row.MainMedianMS = &v
		}
		out.Removed++
		out.Rows = append(out.Rows, row)
	}
	return out
}

func classifyDelta(deltaPct float64) string {
	if math.Abs(deltaPct) < 1 {
		return "unchanged"
	}
	if deltaPct > 0 {
		return "slower"
	}
	return "faster"
}

func indexRows(rows []model.ReportRow) map[string]model.ReportRow {
	m := make(map[string]model.ReportRow, len(rows))
	for _, r := range rows {
		m[rowKey(r.Lang, r.Version, r.Program)] = r
	}
	return m
}
