package model

// BatchItem represents a single file row inside the batch scan table.
type BatchItem struct {
	FilePath string         `json:"file_path"`
	FileName string         `json:"file_name"`
	Metadata *MediaMetadata `json:"metadata,omitempty"`
	Error    string         `json:"error,omitempty"`
	Selected bool           `json:"selected"`
}

// BatchProgress reports live progress of an asynchronous directory scan.
type BatchProgress struct {
	Running   bool   `json:"running"`
	Total     int    `json:"total"`
	Completed int    `json:"completed"`
	Failed    int    `json:"failed"`
	Current   string `json:"current,omitempty"`
}
