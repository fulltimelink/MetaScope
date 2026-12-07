package builtin

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bep/imagemeta"
	_ "github.com/gen2brain/heic"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"metascope/internal/core/ai"
	"metascope/internal/model"
)

// ParseImage parses image metadata using pure-Go L1 decoders (bep/imagemeta + PNG chunk scanner).
func ParseImage(path, format string, mediaType model.MediaType) (*model.MediaMetadata, error) {
	start := time.Now()
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	meta := &model.MediaMetadata{
		FilePath:     path,
		FileName:     st.Name(),
		FileSize:     st.Size(),
		ModTime:      st.ModTime(),
		MediaType:    mediaType,
		Format:       format,
		EngineSource: "builtin",
	}

	groupMap := make(map[string]*model.MetadataGroup)
	addEntry := func(groupID, groupName, key, label, val, raw string) {
		val = strings.TrimSpace(val)
		if val == "" {
			return
		}
		g, ok := groupMap[groupID]
		if !ok {
			g = &model.MetadataGroup{ID: groupID, Name: groupName}
			groupMap[groupID] = g
		}
		g.Entries = append(g.Entries, model.MetadataEntry{
			Key:      key,
			Label:    label,
			Value:    val,
			RawValue: raw,
		})
	}

	// File basic group
	addEntry("file", "文件信息 (File)", "FileName", "文件名", st.Name(), st.Name())
	addEntry("file", "文件信息 (File)", "Format", "文件格式", format, format)
	addEntry("file", "文件信息 (File)", "FileSize", "文件大小", formatBytes(st.Size()), strconv.FormatInt(st.Size(), 10))
	addEntry("file", "文件信息 (File)", "ModifiedAt", "修改时间", st.ModTime().Format("2006-01-02 15:04:05"), st.ModTime().Format(time.RFC3339))

	// Raw text map for AI metadata parser
	aiCandidates := make(map[string]string)

	// 1. Run bep/imagemeta when format is supported
	var gpsLatRef, gpsLonRef string
	var gpsLatRaw, gpsLonRaw any

	if imFmt, ok := mapImageMetaFormat(format); ok {
		res, metaErr := imagemeta.Decode(imagemeta.Options{
			R:           f,
			ImageFormat: imFmt,
			Sources:     imagemeta.EXIF | imagemeta.IPTC | imagemeta.XMP | imagemeta.CONFIG,
			ShouldHandleTag: func(tag imagemeta.TagInfo) bool {
				return true
			},
			HandleTag: func(ti imagemeta.TagInfo) error {
				rawStr := formatTagValue(ti.Value)
				if rawStr == "" {
					return nil
				}
				// Keep potential AI fields
				tagLower := strings.ToLower(ti.Tag)
				if tagLower == "usercomment" || tagLower == "imagedescription" || tagLower == "description" || tagLower == "parameters" || tagLower == "software" {
					aiCandidates[tagLower] = rawStr
				}

				gid, gname := classifyGroup(ti)
				valStr := humanizeTag(ti.Tag, rawStr)
				addEntry(gid, gname, ti.Tag, ti.Tag, valStr, rawStr)

				// Populate summary fields
				switch ti.Tag {
				case "Make":
					meta.Summary.CameraMake = valStr
				case "Model":
					meta.Summary.CameraModel = valStr
				case "LensModel":
					meta.Summary.LensModel = valStr
				case "ExposureTime":
					meta.Summary.ExposureTime = valStr
				case "FNumber":
					meta.Summary.FNumber = valStr
				case "ISO", "ISOSpeedRatings", "PhotographicSensitivity":
					if meta.Summary.ISO == "" {
						meta.Summary.ISO = valStr
					}
				case "FocalLength":
					meta.Summary.FocalLength = valStr
				case "DateTimeOriginal", "CreateDate":
					if meta.Summary.TakenAt == "" {
						meta.Summary.TakenAt = valStr
					}
				case "Software":
					if meta.Summary.Software == "" {
						meta.Summary.Software = valStr
					}
				case "Orientation":
					if n, err := strconv.Atoi(strings.Fields(rawStr)[0]); err == nil {
						meta.Summary.Orientation = n
					}
				case "GPSLatitudeRef":
					gpsLatRef = strings.ToUpper(strings.TrimSpace(rawStr))
				case "GPSLongitudeRef":
					gpsLonRef = strings.ToUpper(strings.TrimSpace(rawStr))
				case "GPSLatitude":
					gpsLatRaw = ti.Value
				case "GPSLongitude":
					gpsLonRaw = ti.Value
				}
				return nil
			},
		})
		if metaErr != nil {
			meta.Warnings = append(meta.Warnings, "L1 imagemeta: "+metaErr.Error())
		} else if res.ImageConfig.Width > 0 && res.ImageConfig.Height > 0 {
			meta.Summary.Width = res.ImageConfig.Width
			meta.Summary.Height = res.ImageConfig.Height
		}
	}

	// Fallback dimension detection via Go stdlib image.DecodeConfig
	if meta.Summary.Width == 0 || meta.Summary.Height == 0 {
		if _, err := f.Seek(0, 0); err == nil {
			if cfg, _, err := image.DecodeConfig(f); err == nil {
				meta.Summary.Width = cfg.Width
				meta.Summary.Height = cfg.Height
			}
		}
	}
	if meta.Summary.Width > 0 && meta.Summary.Height > 0 {
		dim := fmt.Sprintf("%d × %d", meta.Summary.Width, meta.Summary.Height)
		addEntry("file", "文件信息 (File)", "Dimensions", "分辨率", dim, dim)
	}

	// Parse GPS coordinates if present
	if lat, ok1 := parseGPSCoord(gpsLatRaw, gpsLatRef); ok1 {
		if lon, ok2 := parseGPSCoord(gpsLonRaw, gpsLonRef); ok2 {
			meta.Summary.HasGPS = true
			meta.Summary.Latitude = lat
			meta.Summary.Longitude = lon
		}
	}

	// 2. Scan PNG chunks for text/AI/ICC metadata
	if format == "PNG" {
		if pngInfo, err := ReadPNGChunks(f); err == nil && pngInfo != nil {
			if pngInfo.ICCName != "" {
				meta.Summary.ColorProfile = pngInfo.ICCName
				addEntry("color", "色彩配置 (Color / ICC)", "ICCProfileName", "ICC 配置文件", pngInfo.ICCName, pngInfo.ICCName)
			} else if pngInfo.HasSRGB {
				meta.Summary.ColorProfile = "sRGB"
				addEntry("color", "色彩配置 (Color / ICC)", "ColorSpace", "色彩空间", "sRGB", "sRGB")
			}

			keys := make([]string, 0, len(pngInfo.TextChunks))
			for k := range pngInfo.TextChunks {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				v := pngInfo.TextChunks[k]
				aiCandidates[k] = v
				display := v
				if len(display) > 400 {
					display = display[:400] + "… (已截断，完整内容见 AI 参数或原始数据)"
				}
				addEntry("png", "PNG 文本块 (PNG Text)", k, k, display, v)
			}
		}
	}

	// 3. Run AI generation parameter parser
	if aiMeta := ai.Parse(aiCandidates); aiMeta != nil {
		meta.AI = aiMeta
	}

	// Assemble ordered groups
	meta.Groups = orderGroups(groupMap)
	meta.ParseDuration = time.Since(start)
	return meta, nil
}

