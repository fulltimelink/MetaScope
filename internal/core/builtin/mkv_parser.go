package builtin

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/remko/go-mkvparse"

	"metascope/internal/model"
)

var errStopMKV = errors.New("stop mkv scan")

type mkvHandler struct {
	mkvparse.DefaultHandler
	timecodeScale int64
	durationRaw   float64
	muxingApp     string
	writingApp    string
	title         string
	dateUTC       time.Time

	curTrackType   int64
	curCodecID     string
	curPixelWidth  int64
	curPixelHeight int64
	curSampleRate  float64
	curChannels    int64

	videoEntries []model.MetadataEntry
	audioEntries []model.MetadataEntry
	meta         *model.MediaMetadata
}

func (h *mkvHandler) HandleMasterBegin(id mkvparse.ElementID, _ mkvparse.ElementInfo) (bool, error) {
	// Stop immediately when media clusters start — we only need Info & Tracks!
	if id == mkvparse.ClusterElement {
		return false, errStopMKV
	}
	if id == mkvparse.TrackEntryElement {
		h.curTrackType = 0
		h.curCodecID = ""
		h.curPixelWidth = 0
		h.curPixelHeight = 0
		h.curSampleRate = 0
		h.curChannels = 0
	}
	return true, nil
}

func (h *mkvHandler) HandleMasterEnd(id mkvparse.ElementID, _ mkvparse.ElementInfo) error {
	if id == mkvparse.TrackEntryElement {
		switch h.curTrackType {
		case 1: // Video
			if h.curCodecID != "" {
				if h.meta.Summary.VideoCodec == "" {
					h.meta.Summary.VideoCodec = h.curCodecID
				}
				h.videoEntries = append(h.videoEntries, model.MetadataEntry{Key: "VideoCodec", Label: "视频编码", Value: h.curCodecID, RawValue: h.curCodecID})
			}
			if h.curPixelWidth > 0 && h.curPixelHeight > 0 {
				if h.meta.Summary.Width == 0 {
					h.meta.Summary.Width = int(h.curPixelWidth)
					h.meta.Summary.Height = int(h.curPixelHeight)
				}
				dim := fmt.Sprintf("%d × %d", h.curPixelWidth, h.curPixelHeight)
				h.videoEntries = append(h.videoEntries, model.MetadataEntry{Key: "Dimensions", Label: "视频分辨率", Value: dim, RawValue: dim})
			}
		case 2: // Audio
			if h.curCodecID != "" {
				if h.meta.Summary.AudioCodec == "" {
					h.meta.Summary.AudioCodec = h.curCodecID
				}
				h.audioEntries = append(h.audioEntries, model.MetadataEntry{Key: "AudioCodec", Label: "音频编码", Value: h.curCodecID, RawValue: h.curCodecID})
			}
			if h.curSampleRate > 0 {
				sr := fmt.Sprintf("%.0f Hz", h.curSampleRate)
				h.audioEntries = append(h.audioEntries, model.MetadataEntry{Key: "SampleRate", Label: "采样率", Value: sr, RawValue: fmt.Sprintf("%.0f", h.curSampleRate)})
			}
			if h.curChannels > 0 {
				ch := strconv.FormatInt(h.curChannels, 10)
				h.audioEntries = append(h.audioEntries, model.MetadataEntry{Key: "Channels", Label: "声道数", Value: ch, RawValue: ch})
			}
		}
	}
	return nil
}

func (h *mkvHandler) HandleString(id mkvparse.ElementID, value string, _ mkvparse.ElementInfo) error {
	switch id {
	case mkvparse.MuxingAppElement:
		h.muxingApp = value
	case mkvparse.WritingAppElement:
		h.writingApp = value
	case mkvparse.TitleElement:
		h.title = value
	case mkvparse.CodecIDElement:
		h.curCodecID = value
	}
	return nil
}

