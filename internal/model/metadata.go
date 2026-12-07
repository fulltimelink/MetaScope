package model

import "time"

// MediaType classifies a media file at a high level.
type MediaType string

const (
	MediaTypeImage   MediaType = "image"
	MediaTypeVideo   MediaType = "video"
	MediaTypeRAW     MediaType = "raw"
	MediaTypeUnknown MediaType = "unknown"
)

// MediaMetadata is the unified metadata representation produced by L1/L2 engines.
type MediaMetadata struct {
	FilePath      string          `json:"file_path"`
	FileName      string          `json:"file_name"`
	FileSize      int64           `json:"file_size"`
	ModTime       time.Time       `json:"mod_time"`
	MediaType     MediaType       `json:"media_type"`
	Format        string          `json:"format"`        // JPEG, PNG, WebP, MP4, MOV, MKV, ...
	EngineSource  string          `json:"engine_source"` // "builtin", "exiftool", "ffprobe", "hybrid"
	ParseDuration time.Duration   `json:"parse_duration"`
	Warnings      []string        `json:"warnings,omitempty"`

	Summary MediaSummary    `json:"summary"`
	Groups  []MetadataGroup `json:"groups"`
	AI      *AIMetadata     `json:"ai,omitempty"`
	Privacy PrivacyReport   `json:"privacy"`
}

// MediaSummary holds high-frequency fields surfaced in cards and batch tables.
type MediaSummary struct {
	Width        int     `json:"width,omitempty"`
	Height       int     `json:"height,omitempty"`
	Orientation  int     `json:"orientation,omitempty"`
	DurationSec  float64 `json:"duration_sec,omitempty"`
	FPS          float64 `json:"fps,omitempty"`
	VideoCodec   string  `json:"video_codec,omitempty"`
	AudioCodec   string  `json:"audio_codec,omitempty"`
	CameraMake   string  `json:"camera_make,omitempty"`
	CameraModel  string  `json:"camera_model,omitempty"`
	LensModel    string  `json:"lens_model,omitempty"`
	ExposureTime string  `json:"exposure_time,omitempty"`
	FNumber      string  `json:"f_number,omitempty"`
	ISO          string  `json:"iso,omitempty"`
	FocalLength  string  `json:"focal_length,omitempty"`
	TakenAt      string  `json:"taken_at,omitempty"`
	Software     string  `json:"software,omitempty"`
	ColorProfile string  `json:"color_profile,omitempty"`
	HasGPS       bool    `json:"has_gps"`
	Latitude     float64 `json:"latitude,omitempty"`
	Longitude    float64 `json:"longitude,omitempty"`
}

// MetadataGroup groups related metadata entries (e.g. File, EXIF, GPS, Video).
type MetadataGroup struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Entries []MetadataEntry `json:"entries"`
}

// MetadataEntry represents a single metadata field.
type MetadataEntry struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Value       string `json:"value"`
	RawValue    string `json:"raw_value,omitempty"`
	Editable    bool   `json:"editable,omitempty"`
	PrivacyRisk bool   `json:"privacy_risk,omitempty"`
}

// TotalEntries returns the total number of entries across all groups.
func (m *MediaMetadata) TotalEntries() int {
	if m == nil {
		return 0
	}
	total := 0
	for _, g := range m.Groups {
		total += len(g.Entries)
	}
	return total
}

// ExposureSummary returns a compact string like "1/250s · f/1.8 · ISO 100".
func (s MediaSummary) ExposureSummary() string {
	var parts []string
	if s.ExposureTime != "" {
		parts = append(parts, s.ExposureTime)
	}
	if s.FNumber != "" {
		parts = append(parts, s.FNumber)
	}
	if s.ISO != "" {
		parts = append(parts, "ISO "+s.ISO)
	}
	if s.FocalLength != "" {
		parts = append(parts, s.FocalLength)
	}
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += " · "
		}
		out += p
	}
	return out
}
