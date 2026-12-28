package report_test

import (
	"testing"
	"time"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/model"
	"github.com/gtsteffaniak/benchmark/harness/internal/report"
)

func TestGenerateWithPrevDelta(t *testing.T) {
	prev := &model.Report{
		ManifestID: "prev",
		Rows: []model.ReportRow{{
			Lang: "go", Version: "1.22.12", Program: "01-hello-startup",
			MedianWallMS: 10,
		}},
	}
	trials := []model.Trial{{
		Status:  "ok",
		Lang:    "go",
		Version: "1.22.12",
		Program: "01-hello-startup",
		Timing:  model.Timing{WallNS: []int64{12_000_000}},
	}}
	man := model.Manifest{ID: "m1", Profile: "verify", CreatedAt: time.Now()}
	rep := report.Generate(report.Options{
		Manifest:   man,
		Profile:    config.Profile{},
		Trials:     trials,
		PrevReport: prev,
		RedactHost: true,
	})
	if rep.Rows[0].DeltaPct <= 0 {
		t.Fatalf("delta %v", rep.Rows[0].DeltaPct)
	}
	if rep.Redaction == nil || !rep.Redaction.Host {
		t.Fatal("expected redaction")
	}
}