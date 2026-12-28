package report

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/gtsteffaniak/benchmark/harness/internal/model"
)

// SiteOptions configures publishing site/data/report.json.
type SiteOptions struct {
	RepoRoot string
	Report   model.Report
	Main     bool
	Branch   string
	Ref      string
	Baseline *model.Report // latest main report (required when !Main)
}

// PublishSite writes report.json with build provenance and optional main comparison.
func PublishSite(opts SiteOptions) (model.Report, error) {
	rep := opts.Report
	if rep.Schema == "" {
		rep.Schema = model.SchemaReport
	}
	rep.Build = &model.BuildProv{Branch: opts.Branch, Ref: opts.Ref, IsMain: opts.Main}
	if opts.Main {
		rep.ComparisonToMain = nil
	} else if opts.Baseline != nil {
		AttachMainComparison(&rep, opts.Baseline)
	}
	path := filepath.Join(opts.RepoRoot, "site", "data", "report.json")
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return rep, err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return rep, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return rep, err
	}
	return rep, os.Rename(tmp, path)
}

// LoadReportFile reads a report.v1 JSON document.
func LoadReportFile(path string) (model.Report, error) {
	var rep model.Report
	data, err := os.ReadFile(path)
	if err != nil {
		return rep, err
	}
	if err := json.Unmarshal(data, &rep); err != nil {
		return rep, err
	}
	return rep, nil
}