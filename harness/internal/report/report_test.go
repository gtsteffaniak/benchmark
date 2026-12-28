package report_test

import (
	"math"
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

func TestGenerateProgramWeightAndAggregates(t *testing.T) {
	programs := &config.ProgramsFile{
		Programs: []config.Program{
			{ID: "01-hello-startup", Category: "smoke"},
			{ID: "20-full-finale", Category: "finale", Weight: 2},
		},
	}
	trials := []model.Trial{
		{Lang: "go", Program: "01-hello-startup", Status: "ok", Timing: model.Timing{WallNS: []int64{10_000_000}}},
		{Lang: "go", Program: "20-full-finale", Status: "ok", Timing: model.Timing{WallNS: []int64{100_000_000}}},
	}
	rep := report.Generate(report.Options{Manifest: model.Manifest{ID: "m"}, Trials: trials, Programs: programs})
	if len(rep.Programs) != 2 || rep.Programs[1].Weight != 2 {
		t.Fatalf("programs catalog: %+v", rep.Programs)
	}
	for _, row := range rep.Rows {
		if row.Program == "20-full-finale" && row.Weight != 2 {
			t.Fatalf("row weight %+v", row)
		}
	}
	if len(rep.LangAggregates) != 1 {
		t.Fatalf("lang aggregates %+v", rep.LangAggregates)
	}
	want := report.WeightedGeometricMean([]float64{10, 100}, []float64{1, 2})
	if math.Abs(rep.LangAggregates[0].WeightedGeoRuntimeMS-want) > 1e-6 {
		t.Fatalf("geo %v want %v", rep.LangAggregates[0].WeightedGeoRuntimeMS, want)
	}
}

func TestMeasuredProcessTime(t *testing.T) {
	var trials []model.Trial
	for _, lang := range []string{"java", "go"} {
		for _, prog := range []string{"01-hello-startup", "03-binary-trees"} {
			wall := int64(82_000_000)
			if prog == "01-hello-startup" {
				wall = 316_000_000
			}
			trials = append(trials, model.Trial{
				Lang: lang, Program: prog, Status: "ok",
				Timing: model.Timing{WallNS: []int64{wall, 900_000_000, wall},
					UserNS: []int64{0, 0, 500000}, SysNS: []int64{500000, 500000, 0}},
			})
		}
	}
	rep := report.Generate(report.Options{Trials: trials})
	for _, row := range rep.Rows {
		if row.MedianCPUMS != 0.5 || row.TrialCount != 3 {
			t.Fatalf("incorrect samples: %+v", row)
		}
		if row.Program == "01-hello-startup" {
			if row.StartupMS != 316 {
				t.Fatalf("startup: %+v", row)
			}
		} else if row.MedianWallMS != 82 || row.StartupMS != 0 {
			t.Fatalf("unexpected startup adjustment: %+v", row)
		}
	}
}
