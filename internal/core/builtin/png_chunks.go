package builtin

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
)

var pngSig = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

// PNGChunkInfo holds extracted PNG text chunks and color profile name.
type PNGChunkInfo struct {
	TextChunks map[string]string
	ICCName    string
	HasSRGB    bool
}

// ReadPNGChunks scans a PNG file for tEXt, zTXt, iTXt, iCCP, and sRGB chunks.
func ReadPNGChunks(r io.ReadSeeker) (*PNGChunkInfo, error) {
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	var sig [8]byte
	if _, err := io.ReadFull(r, sig[:]); err != nil {
		return nil, err
	}
	if !bytes.Equal(sig[:], pngSig) {
		return nil, nil
	}

	info := &PNGChunkInfo{
		TextChunks: make(map[string]string),
	}

	var hdr [8]byte
	for {
		if _, err := io.ReadFull(r, hdr[:]); err != nil {
			break
		}
		length := int64(binary.BigEndian.Uint32(hdr[:4]))
		ctype := string(hdr[4:8])

		// Protect against malformed / huge chunks (> 16MB text chunk)
		const maxChunk = 16 * 1024 * 1024
		switch ctype {
		case "tEXt", "zTXt", "iTXt", "iCCP":
			if length > 0 && length <= maxChunk {
				data := make([]byte, length)
				if _, err := io.ReadFull(r, data); err != nil {
					return info, nil
				}
				switch ctype {
				case "tEXt":
					parsePNGtEXt(data, info.TextChunks)
				case "zTXt":
					parsePNGzTXt(data, info.TextChunks)
				case "iTXt":
					parsePNGiTXt(data, info.TextChunks)
				case "iCCP":
					if idx := bytes.IndexByte(data, 0); idx > 0 {
						info.ICCName = string(data[:idx])
					}
				}
				// Skip 4-byte CRC
				if _, err := r.Seek(4, io.SeekCurrent); err != nil {
					return info, nil
				}
				continue
			}
		case "sRGB":
			info.HasSRGB = true
		case "IEND":
			return info, nil
		}

		// Skip chunk payload + 4-byte CRC
		if _, err := r.Seek(length+4, io.SeekCurrent); err != nil {
			break
		}
	}

	return info, nil
}

func parsePNGtEXt(data []byte, dst map[string]string) {
	idx := bytes.IndexByte(data, 0)
	if idx <= 0 || idx+1 >= len(data) {
		return
	}
	key := string(data[:idx])
	val := string(data[idx+1:])
	dst[key] = val
}

func parsePNGzTXt(data []byte, dst map[string]string) {
	idx := bytes.IndexByte(data, 0)
	if idx <= 0 || idx+2 >= len(data) {
		return
	}
	key := string(data[:idx])
	// byte idx+1 is compression method (0 = zlib)
	if data[idx+1] != 0 {
		return
	}
	zr, err := zlib.NewReader(bytes.NewReader(data[idx+2:]))
	if err != nil {
		return
	}
	defer zr.Close()
	decompressed, err := io.ReadAll(io.LimitReader(zr, 8*1024*1024))
	if err != nil {
		return
	}
	dst[key] = string(decompressed)
}

func parsePNGiTXt(data []byte, dst map[string]string) {
	idx := bytes.IndexByte(data, 0)
	if idx <= 0 || idx+3 >= len(data) {
		return
	}
	key := string(data[:idx])
	compFlag := data[idx+1]
	compMethod := data[idx+2]
	rest := data[idx+3:]

	// Language tag (null-terminated)
	langEnd := bytes.IndexByte(rest, 0)
	if langEnd < 0 || langEnd+1 >= len(rest) {
		return
	}
	rest = rest[langEnd+1:]

	// Translated keyword (null-terminated)
	transEnd := bytes.IndexByte(rest, 0)
	if transEnd < 0 || transEnd+1 > len(rest) {
		return
	}
	textBytes := rest[transEnd+1:]

	if compFlag == 1 && compMethod == 0 {
		zr, err := zlib.NewReader(bytes.NewReader(textBytes))
		if err != nil {
			return
		}
		defer zr.Close()
		decompressed, err := io.ReadAll(io.LimitReader(zr, 8*1024*1024))
		if err != nil {
			return
		}
		dst[key] = string(decompressed)
		return
	}
	dst[key] = string(textBytes)
}