func (h *mkvHandler) HandleInteger(id mkvparse.ElementID, value int64, _ mkvparse.ElementInfo) error {
	switch id {
	case mkvparse.TimecodeScaleElement:
		h.timecodeScale = value
	case mkvparse.TrackTypeElement:
		h.curTrackType = value
	case mkvparse.PixelWidthElement:
		h.curPixelWidth = value
	case mkvparse.PixelHeightElement:
		h.curPixelHeight = value
	case mkvparse.ChannelsElement:
		h.curChannels = value
	}
	return nil
}

func (h *mkvHandler) HandleFloat(id mkvparse.ElementID, value float64, _ mkvparse.ElementInfo) error {
	switch id {
	case mkvparse.DurationElement:
		h.durationRaw = value
	case mkvparse.SamplingFrequencyElement:
		h.curSampleRate = value
	}
	return nil
}

func (h *mkvHandler) HandleDate(id mkvparse.ElementID, value time.Time, _ mkvparse.ElementInfo) error {
	if id == mkvparse.DateUTCElement {
		h.dateUTC = value
	}
	return nil
}

// ParseMKV parses MKV / WebM container info and tracks via EBML streaming short-circuit.
func ParseMKV(path, format string) (*model.MediaMetadata, error) {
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

	h := &mkvHandler{
		timecodeScale: 1000000, // Matroska default: 1ms in ns
		meta:          meta,
	}

	if err := mkvparse.Parse(f, h); err != nil && !errors.Is(err, errStopMKV) {
		meta.Warnings = append(meta.Warnings, "L1 MKV parser: "+err.Error())
	}

	containerEntries := []model.MetadataEntry{
		{Key: "FileName", Label: "文件名", Value: st.Name(), RawValue: st.Name()},
		{Key: "Format", Label: "容器格式", Value: format, RawValue: format},
		{Key: "FileSize", Label: "文件大小", Value: formatBytes(st.Size()), RawValue: strconv.FormatInt(st.Size(), 10)},
	}
	if h.durationRaw > 0 {
		durSec := (h.durationRaw * float64(h.timecodeScale)) / 1e9
		meta.Summary.DurationSec = durSec
		containerEntries = append(containerEntries, model.MetadataEntry{Key: "Duration", Label: "时长", Value: formatDuration(durSec), RawValue: fmt.Sprintf("%.3f", durSec)})
	}
	if h.title != "" {
		containerEntries = append(containerEntries, model.MetadataEntry{Key: "Title", Label: "标题", Value: h.title, RawValue: h.title})
	}
	if h.muxingApp != "" {
		containerEntries = append(containerEntries, model.MetadataEntry{Key: "MuxingApp", Label: "封装程序", Value: h.muxingApp, RawValue: h.muxingApp})
	}
	if h.writingApp != "" {
		containerEntries = append(containerEntries, model.MetadataEntry{Key: "WritingApp", Label: "写入程序", Value: h.writingApp, RawValue: h.writingApp})
	}
	if !h.dateUTC.IsZero() {
		ts := h.dateUTC.Local().Format("2006-01-02 15:04:05")
		meta.Summary.TakenAt = ts
		containerEntries = append(containerEntries, model.MetadataEntry{Key: "DateUTC", Label: "创建时间", Value: ts, RawValue: h.dateUTC.Format(time.RFC3339)})
	}

	meta.Groups = append(meta.Groups, model.MetadataGroup{ID: "container", Name: "容器与文件信息 (Container)", Entries: containerEntries})
	if len(h.videoEntries) > 0 {
		meta.Groups = append(meta.Groups, model.MetadataGroup{ID: "video", Name: "视频流 (Video Stream)", Entries: h.videoEntries})
	}
	if len(h.audioEntries) > 0 {
		meta.Groups = append(meta.Groups, model.MetadataGroup{ID: "audio", Name: "音频流 (Audio Stream)", Entries: h.audioEntries})
	}

	meta.ParseDuration = time.Since(start)
	return meta, nil
}
