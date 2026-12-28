package model

import "time"

const (
	SchemaManifest = "manifest/v1"
	SchemaTrial    = "trial/v1"
	SchemaReport   = "report/v1"
)

type Manifest struct {
	Schema    string          `json:"schema"`
	ID        string          `json:"id"`
	CreatedAt time.Time       `json:"created_at"`
	RepoRoot  string          `json:"repo_root"`
	Profile   string          `json:"profile"`
	Git       GitInfo         `json:"git"`
	Matrix    []MatrixCell    `json:"matrix"`
	Paths     ManifestPaths   `json:"paths,omitempty"`
	Reason    string          `json:"reason,omitempty"`
}

type GitInfo struct {
	Commit string `json:"commit"`
	Branch string `json:"branch"`
	Dirty  bool   `json:"dirty,omitempty"`
}

type MatrixCell struct {
	Lang       string  `json:"lang"`
	Version    string  `json:"version"`
	Program    string  `json:"program"`
	Tier       int     `json:"tier,omitempty"`
	WorkUnits  float64 `json:"work_units,omitempty"`
	TimeoutSec int     `json:"timeout_sec,omitempty"`
}

type ManifestPaths struct {
	ResultsDir  string `json:"results_dir,omitempty"`
	FixturesDir string `json:"fixtures_dir,omitempty"`
	BundlePath  string `json:"bundle_path,omitempty"`
}

type Trial struct {
	Schema     string    `json:"schema"`
	ManifestID string    `json:"manifest_id"`
	TrialIndex int       `json:"trial_index"`
	Lang       string    `json:"lang"`
	Version    string    `json:"version"`
	Program    string    `json:"program"`
	Profile    string    `json:"profile,omitempty"`
	Status     string    `json:"status"`
	Timing     Timing    `json:"timing"`
	Verify     *Verify   `json:"verify,omitempty"`
	Stats      *Stats    `json:"stats,omitempty"`
	Error      string    `json:"error,omitempty"`
	RecordedAt time.Time `json:"recorded_at,omitempty"`
}

type Timing struct {
	WallNS []int64 `json:"wall_ns"`
	UserNS []int64 `json:"user_ns,omitempty"`
	SysNS  []int64 `json:"sys_ns,omitempty"`
}

type Verify struct {
	OK             bool   `json:"ok,omitempty"`
	ResultLine     string `json:"result_line,omitempty"`
	ExpectedSHA256 string `json:"expected_sha256,omitempty"`
	Message        string `json:"message,omitempty"`
}

type Stats struct {
	MedianWallNS int64   `json:"median_wall_ns,omitempty"`
	P95WallNS    int64   `json:"p95_wall_ns,omitempty"`
	CV           float64 `json:"cv,omitempty"`
}

type Report struct {
	Schema           string          `json:"schema"`
	GeneratedAt      time.Time       `json:"generated_at"`
	ManifestID       string          `json:"manifest_id"`
	Profile          string          `json:"profile"`
	PrevManifestID   string          `json:"prev_manifest_id,omitempty"`
	Summary          ReportSummary   `json:"summary"`
	Rows             []ReportRow     `json:"rows"`
	Redaction        *Redaction      `json:"redaction,omitempty"`
	Build            *BuildProv      `json:"build,omitempty"`
	ComparisonToMain *MainComparison `json:"comparison_to_main,omitempty"`
}

// BuildProv records which git ref produced this published report.
type BuildProv struct {
	Branch string `json:"branch,omitempty"`
	Ref    string `json:"ref,omitempty"`
	IsMain bool   `json:"is_main,omitempty"`
}

// MainComparison highlights branch (or preview) diffs vs latest main.
type MainComparison struct {
	BaselineManifestID  string               `json:"baseline_manifest_id"`
	BaselineGeneratedAt time.Time            `json:"baseline_generated_at"`
	BaselineBranch      string               `json:"baseline_branch"`
	ComparedAt          time.Time            `json:"compared_at"`
	Added               int                  `json:"added,omitempty"`
	Removed             int                  `json:"removed,omitempty"`
	StatusChanges       int                  `json:"status_changes,omitempty"`
	Faster              int                  `json:"faster,omitempty"`
	Slower              int                  `json:"slower,omitempty"`
	Unchanged           int                  `json:"unchanged,omitempty"`
	Rows                []MainComparisonRow  `json:"rows,omitempty"`
}

type MainComparisonRow struct {
	Lang           string   `json:"lang"`
	Version        string   `json:"version"`
	Program        string   `json:"program"`
	Change         string   `json:"change"`
	MainStatus     string   `json:"main_status,omitempty"`
	BranchStatus   string   `json:"branch_status,omitempty"`
	MainMedianMS   *float64 `json:"main_median_wall_ms,omitempty"`
	BranchMedianMS *float64 `json:"branch_median_wall_ms,omitempty"`
	DeltaPct       *float64 `json:"delta_pct,omitempty"`
}

type ReportSummary struct {
	Trials            int     `json:"trials"`
	Passed            int     `json:"passed"`
	Failed            int     `json:"failed"`
	Noisy             int     `json:"noisy,omitempty"`
	ControlDriftRatio float64 `json:"control_drift_ratio,omitempty"`
}

type ReportRow struct {
	Lang          string  `json:"lang"`
	Version       string  `json:"version"`
	Program       string  `json:"program"`
	Status        string  `json:"status"`
	MedianWallMS  float64 `json:"median_wall_ms"`
	P95WallMS     float64 `json:"p95_wall_ms,omitempty"`
	DeltaPct      float64 `json:"delta_pct,omitempty"`
	CILowPct      float64 `json:"ci_low_pct,omitempty"`
	CIHighPct     float64 `json:"ci_high_pct,omitempty"`
	Redacted      bool    `json:"redacted,omitempty"`
}

type Redaction struct {
	Host  bool `json:"host,omitempty"`
	Paths bool `json:"paths,omitempty"`
}