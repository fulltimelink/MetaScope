package model

// PrivacySeverity classifies the sensitivity level of a detected metadata field.
type PrivacySeverity string

const (
	SeverityLow    PrivacySeverity = "low"
	SeverityMedium PrivacySeverity = "medium"
	SeverityHigh   PrivacySeverity = "high"
)

// PrivacyReport summarizes privacy-sensitive fields detected in a media file.
type PrivacyReport struct {
	HasRisk  bool             `json:"has_risk"`
	Findings []PrivacyFinding `json:"findings,omitempty"`
}

// PrivacyFinding describes one sensitive field detected during scanning.
type PrivacyFinding struct {
	Group    string          `json:"group"`
	Key      string          `json:"key"`
	Label    string          `json:"label"`
	Value    string          `json:"value"`
	Severity PrivacySeverity `json:"severity"`
	Reason   string          `json:"reason,omitempty"`
}

// CleanPreset defines predefined metadata stripping policies.
type CleanPreset string

const (
	PresetGPSOnly      CleanPreset = "gps_only"
	PresetSocialShare  CleanPreset = "social_share"  // Strip EXIF/GPS/XMP/IPTC/AI, keep ICC & Orientation
	PresetFullStrip    CleanPreset = "full_strip"    // Strip all non-essential metadata chunks
)

// CleanOptions configures a metadata stripping operation.
type CleanOptions struct {
	Preset          CleanPreset `json:"preset"`
	KeepICC         bool        `json:"keep_icc"`
	KeepOrientation bool        `json:"keep_orientation"`
	Overwrite       bool        `json:"overwrite"`
	CreateBackup    bool        `json:"create_backup"`
	OutputPath      string      `json:"output_path,omitempty"`
}

// CleanResult reports the outcome of a metadata stripping operation.
type CleanResult struct {
	SourcePath   string `json:"source_path"`
	OutputPath   string `json:"output_path"`
	OriginalSize int64  `json:"original_size"`
	CleanedSize  int64  `json:"cleaned_size"`
	RemovedTags  int    `json:"removed_tags"`
	EngineUsed   string `json:"engine_used"`
}
