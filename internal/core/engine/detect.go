package engine

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"

	"metascope/internal/model"
)

// FormatInfo describes the sniffed file format and high-level media type.
type FormatInfo struct {
	Format    string          // e.g. "JPEG", "PNG", "WebP", "MP4", "MOV", "MKV", "WebM", "RAW"
	MediaType model.MediaType // image, video, raw, unknown
}

// DetectFormat inspects magic bytes first and falls back to file extension.
func DetectFormat(path string) (FormatInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return FormatInfo{Format: "UNKNOWN", MediaType: model.MediaTypeUnknown}, err
	}
	defer f.Close()

	var header [64]byte
	n, err := io.ReadFull(f, header[:])
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return FormatInfo{Format: "UNKNOWN", MediaType: model.MediaTypeUnknown}, err
	}
	buf := header[:n]
	ext := strings.ToLower(filepath.Ext(path))

	// JPEG
	if len(buf) >= 3 && buf[0] == 0xFF && buf[1] == 0xD8 && buf[2] == 0xFF {
		return FormatInfo{Format: "JPEG", MediaType: model.MediaTypeImage}, nil
	}
	// PNG
	if len(buf) >= 8 && bytes.Equal(buf[:8], []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}) {
		return FormatInfo{Format: "PNG", MediaType: model.MediaTypeImage}, nil
	}
	// GIF
	if len(buf) >= 6 && (bytes.HasPrefix(buf, []byte("GIF87a")) || bytes.HasPrefix(buf, []byte("GIF89a"))) {
		return FormatInfo{Format: "GIF", MediaType: model.MediaTypeImage}, nil
	}
	// WebP (RIFF....WEBP)
	if len(buf) >= 12 && bytes.Equal(buf[:4], []byte("RIFF")) && bytes.Equal(buf[8:12], []byte("WEBP")) {
		return FormatInfo{Format: "WebP", MediaType: model.MediaTypeImage}, nil
	}
	// AVI (RIFF....AVI )
	if len(buf) >= 12 && bytes.Equal(buf[:4], []byte("RIFF")) && bytes.Equal(buf[8:12], []byte("AVI ")) {
		return FormatInfo{Format: "AVI", MediaType: model.MediaTypeVideo}, nil
	}
	// BMP
	if len(buf) >= 2 && buf[0] == 'B' && buf[1] == 'M' {
		return FormatInfo{Format: "BMP", MediaType: model.MediaTypeImage}, nil
	}
	// TIFF / DNG / CR2 / NEF / ARW (II*\0 or MM\0*)
	if len(buf) >= 4 && ((buf[0] == 'I' && buf[1] == 'I' && buf[2] == 0x2A && buf[3] == 0x00) ||
		(buf[0] == 'M' && buf[1] == 'M' && buf[2] == 0x00 && buf[3] == 0x2A)) {
		if isRAWExt(ext) {
			return FormatInfo{Format: strings.ToUpper(strings.TrimPrefix(ext, ".")), MediaType: model.MediaTypeRAW}, nil
		}
		return FormatInfo{Format: "TIFF", MediaType: model.MediaTypeImage}, nil
	}
	// EBML: MKV / WebM
	if len(buf) >= 4 && bytes.Equal(buf[:4], []byte{0x1A, 0x45, 0xDF, 0xA3}) {
		if ext == ".webm" || bytes.Contains(buf, []byte("webm")) {
			return FormatInfo{Format: "WebM", MediaType: model.MediaTypeVideo}, nil
		}
		return FormatInfo{Format: "MKV", MediaType: model.MediaTypeVideo}, nil
	}
	// ISO BMFF (ftyp at offset 4): MP4 / MOV / HEIC / AVIF / CR3
	if len(buf) >= 12 && bytes.Equal(buf[4:8], []byte("ftyp")) {
		brand := string(buf[8:12])
		switch brand {
		case "heic", "heix", "hevc", "hevx", "mif1", "msf1":
			return FormatInfo{Format: "HEIC", MediaType: model.MediaTypeImage}, nil
		case "avif", "avis":
			return FormatInfo{Format: "AVIF", MediaType: model.MediaTypeImage}, nil
		case "crx ":
			return FormatInfo{Format: "CR3", MediaType: model.MediaTypeRAW}, nil
		case "qt  ":
			return FormatInfo{Format: "MOV", MediaType: model.MediaTypeVideo}, nil
		default:
			if ext == ".mov" {
				return FormatInfo{Format: "MOV", MediaType: model.MediaTypeVideo}, nil
			}
			if ext == ".m4v" {
				return FormatInfo{Format: "M4V", MediaType: model.MediaTypeVideo}, nil
			}
			return FormatInfo{Format: "MP4", MediaType: model.MediaTypeVideo}, nil
		}
	}

	// Extension fallback
	switch ext {
	case ".jpg", ".jpeg":
		return FormatInfo{Format: "JPEG", MediaType: model.MediaTypeImage}, nil
	case ".png":
		return FormatInfo{Format: "PNG", MediaType: model.MediaTypeImage}, nil
	case ".webp":
		return FormatInfo{Format: "WebP", MediaType: model.MediaTypeImage}, nil
	case ".gif":
		return FormatInfo{Format: "GIF", MediaType: model.MediaTypeImage}, nil
	case ".tif", ".tiff":
		return FormatInfo{Format: "TIFF", MediaType: model.MediaTypeImage}, nil
	case ".heic", ".heif":
		return FormatInfo{Format: "HEIC", MediaType: model.MediaTypeImage}, nil
	case ".avif":
		return FormatInfo{Format: "AVIF", MediaType: model.MediaTypeImage}, nil
	case ".mp4", ".m4v":
		return FormatInfo{Format: "MP4", MediaType: model.MediaTypeVideo}, nil
	case ".mov":
		return FormatInfo{Format: "MOV", MediaType: model.MediaTypeVideo}, nil
	case ".mkv":
		return FormatInfo{Format: "MKV", MediaType: model.MediaTypeVideo}, nil
	case ".webm":
		return FormatInfo{Format: "WebM", MediaType: model.MediaTypeVideo}, nil
	case ".avi":
		return FormatInfo{Format: "AVI", MediaType: model.MediaTypeVideo}, nil
	}
	if isRAWExt(ext) {
		return FormatInfo{Format: strings.ToUpper(strings.TrimPrefix(ext, ".")), MediaType: model.MediaTypeRAW}, nil
	}

	return FormatInfo{Format: "UNKNOWN", MediaType: model.MediaTypeUnknown}, nil
}

func isRAWExt(ext string) bool {
	switch ext {
	case ".dng", ".cr2", ".cr3", ".nef", ".arw", ".orf", ".raf", ".rw2", ".pef", ".srw":
		return true
	default:
		return false
	}
}

// IsSupportedMediaExt quickly checks if a file extension is a supported media type for folder scanning.
func IsSupportedMediaExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".tif", ".tiff", ".bmp",
		".heic", ".heif", ".avif",
		".dng", ".cr2", ".cr3", ".nef", ".arw", ".orf", ".raf", ".rw2",
		".mp4", ".mov", ".m4v", ".mkv", ".webm", ".avi":
		return true
	default:
		return false
	}
}
