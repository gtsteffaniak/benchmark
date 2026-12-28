package sampler

import (
	"math"
	"math/rand"
	"sort"

	"github.com/gtsteffaniak/benchmark/harness/internal/config"
)

// Schedule builds interleaved round order when enabled.
func Schedule(cells []string, profile config.Profile) []string {
	if !profile.Interleave || len(cells) <= 1 {
		out := make([]string, len(cells))
		copy(out, cells)
		return out
	}
	out := make([]string, 0, len(cells)*profile.Rounds)
	for r := 0; r < profile.Rounds; r++ {
		round := append([]string(nil), cells...)
		if r%2 == 1 {
			for i, j := 0, len(round)-1; i < j; i, j = i+1, j-1 {
				round[i], round[j] = round[j], round[i]
			}
		}
		out = append(out, round...)
	}
	return out
}

func Median(ns []int64) int64 {
	if len(ns) == 0 {
		return 0
	}
	cp := append([]int64(nil), ns...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	m := len(cp) / 2
	if len(cp)%2 == 0 {
		return (cp[m-1] + cp[m]) / 2
	}
	return cp[m]
}

func P95(ns []int64) int64 {
	if len(ns) == 0 {
		return 0
	}
	cp := append([]int64(nil), ns...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	idx := int(math.Ceil(0.95*float64(len(cp)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}

func CV(ns []int64) float64 {
	if len(ns) < 2 {
		return 0
	}
	var sum float64
	for _, v := range ns {
		sum += float64(v)
	}
	mean := sum / float64(len(ns))
	if mean == 0 {
		return 0
	}
	var varSum float64
	for _, v := range ns {
		d := float64(v) - mean
		varSum += d * d
	}
	return math.Sqrt(varSum/float64(len(ns)-1)) / mean
}

type NoiseResult struct {
	Noisy   bool
	Message string
}

func CheckNoise(ns []int64, policy config.NoisePolicy) NoiseResult {
	cv := CV(ns)
	if policy.Policy == "ignore" {
		return NoiseResult{}
	}
	if policy.CVWarnAbove != nil && policy.Policy == "warn" && cv > *policy.CVWarnAbove {
		return NoiseResult{Noisy: true, Message: "cv above warn threshold"}
	}
	if policy.CVRejectAbove != nil && policy.Policy == "reject" && cv > *policy.CVRejectAbove {
		return NoiseResult{Noisy: true, Message: "cv above reject threshold"}
	}
	return NoiseResult{}
}

// BootstrapRatioCI estimates CI for ratio treated/control using log-normal bootstrap.
func BootstrapRatioCI(treated, control []int64, resamples int, confidence float64, rng *rand.Rand) (low, high float64) {
	if len(treated) == 0 || len(control) == 0 || resamples <= 0 {
		return 0, 0
	}
	alpha := 1 - confidence
	ratios := make([]float64, resamples)
	for i := 0; i < resamples; i++ {
		t := treated[rng.Intn(len(treated))]
		c := control[rng.Intn(len(control))]
		if c == 0 {
			continue
		}
		ratios[i] = float64(t) / float64(c)
	}
	sort.Float64s(ratios)
	lo := int(math.Floor(alpha / 2 * float64(resamples)))
	hi := int(math.Ceil((1-alpha/2)*float64(resamples))) - 1
	if lo < 0 {
		lo = 0
	}
	if hi >= len(ratios) {
		hi = len(ratios) - 1
	}
	return ratios[lo], ratios[hi]
}

func ControlDriftRatio(controlSamples []int64, baseline int64) float64 {
	if baseline <= 0 || len(controlSamples) == 0 {
		return 0
	}
	m := float64(Median(controlSamples))
	return math.Abs(m-float64(baseline)) / float64(baseline)
}