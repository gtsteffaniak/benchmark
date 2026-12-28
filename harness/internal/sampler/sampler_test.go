package sampler_test

import (
	"math/rand"
	"testing"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/sampler"
)

func TestMedianP95CV(t *testing.T) {
	ns := []int64{100, 200, 300, 400, 500}
	if sampler.Median(ns) != 300 {
		t.Fatalf("median")
	}
	if sampler.P95(ns) != 500 {
		t.Fatalf("p95")
	}
	if sampler.CV(ns) <= 0 {
		t.Fatal("cv")
	}
}

func TestNoiseWarn(t *testing.T) {
	warn := 0.01
	pol := config.NoisePolicy{Policy: "warn", CVWarnAbove: &warn}
	ns := []int64{1, 100, 1, 100}
	res := sampler.CheckNoise(ns, pol)
	if !res.Noisy {
		t.Fatal("expected noisy warn")
	}
}

func TestBootstrapCI(t *testing.T) {
	treated := []int64{110, 105, 108}
	control := []int64{100, 100, 100}
	lo, hi := sampler.BootstrapRatioCI(treated, control, 200, 0.95, rand.New(rand.NewSource(1)))
	if lo <= 0 || hi <= 0 || lo > hi {
		t.Fatalf("ci %v %v", lo, hi)
	}
}

func TestInterleaveSchedule(t *testing.T) {
	cells := []string{"a", "b", "c"}
	prof := config.Profile{Interleave: true, Rounds: 2}
	s := sampler.Schedule(cells, prof)
	if len(s) != 6 {
		t.Fatalf("len %d", len(s))
	}
}