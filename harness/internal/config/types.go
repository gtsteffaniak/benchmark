package config

type ToolchainsFile struct {
	Schema   string                 `yaml:"schema"`
	Clang    ClangConfig            `yaml:"clang"`
	Languages map[string]LangConfig `yaml:"languages"`
}

type ClangConfig struct {
	Enabled bool `yaml:"enabled"`
}

type LangConfig struct {
	Driver   string           `yaml:"driver"`
	Versions []VersionEntry   `yaml:"versions"`
}

type VersionEntry struct {
	ID           string   `yaml:"id"`
	Probe        []string `yaml:"probe,omitempty"`
	ExpectPrefix string   `yaml:"expect_prefix,omitempty"`
	Channel      string   `yaml:"channel,omitempty"`
	Derived      bool     `yaml:"derived,omitempty"`
	Preview      bool     `yaml:"preview,omitempty"`
	VerifyPin    bool     `yaml:"verify_pin,omitempty"`
	Dockerfile   string   `yaml:"dockerfile,omitempty"`
	Image        string   `yaml:"image,omitempty"`
	HomeEnv      string   `yaml:"home_env,omitempty"`
	Binary       string   `yaml:"binary,omitempty"`
}

type ProfilesFile struct {
	Schema   string             `yaml:"schema"`
	Defaults ProfileDefaults    `yaml:"defaults"`
	Profiles map[string]Profile `yaml:"profiles"`
}

type ProfileDefaults struct {
	WarmupRounds   int    `yaml:"warmup_rounds"`
	ControlProgram string `yaml:"control_program"`
	ControlLang    string `yaml:"control_lang"`
	ControlVersion string `yaml:"control_version"`
}

type Profile struct {
	Description     string          `yaml:"description"`
	SamplesPerTrial int             `yaml:"samples_per_trial"`
	Trials          int             `yaml:"trials"`
	Rounds          int             `yaml:"rounds"`
	Interleave      bool            `yaml:"interleave"`
	IncludeControls bool            `yaml:"include_controls"`
	Bootstrap       *BootstrapSpec  `yaml:"bootstrap,omitempty"`
	Noise           NoisePolicy     `yaml:"noise"`
	Thresholds      ThresholdPolicy `yaml:"thresholds"`
}

type BootstrapSpec struct {
	Resamples  int     `yaml:"resamples"`
	Confidence float64 `yaml:"confidence"`
}

type NoisePolicy struct {
	Policy          string   `yaml:"policy"`
	CVWarnAbove     *float64 `yaml:"cv_warn_above,omitempty"`
	CVRejectAbove   *float64 `yaml:"cv_reject_above,omitempty"`
	MadRejectAbove  *float64 `yaml:"mad_reject_above,omitempty"`
}

type ThresholdPolicy struct {
	WallMsP95Max         *float64 `yaml:"wall_ms_p95_max"`
	ControlDriftRatioMax *float64 `yaml:"control_drift_ratio_max"`
}

type ProgramsFile struct {
	Schema   string    `yaml:"schema"`
	Programs []Program `yaml:"programs"`
}

type Program struct {
	ID         string       `yaml:"id"`
	Category   string       `yaml:"category"`
	Tier       int          `yaml:"tier"`
	Weight     int          `yaml:"weight,omitempty"`
	WorkUnits  float64      `yaml:"work_units"`
	TimeoutSec int          `yaml:"timeout_sec"`
	Verify     VerifyConfig `yaml:"verify"`
}

// EffectiveWeight returns program scoring weight (default 1 when omitted or invalid).
func EffectiveWeight(p Program) int {
	if p.Weight < 1 {
		return 1
	}
	return p.Weight
}

type VerifyConfig struct {
	Mode      string  `yaml:"mode"`
	Tolerance float64 `yaml:"tolerance"`
}