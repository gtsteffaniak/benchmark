package report

import (
	"math"

	"github.com/gtsteffaniak/benchmark/harness/internal/model"
)

// WeightedArithmeticMean computes sum(w*v)/sum(w); returns 0 if no valid samples.
func WeightedArithmeticMean(values, weights []float64) float64 {
	if len(values) != len(weights) || len(values) == 0 {
		return 0
	}
	var sum, wsum float64
	for i, v := range values {
		w := weights[i]
		if w <= 0 || v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		sum += w * v
		wsum += w
	}
	if wsum == 0 {
		return 0
	}
	return sum / wsum
}

// WeightedGeometricMean computes exp(sum(w*log(v))/sum(w)); returns 0 if no valid samples.
func WeightedGeometricMean(values, weights []float64) float64 {
	if len(values) != len(weights) || len(values) == 0 {
		return 0
	}
	var logSum, wsum float64
	for i, v := range values {
		w := weights[i]
		if w <= 0 || v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		logSum += w * math.Log(v)
		wsum += w
	}
	if wsum == 0 {
		return 0
	}
	return math.Exp(logSum / wsum)
}

func BuildLangAggregates(rows []model.ReportRow) []model.LangAggregate {
	byLang := map[string][]model.ReportRow{}
	for _, row := range rows {
		if row.Status != "ok" && row.Status != "noisy" {
			continue
		}
		if row.MedianWallMS <= 0 {
			continue
		}
		byLang[row.Lang] = append(byLang[row.Lang], row)
	}
	out := make([]model.LangAggregate, 0, len(byLang))
	for lang, rs := range byLang {
		vals := make([]float64, 0, len(rs))
		weights := make([]float64, 0, len(rs))
		for _, r := range rs {
			w := float64(r.Weight)
			if w < 1 {
				w = 1
			}
			vals = append(vals, r.MedianWallMS)
			weights = append(weights, w)
		}
		agg := model.LangAggregate{
			Lang:                  lang,
			WeightedMeanRuntimeMS: WeightedArithmeticMean(vals, weights),
			WeightedGeoRuntimeMS:  WeightedGeometricMean(vals, weights),
		}
		out = append(out, agg)
	}
	return out
}