func mapImageMetaFormat(format string) (imagemeta.ImageFormat, bool) {
	switch format {
	case "JPEG":
		return imagemeta.JPEG, true
	case "PNG":
		return imagemeta.PNG, true
	case "WebP":
		return imagemeta.WebP, true
	case "TIFF":
		return imagemeta.TIFF, true
	case "HEIC":
		return imagemeta.HEIF, true
	case "AVIF":
		return imagemeta.AVIF, true
	case "DNG":
		return imagemeta.DNG, true
	case "CR2":
		return imagemeta.CR2, true
	case "NEF":
		return imagemeta.NEF, true
	case "ARW":
		return imagemeta.ARW, true
	case "PEF":
		return imagemeta.PEF, true
	case "GIF":
		return imagemeta.GIF, true
	default:
		return imagemeta.ImageFormatAuto, false
	}
}

func classifyGroup(ti imagemeta.TagInfo) (string, string) {
	ns := strings.ToLower(ti.Namespace)
	tag := strings.ToLower(ti.Tag)
	if strings.Contains(ns, "gps") || strings.HasPrefix(tag, "gps") {
		return "gps", "地理位置 (GPS)"
	}
	switch ti.Source {
	case imagemeta.IPTC:
		return "iptc", "版权与描述 (IPTC)"
	case imagemeta.XMP:
		return "xmp", "扩展元数据 (XMP)"
	default:
		if strings.Contains(tag, "lens") || tag == "make" || tag == "model" || tag == "exposuretime" || tag == "fnumber" || tag == "iso" || tag == "focallength" {
			return "camera", "相机与拍摄参数 (Camera)"
		}
		return "exif", "EXIF 元数据"
	}
}

