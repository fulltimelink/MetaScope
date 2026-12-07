package external

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// LocateTools probes configured file/directory paths or system PATH for exiftool and ffprobe.
func LocateTools(customExifTool, customFFprobe string) ToolStatus {
	return ToolStatus{
		ExifToolPath: resolveToolPath(customExifTool, []string{"exiftool.exe", "exiftool(-k).exe", "exiftool"}),
		FFprobePath:  resolveToolPath(customFFprobe, []string{"ffprobe.exe", "ffprobe"}),
	}
}

func resolveToolPath(custom string, candidates []string) string {
	custom = strings.TrimSpace(custom)
	if custom != "" {
		if st, err := os.Stat(custom); err == nil {
			if !st.IsDir() {
				return custom
			}
			for _, name := range candidates {
				cand := filepath.Join(custom, name)
				if cst, err := os.Stat(cand); err == nil && !cst.IsDir() {
					return cand
				}
			}
		} else if p, err := exec.LookPath(custom); err == nil {
			return p
		}
	}
	for _, name := range candidates {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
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
