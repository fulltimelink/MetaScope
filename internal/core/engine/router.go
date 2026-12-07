package engine

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"metascope/internal/core/builtin"
	"metascope/internal/core/external"
	"metascope/internal/core/privacy"
	"metascope/internal/model"
)

// Router orchestrates L1 built-in parsing and optional L2 external tool enrichment.
type Router struct {
	Tools external.ToolStatus
	Mode  string // "auto" or "builtin_only"
}

// NewRouter creates an Engine Router and probes for optional L2 tools.
func NewRouter(mode, customExifTool, customFFprobe string) *Router {
	if mode == "" {
		mode = "auto"
	}
	return &Router{
		Mode:  mode,
		Tools: external.LocateTools(customExifTool, customFFprobe),
	}
}

// ParseL1 executes the fast, zero-dependency pure-Go parser and privacy scanner.
func (r *Router) ParseL1(path string) (*model.MediaMetadata, error) {
	info, err := DetectFormat(path)
	if err != nil {
		return nil, err
	}

	var meta *model.MediaMetadata
	switch info.Format {
	case "MP4", "MOV", "M4V":
		meta, err = builtin.ParseMP4(path, info.Format)
	case "MKV", "WebM":
		meta, err = builtin.ParseMKV(path, info.Format)
	case "JPEG", "PNG", "WebP", "GIF", "TIFF", "BMP", "HEIC", "AVIF", "DNG", "CR2", "NEF", "ARW", "PEF":
		meta, err = builtin.ParseImage(path, info.Format, info.MediaType)
	default:
		// For RAW or unsupported L1 containers, still return file-level metadata
		meta, err = parseFallbackFile(path, info)
	}
	if err != nil {
		return nil, err
	}

	privacy.Scan(meta)
	return meta, nil
}

// EnrichL2 augments an L1 MediaMetadata with L2 ExifTool fields when available.
func (r *Router) EnrichL2(ctx context.Context, meta *model.MediaMetadata) (*model.MediaMetadata, bool) {
	if r.Mode == "builtin_only" || r.Tools.ExifToolPath == "" || meta == nil {
		return meta, false
	}

	extraGroups, err := external.ParseWithExifTool(ctx, r.Tools.ExifToolPath, meta.FilePath)
	if err != nil || len(extraGroups) == 0 {
		return meta, false
	}

	// Clone shallow copy so UI snapshots stay immutable
	merged := *meta
	merged.Groups = append([]model.MetadataGroup(nil), meta.Groups...)

	existingKeys := make(map[string]bool)
	for _, g := range merged.Groups {
		for _, e := range g.Entries {
			existingKeys[strings.ToLower(e.Key)] = true
		}
	}

	for _, eg := range extraGroups {
		var novel []model.MetadataEntry
		for _, e := range eg.Entries {
			if !existingKeys[strings.ToLower(e.Key)] {
				novel = append(novel, e)
				existingKeys[strings.ToLower(e.Key)] = true
			}
		}
		if len(novel) > 0 {
			eg.Entries = novel
			merged.Groups = append(merged.Groups, eg)
		}
	}

	merged.EngineSource = "hybrid"
	privacy.Scan(&merged)
	return &merged, true
}

func parseFallbackFile(path string, info FormatInfo) (*model.MediaMetadata, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	return &model.MediaMetadata{
		FilePath:      path,
		FileName:      st.Name(),
		FileSize:      st.Size(),
		ModTime:       st.ModTime(),
		MediaType:     info.MediaType,
		Format:        info.Format,
		EngineSource:  "builtin",
		ParseDuration: time.Millisecond,
		Warnings:      []string{fmt.Sprintf("格式 %s 需配置 L2 ExifTool/FFprobe 以获取深度字段", info.Format)},
		Groups: []model.MetadataGroup{
			{
				ID:   "file",
				Name: "文件信息 (File)",
				Entries: []model.MetadataEntry{
					{Key: "FileName", Label: "文件名", Value: st.Name(), RawValue: st.Name()},
					{Key: "Format", Label: "文件格式", Value: info.Format, RawValue: info.Format},
					{Key: "FileSize", Label: "文件大小", Value: fmt.Sprintf("%d B", st.Size()), RawValue: fmt.Sprintf("%d", st.Size())},
				},
			},
		},
	}, nil
}
