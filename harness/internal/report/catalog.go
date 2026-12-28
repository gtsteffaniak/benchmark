package report

import (
	"github.com/gtsteffaniak/benchmark/harness/internal/config"
	"github.com/gtsteffaniak/benchmark/harness/internal/model"
)

func BuildToolchainCatalog(tc config.ToolchainsFile, measured map[string]bool) []model.ReportToolchain {
	out := make([]model.ReportToolchain, 0, 40)
	for lang, spec := range tc.Languages {
		for _, ver := range spec.Versions {
			key := lang + "|" + ver.ID
			out = append(out, model.ReportToolchain{
				Lang:         lang,
				VersionID:    ver.ID,
				DisplayLabel: MajorDisplayLabel(lang, ver.ID),
				MajorOrder:   VersionSortKey(lang, ver.ID),
				Measured:     measured[key],
				VerifyPin:    ver.VerifyPin,
				Preview:      ver.Preview,
				ExactVersion: ver.ID,
			})
		}
	}
	return out
}

// FilterMeasuredToolchains keeps only toolchains present in the manifest results.
func FilterMeasuredToolchains(in []model.ReportToolchain) []model.ReportToolchain {
	out := make([]model.ReportToolchain, 0, len(in))
	for _, t := range in {
		if t.Measured {
			out = append(out, t)
		}
	}
	return out
}

func BuildProgramCatalog(programs config.ProgramsFile) []model.ReportProgram {
	out := make([]model.ReportProgram, 0, len(programs.Programs))
	for _, p := range programs.Programs {
		w := config.EffectiveWeight(p)
		out = append(out, model.ReportProgram{
			ID:       p.ID,
			Category: p.Category,
			Tier:     p.Tier,
			Weight:   w,
		})
	}
	return out
}

func programCategory(programs *config.ProgramsFile, id string) string {
	if programs == nil {
		return ""
	}
	if p, ok := config.ProgramByID(programs, id); ok {
		return p.Category
	}
	return ""
}