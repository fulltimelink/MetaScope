package privacy

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"metascope/internal/model"
	"metascope/internal/platform"
)

// CleanFile strips metadata from srcPath according to opts and writes the result
// atomically to the output path (non-destructive copy by default).
func CleanFile(srcPath string, opts model.CleanOptions) (*model.CleanResult, error) {
	srcData, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, fmt.Errorf("read source file: %w", err)
	}

	keepICC := opts.KeepICC
	if opts.Preset == model.PresetSocialShare {
		keepICC = true
	}

	var cleaned []byte
	var removed int

	switch {
	case len(srcData) >= 3 && srcData[0] == 0xFF && srcData[1] == 0xD8 && srcData[2] == 0xFF:
		cleaned, removed, err = StripJPEG(srcData, keepICC)
	case len(srcData) >= 8 && bytes.Equal(srcData[:8], pngSignature):
		cleaned, removed, err = StripPNG(srcData, keepICC)
	default:
		ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(srcPath), "."))
		return nil, fmt.Errorf("L1 纯 Go 脱敏暂仅支持 JPEG/PNG，当前格式 %s 需要配置 ExifTool 引擎", ext)
	}
	if err != nil {
		return nil, err
	}

	outPath := opts.OutputPath
	if opts.Overwrite {
		outPath = srcPath
	} else if outPath == "" {
		outPath = platform.DefaultCleanOutputPath(srcPath)
	}

	if err := platform.WriteFileAtomic(outPath, cleaned, opts.Overwrite && opts.CreateBackup); err != nil {
		return nil, err
	}

	return &model.CleanResult{
		SourcePath:   srcPath,
		OutputPath:   outPath,
		OriginalSize: int64(len(srcData)),
		CleanedSize:  int64(len(cleaned)),
		RemovedTags:  removed,
		EngineUsed:   "builtin",
	}, nil
}
