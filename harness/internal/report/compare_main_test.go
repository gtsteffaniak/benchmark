package report_test

import (
	"testing"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/model"
	"github.com/gtsteffaniak/benchmark/harness/internal/report"
)

func TestCompareToMainStatusAndDelta(t *testing.T) {
	main := model.Report{
		ManifestID:  "main-1",
		GeneratedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Rows: []model.ReportRow{
			{Lang: "go", Version: "1.22.12", Program: "01-hello-startup", Status: "ok", MedianWallMS: 10},
			{Lang: "go", Version: "1.22.12", Program: "02-cli-arg-parser", Status: "ok", MedianWallMS: 100},
		},
	}
	branch := model.Report{
		ManifestID: "branch-1",
		Rows: []model.ReportRow{
			{Lang: "go", Version: "1.22.12", Program: "01-hello-startup", Status: "ok", MedianWallMS: 11},
			{Lang: "go", Version: "1.22.12", Program: "03-binary-trees", Status: "ok", MedianWallMS: 50},
		},
	}
	cmp := report.CompareToMain(main, branch)
	if cmp.Removed != 1 || cmp.Added != 1 {
		t.Fatalf("added/removed got %d/%d", cmp.Added, cmp.Removed)
	}
	if cmp.Slower != 1 {
		t.Fatalf("expected slower=1 got %d", cmp.Slower)
	}
}