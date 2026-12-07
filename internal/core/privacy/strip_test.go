package privacy

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"metascope/internal/model"
)

func TestStripPNGRoundTrip(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	img.Set(0, 0, color.RGBA{R: 255, G: 100, B: 50, A: 255})

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}

	// Inject a tEXt metadata chunk right before IEND
	raw := buf.Bytes()
	iendIdx := bytes.Index(raw, []byte("IEND")) - 4
	textChunk := buildPNGChunk("tEXt", []byte("parameters\x00secret prompt Steps: 20"))
	withMeta := append(append([]byte{}, raw[:iendIdx]...), textChunk...)
	withMeta = append(withMeta, raw[iendIdx:]...)

	cleaned, removed, err := StripPNG(withMeta, true)
	if err != nil {
		t.Fatalf("StripPNG failed: %v", err)
	}
	if removed != 1 {
		t.Fatalf("expected 1 removed chunk, got %d", removed)
	}
	if bytes.Contains(cleaned, []byte("secret prompt")) {
		t.Fatal("cleaned PNG still contains stripped tEXt payload")
	}

	// Verify pixels remain intact
	decoded, err := png.Decode(bytes.NewReader(cleaned))
	if err != nil {
		t.Fatalf("decoded cleaned PNG failed: %v", err)
	}
	if decoded.Bounds().Dx() != 16 || decoded.Bounds().Dy() != 16 {
		t.Fatalf("unexpected bounds: %v", decoded.Bounds())
	}
}

func TestStripJPEGRoundTrip(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	img.Set(1, 1, color.RGBA{R: 10, G: 200, B: 30, A: 255})

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}

	// Inject an APP1 EXIF-like segment and COM segment right after SOI (FF D8)
	raw := buf.Bytes()
	app1 := buildJPEGSegment(0xE1, []byte("Exif\x00\x00FakeGPSData"))
	com := buildJPEGSegment(0xFE, []byte("PrivateComment"))
	withMeta := append([]byte{0xFF, 0xD8}, app1...)
	withMeta = append(withMeta, com...)
	withMeta = append(withMeta, raw[2:]...)

	cleaned, removed, err := StripJPEG(withMeta, true)
	if err != nil {
		t.Fatalf("StripJPEG failed: %v", err)
	}
	if removed != 2 {
		t.Fatalf("expected 2 removed segments, got %d", removed)
	}
	if bytes.Contains(cleaned, []byte("FakeGPSData")) || bytes.Contains(cleaned, []byte("PrivateComment")) {
		t.Fatal("cleaned JPEG still contains stripped metadata")
	}

	// Verify image decodes cleanly
	decoded, err := jpeg.Decode(bytes.NewReader(cleaned))
	if err != nil {
		t.Fatalf("decoded cleaned JPEG failed: %v", err)
	}
	if decoded.Bounds().Dx() != 16 || decoded.Bounds().Dy() != 16 {
		t.Fatalf("unexpected bounds: %v", decoded.Bounds())
	}
}

func TestPrivacyScan(t *testing.T) {
	m := &model.MediaMetadata{
		Groups: []model.MetadataGroup{
			{
				ID:   "gps",
				Name: "GPS",
				Entries: []model.MetadataEntry{
					{Key: "GPSLatitude", Label: "GPSLatitude", Value: "31.2304"},
				},
			},
			{
				ID:   "exif",
				Name: "EXIF",
				Entries: []model.MetadataEntry{
					{Key: "SerialNumber", Label: "SerialNumber", Value: "SN-998877"},
				},
			},
		},
	}
	Scan(m)
	if !m.Privacy.HasRisk || len(m.Privacy.Findings) != 2 {
		t.Fatalf("expected 2 privacy findings, got %+v", m.Privacy)
	}
}

func buildPNGChunk(ctype string, payload []byte) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, uint32(len(payload)))
	b.WriteString(ctype)
	b.Write(payload)
	crc := crc32.ChecksumIEEE(append([]byte(ctype), payload...))
	_ = binary.Write(&b, binary.BigEndian, crc)
	return b.Bytes()
}

func buildJPEGSegment(marker byte, payload []byte) []byte {
	var b bytes.Buffer
	b.Write([]byte{0xFF, marker})
	_ = binary.Write(&b, binary.BigEndian, uint16(len(payload)+2))
	b.Write(payload)
	return b.Bytes()
}
