package model

// DiffStatus classifies the comparison state of a metadata field across files.
type DiffStatus string

const (
	DiffUnchanged DiffStatus = "unchanged"
	DiffModified  DiffStatus = "modified"
	DiffAdded     DiffStatus = "added"   // Missing in baseline (file 0), present in others
	DiffRemoved   DiffStatus = "removed" // Present in baseline (file 0), missing in others
)

// DiffRow represents a single aligned metadata key across compared files.
type DiffRow struct {
	GroupID   string     `json:"group_id"`
	GroupName string     `json:"group_name"`
	Key       string     `json:"key"`
	Label     string     `json:"label"`
	Values    []string   `json:"values"` // Indexed by file order; "" if absent
	Present   []bool     `json:"present"`
	Status    DiffStatus `json:"status"`
}

// DiffResult holds the complete multi-file comparison result.
type DiffResult struct {
	FileNames     []string  `json:"file_names"`
	FilePaths     []string  `json:"file_paths"`
	Rows          []DiffRow `json:"rows"`
	ModifiedCount int       `json:"modified_count"`
	AddedCount    int       `json:"added_count"`
	RemovedCount  int       `json:"removed_count"`
	SameCount     int       `json:"same_count"`
}