func orderGroups(m map[string]*model.MetadataGroup) []model.MetadataGroup {
	order := []string{"file", "camera", "gps", "exif", "iptc", "xmp", "color", "png", "video", "audio", "container"}
	var out []model.MetadataGroup
	seen := make(map[string]bool)
	for _, id := range order {
		if g, ok := m[id]; ok && len(g.Entries) > 0 {
			out = append(out, *g)
			seen[id] = true
		}
	}
	var extra []string
	for id := range m {
		if !seen[id] {
			extra = append(extra, id)
		}
	}
	sort.Strings(extra)
	for _, id := range extra {
		if g := m[id]; len(g.Entries) > 0 {
			out = append(out, *g)
		}
	}
	return out
}

func formatTagValue(v any) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return strings.TrimRight(val, "\x00")
	case []byte:
		return strings.TrimRight(string(val), "\x00")
	case []string:
		return strings.Join(val, ", ")
	case time.Time:
		if val.IsZero() {
			return ""
		}
		return val.Format("2006-01-02 15:04:05")
	default:
		return fmt.Sprint(val)
	}
}

func humanizeTag(tag, raw string) string {
	switch tag {
	case "FNumber":
		if f, err := parseRatioOrFloat(raw); err == nil && f > 0 {
			return fmt.Sprintf("f/%.1f", f)
		}
	case "FocalLength":
		if f, err := parseRatioOrFloat(raw); err == nil && f > 0 {
			if f < 10 {
				return fmt.Sprintf("%.1f mm", f)
			}
			return fmt.Sprintf("%.0f mm", f)
		}
	case "ExposureTime":
		if strings.Contains(raw, "/") {
			return raw + " s"
		}
		if f, err := strconv.ParseFloat(raw, 64); err == nil && f > 0 {
			if f < 1.0 {
				return fmt.Sprintf("1/%.0f s", 1.0/f)
			}
			return fmt.Sprintf("%.2f s", f)
		}
	}
	return raw
}

func parseGPSCoord(raw any, ref string) (float64, bool) {
	if raw == nil {
		return 0, false
	}
	var deg float64
	switch v := raw.(type) {
	case float64:
		deg = v
	case float32:
		deg = float64(v)
	default:
		s := strings.TrimSpace(fmt.Sprint(v))
		// Try direct float
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			deg = f
		} else {
			// Try "[d m s]" slice format
			s = strings.Trim(s, "[]")
			fields := strings.Fields(s)
			if len(fields) == 3 {
				d, e1 := parseRatioOrFloat(fields[0])
				m, e2 := parseRatioOrFloat(fields[1])
				sec, e3 := parseRatioOrFloat(fields[2])
				if e1 == nil && e2 == nil && e3 == nil {
					deg = d + m/60.0 + sec/3600.0
				} else {
					return 0, false
				}
			} else {
				return 0, false
			}
		}
	}
	if ref == "S" || ref == "W" {
		if deg > 0 {
			deg = -deg
		}
	}
	return deg, true
}

func parseRatioOrFloat(s string) (float64, error) {
	if idx := strings.Index(s, "/"); idx > 0 {
		num, err1 := strconv.ParseFloat(s[:idx], 64)
		den, err2 := strconv.ParseFloat(s[idx+1:], 64)
		if err1 == nil && err2 == nil && den != 0 {
			return num / den, nil
		}
	}
	return strconv.ParseFloat(s, 64)
}

func formatBytes(n int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case n >= gb:
		return fmt.Sprintf("%.2f GB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%.2f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.1f KB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
