package external

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"

	"metascope/internal/model"
	"metascope/internal/platform"
)

// ToolStatus reports whether optional L2 tools (ExifTool, FFprobe) are available.
type ToolStatus struct {
	ExifToolPath string
	FFprobePath  string
}

// LocateTools probes configured paths or system PATH for exiftool and ffprobe.
func LocateTools(customExifTool, customFFprobe string) ToolStatus {
	st := ToolStatus{}
	if customExifTool != "" {
		if p, err := exec.LookPath(customExifTool); err == nil {
			st.ExifToolPath = p
		}
	}
	if st.ExifToolPath == "" {
		if p, err := exec.LookPath("exiftool"); err == nil {
			st.ExifToolPath = p
		}
	}

	if customFFprobe != "" {
		if p, err := exec.LookPath(customFFprobe); err == nil {
			st.FFprobePath = p
		}
	}
	if st.FFprobePath == "" {
		if p, err := exec.LookPath("ffprobe"); err == nil {
			st.FFprobePath = p
		}
	}
	return st
}

// ParseWithExifTool invokes exiftool in JSON mode to retrieve deep metadata groups.
func ParseWithExifTool(ctx context.Context, exiftoolPath, filePath string) ([]model.MetadataGroup, error) {
	if exiftoolPath == "" {
		return nil, nil
	}
	tctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	cmd := platform.CommandContext(tctx, exiftoolPath, "-json", "-G1", "-a", "-s", "-coordFormat", "%.6f", filePath)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("exiftool exec: %w", err)
	}

	var rows []map[string]any
	if err := json.Unmarshal(out, &rows); err != nil || len(rows) == 0 {
		return nil, fmt.Errorf("exiftool parse json: %w", err)
	}

	groupMap := make(map[string]*model.MetadataGroup)
	for k, v := range rows[0] {
		if k == "SourceFile" {
			continue
		}
		groupName := "ExifTool"
		tagKey := k
		if idx := strings.Index(k, ":"); idx > 0 {
			groupName = k[:idx]
			tagKey = k[idx+1:]
		}
		valStr := strings.TrimSpace(fmt.Sprint(v))
		if valStr == "" {
			continue
		}
		gid := "l2_" + strings.ToLower(groupName)
		g, ok := groupMap[gid]
		if !ok {
			g = &model.MetadataGroup{ID: gid, Name: groupName + " (ExifTool)"}
			groupMap[gid] = g
		}
		g.Entries = append(g.Entries, model.MetadataEntry{
			Key:      tagKey,
			Label:    tagKey,
			Value:    valStr,
			RawValue: valStr,
		})
	}

	ids := make([]string, 0, len(groupMap))
	for id := range groupMap {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	groups := make([]model.MetadataGroup, 0, len(ids))
	for _, id := range ids {
		g := groupMap[id]
		sort.Slice(g.Entries, func(i, j int) bool { return g.Entries[i].Key < g.Entries[j].Key })
		groups = append(groups, *g)
	}
	return groups, nil
}
