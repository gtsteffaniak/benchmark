package report_test

import (
	"math"
	"testing"

	"github.com/gtsteffaniak/benchmark/harness/internal/model"
	"github.com/gtsteffaniak/benchmark/harness/internal/report"
)

func TestWeightedGeometricMeanFinaleDoubleWeight(t *testing.T) {
	// Two programs: generic 10ms weight 1, finale 100ms weight 2.
	// Unweighted geo = sqrt(10*100)=31.62; weighted geo = exp((ln10 + 2*ln100)/3)=46.42
	got := report.WeightedGeometricMean(
		[]float64{10, 100},
		[]float64{1, 2},
	)
	want := math.Exp((math.Log(10) + 2*math.Log(100)) / 3)
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("weighted geo = %v want %v", got, want)
	}
}

func TestBuildLangAggregatesUsesRowWeight(t *testing.T) {
	rows := []model.ReportRow{
		{Lang: "go", Program: "01-hello-startup", Status: "ok", MedianWallMS: 10, Weight: 1},
		{Lang: "go", Program: "20-full-finale", Status: "ok", MedianWallMS: 100, Weight: 2},
	}
	aggs := report.BuildLangAggregates(rows)
	if len(aggs) != 1 {
		t.Fatalf("aggs = %d", len(aggs))
	}
	want := report.WeightedGeometricMean([]float64{10, 100}, []float64{1, 2})
	if math.Abs(aggs[0].WeightedGeoRuntimeMS-want) > 1e-9 {
		t.Fatalf("geo = %v want %v", aggs[0].WeightedGeoRuntimeMS, want)
	}
}