package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"metascope/internal/core/diff"
	"metascope/internal/model"
)

// ViewMode enumerates the top-level application modes.
const (
	ModeInspect = 0
	ModeDiff    = 1
	ModeBatch   = 2
)

// InspectTab enumerates tabs inside the Inspect view.
const (
	TabOverview = 0
	TabAllTags  = 1
	TabAI       = 2
	TabPrivacy  = 3
	TabRaw      = 4
)

// AppState holds all UI-thread-owned state for MetaScope.
type AppState struct {
	Mode       int
	InspectTab int

	// Loaded media queue
	Items        []*model.MediaMetadata
	SelectedIdx  int
	Thumbnails   map[string]*ui.Bitmap // UI-thread reference map to decoded bitmaps
	GroupOpen    map[string]bool       // Collapsible state for metadata groups

	// Search & filter state (All Tags tab)
	SearchQuery  string
	SelectedGrp  string // "" = all
	ShowRawValue bool

	// Cached filtered groups to avoid per-frame string scanning
	cachedFilterKey string
	cachedGroups    []model.MetadataGroup

	// Privacy clean options
	CleanPreset     model.CleanPreset
	CleanKeepICC    bool
	CleanOverwrite  bool
	CleanBackup     bool
	LastCleanReport string

	// Diff view state
	DiffIdxA        int
	DiffIdxB        int
	DiffOnlyChanges bool
	DiffIgnoreFile  bool
	DiffResult      *model.DiffResult

	// Batch view state
	BatchProgress   model.BatchProgress
	BatchFilterMode int // 0=All, 1=HasGPS, 2=HasAI, 3=Video

	// Settings modal & feedback
	SettingsOpen bool
	Config       Config
	StatusText   string
	RawJSONCache string
	RawJSONPath  string
}

// NewAppState initializes default UI state.
func NewAppState(cfg Config) *AppState {
	return &AppState{
		SelectedIdx:     -1,
		Thumbnails:      make(map[string]*ui.Bitmap),
		GroupOpen:       make(map[string]bool),
		CleanPreset:     model.PresetSocialShare,
		CleanKeepICC:    cfg.KeepICC,
		DiffIdxA:        0,
		DiffIdxB:        1,
		DiffOnlyChanges: true,
		DiffIgnoreFile:  true,
		Config:          cfg,
		StatusText:      "就绪 · 拖拽图片或视频到窗口即可开始检视",
	}
}

// Current returns the currently selected MediaMetadata, or nil.
func (s *AppState) Current() *model.MediaMetadata {
	if s.SelectedIdx < 0 || s.SelectedIdx >= len(s.Items) {
		return nil
	}
	return s.Items[s.SelectedIdx]
}

// FilteredGroups returns the cached search/group-filtered metadata groups for the current item.
func (s *AppState) FilteredGroups() []model.MetadataGroup {
	cur := s.Current()
	if cur == nil {
		return nil
	}
	key := fmt.Sprintf("%s|%d|%s|%s|%t", cur.FilePath, cur.TotalEntries(), s.SearchQuery, s.SelectedGrp, s.ShowRawValue)
	if key == s.cachedFilterKey {
		return s.cachedGroups
	}

	q := strings.ToLower(strings.TrimSpace(s.SearchQuery))
	var out []model.MetadataGroup
	for _, g := range cur.Groups {
		if s.SelectedGrp != "" && g.ID != s.SelectedGrp {
			continue
		}
		if q == "" {
			out = append(out, g)
			continue
		}
		var matched []model.MetadataEntry
		for _, e := range g.Entries {
			val := e.Value
			if s.ShowRawValue && e.RawValue != "" {
				val = e.RawValue
			}
			if strings.Contains(strings.ToLower(e.Key), q) ||
				strings.Contains(strings.ToLower(e.Label), q) ||
				strings.Contains(strings.ToLower(val), q) ||
				strings.Contains(strings.ToLower(g.Name), q) {
				matched = append(matched, e)
			}
		}
		if len(matched) > 0 {
			out = append(out, model.MetadataGroup{
				ID:      g.ID,
				Name:    g.Name,
				Entries: matched,
			})
		}
	}

	s.cachedFilterKey = key
	s.cachedGroups = out
	return out
}

// RecomputeDiff recalculates DiffResult for the selected pair of files.
func (s *AppState) RecomputeDiff() {
	if len(s.Items) < 2 {
		s.DiffResult = nil
		return
	}
	if s.DiffIdxA < 0 || s.DiffIdxA >= len(s.Items) {
		s.DiffIdxA = 0
	}
	if s.DiffIdxB < 0 || s.DiffIdxB >= len(s.Items) {
		s.DiffIdxB = 1
	}
	s.DiffResult = diff.Compare([]*model.MediaMetadata{s.Items[s.DiffIdxA], s.Items[s.DiffIdxB]}, s.DiffIgnoreFile)
}
