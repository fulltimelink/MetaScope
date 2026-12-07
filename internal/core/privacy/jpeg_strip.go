package privacy

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

// StripJPEG losslessly removes metadata segments from a JPEG byte stream without
// re-encoding pixel entropy data. It optionally preserves ICC_PROFILE (APP2).
func StripJPEG(data []byte, keepICC bool) ([]byte, int, error) {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return nil, 0, errors.New("not a valid JPEG file")
	}

	var out bytes.Buffer
	out.Grow(len(data))
	out.Write([]byte{0xFF, 0xD8}) // SOI

	pos := 2
	removed := 0

	for pos < len(data) {
		// Find marker prefix 0xFF
		if data[pos] != 0xFF {
			return nil, 0, fmt.Errorf("unexpected JPEG byte 0x%02X at offset %d", data[pos], pos)
		}
		for pos < len(data) && data[pos] == 0xFF {
			pos++
		}
		if pos >= len(data) {
			break
		}
		marker := data[pos]
		pos++

		// EOI (End of Image)
		if marker == 0xD9 {
			out.Write([]byte{0xFF, 0xD9})
			break
		}
		// Standalone markers (RST0..RST7, TEM)
		if (marker >= 0xD0 && marker <= 0xD7) || marker == 0x01 {
			out.Write([]byte{0xFF, marker})
			continue
		}

		// SOS (Start of Scan): copy the rest of the stream verbatim (entropy-coded image data + EOI)
		if marker == 0xDA {
			out.Write([]byte{0xFF, 0xDA})
			out.Write(data[pos:])
			break
		}

		if pos+2 > len(data) {
			return nil, 0, errors.New("truncated JPEG segment length")
		}
		segLen := int(binary.BigEndian.Uint16(data[pos : pos+2]))
		if segLen < 2 || pos+segLen > len(data) {
			return nil, 0, fmt.Errorf("invalid JPEG segment length %d at offset %d", segLen, pos)
		}
		payload := data[pos+2 : pos+segLen]

		drop := false
		switch {
		case marker == 0xE1: // APP1: EXIF / XMP
			drop = true
		case marker == 0xE2: // APP2: ICC_PROFILE or FlashPix
			if keepICC && bytes.HasPrefix(payload, []byte("ICC_PROFILE\x00")) {
				drop = false
			} else {
				drop = true
			}
		case marker >= 0xE3 && marker <= 0xEF: // APP3..APP15 (IPTC APP13, Adobe APP14, etc.)
			// Keep Adobe APP14 if CMYK/YCCK color transform marker is present
			if marker == 0xEE && bytes.HasPrefix(payload, []byte("Adobe")) {
				drop = false
			} else {
				drop = true
			}
		case marker == 0xFE: // COM (comment)
			drop = true
		}

		if drop {
			removed++
		} else {
			out.Write([]byte{0xFF, marker})
			out.Write(data[pos : pos+segLen])
		}
		pos += segLen
	}

	return out.Bytes(), removed, nil
}
