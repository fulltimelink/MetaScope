package privacy

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

var pngSignature = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

// StripPNG losslessly removes metadata chunks (eXIf, tEXt, zTXt, iTXt, tIME, etc.)
// from a PNG file while preserving all pixel-critical chunks and optionally ICC/color chunks.
func StripPNG(data []byte, keepICC bool) ([]byte, int, error) {
	if len(data) < 8 || !bytes.Equal(data[:8], pngSignature) {
		return nil, 0, errors.New("not a valid PNG file")
	}

	var out bytes.Buffer
	out.Grow(len(data))
	out.Write(pngSignature)

	pos := 8
	removed := 0

	for pos < len(data) {
		if pos+8 > len(data) {
			return nil, 0, errors.New("truncated PNG chunk header")
		}
		chunkLen := int(binary.BigEndian.Uint32(data[pos : pos+4]))
		chunkType := string(data[pos+4 : pos+8])
		totalLen := 4 + 4 + chunkLen + 4 // len + type + data + crc
		if chunkLen < 0 || pos+totalLen > len(data) {
			return nil, 0, fmt.Errorf("invalid PNG chunk %q length %d", chunkType, chunkLen)
		}

		keep := isCriticalPNGChunk(chunkType)
		if !keep {
			switch chunkType {
			case "tRNS", "bKGD", "pHYs", "acTL", "fcTL", "fdAT":
				keep = true
			case "iCCP", "sRGB", "gAMA", "cHRM":
				keep = keepICC
			}
		}

		if keep {
			out.Write(data[pos : pos+totalLen])
		} else {
			removed++
		}

		pos += totalLen
		if chunkType == "IEND" {
			break
		}
	}

	return out.Bytes(), removed, nil
}

func isCriticalPNGChunk(chunkType string) bool {
	if len(chunkType) != 4 {
		return false
	}
	// Per PNG spec, bit 5 of the first byte is 0 (uppercase) for critical chunks (IHDR, PLTE, IDAT, IEND).
	return chunkType[0] >= 'A' && chunkType[0] <= 'Z'
}
