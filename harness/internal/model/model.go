package model

import "time"

const (
	SchemaManifest = "manifest/v1"
	SchemaTrial    = "trial/v1"
	SchemaReport   = "report/v1"
)

type Manifest struct {
	Schema      string            `json:"schema"`
	ID          string            `json:"id"`
	CreatedAt   time.Time         `json:"created_at"`
	FinishedAt  time.Time         `json:"finished_at,omitempty"`
	RepoRoot    string            `json:"repo_root"`
	Profile     string            `json:"profile"`
	Git         GitInfo           `json:"git"`
	Matrix      []MatrixCell      `json:"matrix"`
	Paths       ManifestPaths     `json:"paths,omitempty"`
	Reason      string            `json:"reason,omitempty"`
	Host        *HostEnvironment  `json:"host,omitempty"`
	Protocol    *RunProtocol      `json:"protocol,omitempty"`
}

// HostEnvironment is captured when a run finishes (see hostinfo package).
type HostEnvironment struct {
	CPUModel           string  `json:"cpu_model,omitempty"`
	CPUCores           int     `json:"cpu_cores,omitempty"`
	RAMGiB             float64 `json:"ram_gib,omitempty"`
	OS                 string  `json:"os,omitempty"`
	Kernel             string  `json:"kernel,omitempty"`
	ContainerCPUs      int     `json:"container_cpus,omitempty"`
	ContainerMemoryGiB float64 `json:"container_memory_gib,omitempty"`
	NetworkIsolated    bool    `json:"network_isolated,omitempty"`
}

// RunProtocol records harness sampling / isolation settings for the manifest profile.
type RunProtocol struct {
	SamplesPerTrial int  `json:"samples_per_trial,omitempty"`
	Trials          int  `json:"trials,omitempty"`
	Rounds          int  `json:"rounds,omitempty"`
	WarmupRounds    int  `json:"warmup_rounds,omitempty"`
	Interleave      bool `json:"interleave,omitempty"`
	DeterminismOK   bool `json:"determinism_ok,omitempty"`
	Driver          string `json:"driver,omitempty"`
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
	WallNS        []int64 `json:"wall_ns"`
	UserNS        []int64 `json:"user_ns,omitempty"`
	SysNS         []int64 `json:"sys_ns,omitempty"`
	StartupWallNS  int64 `json:"startup_wall_ns,omitempty"`
	ImportSetupNS  int64 `json:"import_setup_ns,omitempty"`
	BuildWallNS    int64 `json:"build_wall_ns,omitempty"`
	ArtifactBytes  int64 `json:"artifact_bytes,omitempty"`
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
	Build            *BuildProv        `json:"build,omitempty"`
	ComparisonToMain *MainComparison   `json:"comparison_to_main,omitempty"`
	Host             *HostEnvironment  `json:"host,omitempty"`
	Protocol         *RunProtocol      `json:"protocol,omitempty"`
	Programs         []ReportProgram   `json:"programs,omitempty"`
	Toolchains       []ReportToolchain `json:"toolchains,omitempty"`
	LangAggregates   []LangAggregate   `json:"lang_aggregates,omitempty"`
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
	Trials              int     `json:"trials"`
	Passed              int     `json:"passed"`
	Failed              int     `json:"failed"`
	Noisy               int     `json:"noisy,omitempty"`
	ControlDriftRatio   float64 `json:"control_drift_ratio,omitempty"`
	CellsRun            int     `json:"cells_run,omitempty"`
	Workloads           int     `json:"workloads,omitempty"`
	ToolchainsMeasured  int     `json:"toolchains_measured,omitempty"`
	ToolchainsPlanned   int     `json:"toolchains_planned,omitempty"`
	ElapsedSec          float64 `json:"elapsed_sec,omitempty"`
	RunStartedAt        time.Time `json:"run_started_at,omitempty"`
	RunFinishedAt       time.Time `json:"run_finished_at,omitempty"`
	DeterminismOK       bool      `json:"determinism_ok,omitempty"`
	GitCommit           string    `json:"git_commit,omitempty"`
}

type ReportProgram struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Tier     int    `json:"tier,omitempty"`
	Weight   int    `json:"weight,omitempty"`
}

type LangAggregate struct {
	Lang                  string  `json:"lang"`
	WeightedMeanRuntimeMS float64 `json:"weighted_mean_runtime_ms,omitempty"`
	WeightedGeoRuntimeMS  float64 `json:"weighted_geo_runtime_ms,omitempty"`
}

type ReportToolchain struct {
	Lang         string `json:"lang"`
	VersionID    string `json:"version_id"`
	DisplayLabel string `json:"display_label"`
	MajorOrder   int    `json:"major_order"`
	Measured     bool   `json:"measured"`
	VerifyPin    bool   `json:"verify_pin,omitempty"`
	Preview      bool   `json:"preview,omitempty"`
	ExactVersion string `json:"exact_version,omitempty"`
}

type ReportRow struct {
	Lang            string  `json:"lang"`
	Version         string  `json:"version"`
	VersionLabel    string  `json:"version_label,omitempty"`
	Program         string  `json:"program"`
	Category        string  `json:"category,omitempty"`
	Weight          int     `json:"weight,omitempty"`
	Status          string  `json:"status"`
	MedianWallMS    float64 `json:"median_wall_ms"`
	P95WallMS       float64 `json:"p95_wall_ms,omitempty"`
	MedianCPUMS     float64 `json:"median_cpu_ms,omitempty"`
	StartupMS       float64 `json:"startup_ms,omitempty"`
	MedianUserMS    float64 `json:"median_user_ms,omitempty"`
	MedianSysMS     float64 `json:"median_sys_ms,omitempty"`
	CPUPct          float64 `json:"cpu_pct,omitempty"`
	ImportSetupMS   float64 `json:"import_setup_ms,omitempty"`
	BuildDevMS      float64 `json:"build_dev_ms,omitempty"`
	ArtifactDevKB   float64 `json:"artifact_dev_kb,omitempty"`
	ArtifactRelKB   float64 `json:"artifact_rel_kb,omitempty"`
	TrialCount      int     `json:"trial_count,omitempty"`
	Deterministic   bool    `json:"deterministic,omitempty"`
	DeltaPct        float64 `json:"delta_pct,omitempty"`
	CILowPct        float64 `json:"ci_low_pct,omitempty"`
	CIHighPct       float64 `json:"ci_high_pct,omitempty"`
	Redacted        bool    `json:"redacted,omitempty"`
}

type Redaction struct {
	Host  bool `json:"host,omitempty"`
	Paths bool `json:"paths,omitempty"`
}