package app

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds persisted user preferences.
type Config struct {
	EngineMode   string `json:"engine_mode"` // "auto" or "builtin_only"
	ExifToolPath string `json:"exiftool_path"`
	FFprobePath  string `json:"ffprobe_path"`
	MapProvider  string `json:"map_provider"` // "osm", "google", "amap"
	KeepICC      bool   `json:"keep_icc"`
}

// DefaultConfig returns sensible default settings.
func DefaultConfig() Config {
	return Config{
		EngineMode:  "auto",
		MapProvider: "osm",
		KeepICC:     true,
	}
}

func configFilePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "MetaScope", "config.json"), nil
}

// LoadConfig loads Config from disk or returns DefaultConfig if absent.
func LoadConfig() Config {
	cfg := DefaultConfig()
	p, err := configFilePath()
	if err != nil {
		return cfg
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, &cfg)
	if cfg.EngineMode == "" {
		cfg.EngineMode = "auto"
	}
	if cfg.MapProvider == "" {
		cfg.MapProvider = "osm"
	}
	return cfg
}

// SaveConfig writes Config to disk.
func SaveConfig(cfg Config) error {
	p, err := configFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}
