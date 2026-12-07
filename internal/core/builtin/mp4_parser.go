package builtin

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/abema/go-mp4"

	"metascope/internal/model"
)

// ParseMP4 parses MP4 / MOV / M4V container and track headers via streaming Seek (skipping mdat).
func ParseMP4(path, format string) (*model.MediaMetadata, error) {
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
		MediaType:    model.MediaTypeVideo,
		Format:       format,
		EngineSource: "builtin",
	}

	containerEntries := []model.MetadataEntry{
		{Key: "FileName", Label: "文件名", Value: st.Name(), RawValue: st.Name()},
		{Key: "Format", Label: "容器格式", Value: format, RawValue: format},
		{Key: "FileSize", Label: "文件大小", Value: formatBytes(st.Size()), RawValue: strconv.FormatInt(st.Size(), 10)},
	}
	var videoEntries []model.MetadataEntry
	var audioEntries []model.MetadataEntry

	var curTrackType string
	var curTrackWidth, curTrackHeight uint16
	var curTrackTimescale uint32
	var curTrackDuration uint64
	var curTrackSamples uint32

	flushTrack := func() {
		if curTrackType == "vide" {
			if curTrackWidth > 0 && curTrackHeight > 0 && meta.Summary.Width == 0 {
				meta.Summary.Width = int(curTrackWidth)
				meta.Summary.Height = int(curTrackHeight)
				dim := fmt.Sprintf("%d × %d", curTrackWidth, curTrackHeight)
				videoEntries = append(videoEntries, model.MetadataEntry{Key: "Dimensions", Label: "视频分辨率", Value: dim, RawValue: dim})
			}
			if curTrackTimescale > 0 && curTrackDuration > 0 && curTrackSamples > 0 {
				durSec := float64(curTrackDuration) / float64(curTrackTimescale)
				if durSec > 0 {
					fps := float64(curTrackSamples) / durSec
					if meta.Summary.FPS == 0 {
						meta.Summary.FPS = fps
					}
					fpsStr := fmt.Sprintf("%.2f fps", fps)
					videoEntries = append(videoEntries, model.MetadataEntry{Key: "FrameRate", Label: "帧率 (估算)", Value: fpsStr, RawValue: fmt.Sprintf("%.4f", fps)})
				}
			}
		}
		curTrackType = ""
		curTrackWidth = 0
		curTrackHeight = 0
		curTrackTimescale = 0
		curTrackDuration = 0
		curTrackSamples = 0
	}

	_, parseErr := mp4.ReadBoxStructure(f, func(h *mp4.ReadHandle) (any, error) {
		bt := h.BoxInfo.Type
		// Never descend into media payload box mdat!
		if bt == mp4.BoxTypeMdat() {
			return nil, nil
		}

		switch bt {
		case mp4.BoxTypeFtyp():
			box, _, err := h.ReadPayload()
			if err == nil {
				if ftyp, ok := box.(*mp4.Ftyp); ok {
					brand := strings.TrimSpace(string(ftyp.MajorBrand[:]))
					containerEntries = append(containerEntries, model.MetadataEntry{Key: "MajorBrand", Label: "Major Brand", Value: brand, RawValue: brand})
				}
			}
			return nil, nil

		case mp4.BoxTypeMoov(), mp4.BoxTypeMdia(), mp4.BoxTypeMinf(), mp4.BoxTypeStbl(), mp4.BoxTypeStsd():
			return h.Expand()

		case mp4.BoxTypeTrak():
			flushTrack()
			res, err := h.Expand()
			flushTrack()
			return res, err

		case mp4.BoxTypeMvhd():
			box, _, err := h.ReadPayload()
			if err == nil {
				if mvhd, ok := box.(*mp4.Mvhd); ok && mvhd.Timescale > 0 {
					durSec := float64(mvhd.GetDuration()) / float64(mvhd.Timescale)
					meta.Summary.DurationSec = durSec
					containerEntries = append(containerEntries,
						model.MetadataEntry{Key: "Duration", Label: "时长", Value: formatDuration(durSec), RawValue: fmt.Sprintf("%.3f", durSec)},
						model.MetadataEntry{Key: "Timescale", Label: "时间刻度", Value: strconv.FormatUint(uint64(mvhd.Timescale), 10), RawValue: strconv.FormatUint(uint64(mvhd.Timescale), 10)},
					)
					if ct := mvhd.GetCreationTime(); ct > 0 {
						// MP4 epoch is 1904-01-01 00:00:00 UTC
						t := time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(ct) * time.Second).Local()
						if t.Year() > 1970 && t.Year() < 2100 {
							ts := t.Format("2006-01-02 15:04:05")
							meta.Summary.TakenAt = ts
							containerEntries = append(containerEntries, model.MetadataEntry{Key: "CreationTime", Label: "创建时间", Value: ts, RawValue: t.Format(time.RFC3339)})
						}
					}
				}
			}
			return nil, nil

		case mp4.BoxTypeTkhd():
			box, _, err := h.ReadPayload()
			if err == nil {
				if tkhd, ok := box.(*mp4.Tkhd); ok {
					curTrackWidth = tkhd.GetWidthInt()
					curTrackHeight = tkhd.GetHeightInt()
				}
			}
			return nil, nil

		case mp4.BoxTypeMdhd():
			box, _, err := h.ReadPayload()
			if err == nil {
				if mdhd, ok := box.(*mp4.Mdhd); ok {
					curTrackTimescale = mdhd.Timescale
					curTrackDuration = mdhd.GetDuration()
				}
			}
			return nil, nil

		case mp4.BoxTypeHdlr():
			box, _, err := h.ReadPayload()
			if err == nil {
				if hdlr, ok := box.(*mp4.Hdlr); ok {
					curTrackType = string(hdlr.HandlerType[:])
				}
			}
			return nil, nil

		case mp4.BoxTypeStsz():
			box, _, err := h.ReadPayload()
			if err == nil {
				if stsz, ok := box.(*mp4.Stsz); ok {
					curTrackSamples = stsz.SampleCount
				}
			}
			return nil, nil

		case mp4.BoxTypeAvc1(), mp4.StrToBoxType("avc3"), mp4.BoxTypeHvc1(), mp4.BoxTypeHev1(), mp4.BoxTypeAv01(), mp4.BoxTypeVp09():
			codec := codecLabel(bt.String())
			if meta.Summary.VideoCodec == "" {
				meta.Summary.VideoCodec = codec
			}
			videoEntries = append(videoEntries, model.MetadataEntry{Key: "VideoCodec", Label: "视频编码", Value: codec, RawValue: bt.String()})
			return nil, nil

		case mp4.BoxTypeMp4a(), mp4.BoxTypeOpus(), mp4.BoxTypeAC3(), mp4.BoxTypeEC3():
			codec := codecLabel(bt.String())
			if meta.Summary.AudioCodec == "" {
				meta.Summary.AudioCodec = codec
			}
			audioEntries = append(audioEntries, model.MetadataEntry{Key: "AudioCodec", Label: "音频编码", Value: codec, RawValue: bt.String()})
			return nil, nil
		}

		return nil, nil
	})
	if parseErr != nil {
		meta.Warnings = append(meta.Warnings, "L1 MP4 parser: "+parseErr.Error())
	}

	meta.Groups = append(meta.Groups, model.MetadataGroup{ID: "container", Name: "容器与文件信息 (Container)", Entries: containerEntries})
	if len(videoEntries) > 0 {
		meta.Groups = append(meta.Groups, model.MetadataGroup{ID: "video", Name: "视频流 (Video Stream)", Entries: videoEntries})
	}
	if len(audioEntries) > 0 {
		meta.Groups = append(meta.Groups, model.MetadataGroup{ID: "audio", Name: "音频流 (Audio Stream)", Entries: audioEntries})
	}

	meta.ParseDuration = time.Since(start)
	return meta, nil
}

func codecLabel(fourcc string) string {
	switch strings.ToLower(fourcc) {
	case "avc1", "avc3":
		return "H.264 / AVC"
	case "hvc1", "hev1":
		return "H.265 / HEVC"
	case "av01":
		return "AV1"
	case "vp09":
		return "VP9"
	case "mp4a":
		return "AAC (mp4a)"
	case "opus":
		return "Opus"
	case "ac-3":
		return "AC-3 (Dolby Digital)"
	case "ec-3":
		return "E-AC-3 (Dolby Digital Plus)"
	default:
		return strings.ToUpper(fourcc)
	}
}

func formatDuration(sec float64) string {
	if sec <= 0 {
		return "00:00"
	}
	total := int(sec + 0.5)
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}
