package platform

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// WriteFileAtomic writes data from r to targetPath atomically using a temporary
// file in the same directory. If createBackup is true and targetPath exists,
// a .bak copy is created first.
func WriteFileAtomic(targetPath string, data []byte, createBackup bool) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".metascope-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	if createBackup {
		if _, err := os.Stat(targetPath); err == nil {
			if err := copyFile(targetPath, targetPath+".bak"); err != nil {
				return fmt.Errorf("create backup: %w", err)
			}
		}
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		// On Windows, Rename over an existing file can fail in some cases; remove & retry.
		if removeErr := os.Remove(targetPath); removeErr == nil {
			if retryErr := os.Rename(tmpPath, targetPath); retryErr == nil {
				cleanup = false
				return nil
			}
		}
		return fmt.Errorf("atomic rename: %w", err)
	}
	cleanup = false
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

// DefaultCleanOutputPath generates a non-destructive copy path next to srcPath,
// e.g. photo.jpg -> photo_clean.jpg.
func DefaultCleanOutputPath(srcPath string) string {
	ext := filepath.Ext(srcPath)
	base := srcPath[:len(srcPath)-len(ext)]
	candidate := base + "_clean" + ext
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate
	}
	for i := 1; i < 1000; i++ {
		c := fmt.Sprintf("%s_clean_%d%s", base, i, ext)
		if _, err := os.Stat(c); os.IsNotExist(err) {
			return c
		}
	}
	return candidate
}
