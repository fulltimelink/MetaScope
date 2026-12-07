package export

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"

	"metascope/internal/model"
)

// ToJSON serializes metadata into formatted JSON bytes.
func ToJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

// SingleToMarkdown renders a human-readable Markdown summary for one media file.
func SingleToMarkdown(m *model.MediaMetadata) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "# MetaScope 元数据报告 — %s\n\n", m.FileName)
	fmt.Fprintf(&b, "- **文件路径**：`%s`\n", m.FilePath)
	fmt.Fprintf(&b, "- **格式 / 类型**：%s (%s)\n", m.Format, m.MediaType)
	fmt.Fprintf(&b, "- **解析引擎**：%s（耗时 %s）\n", m.EngineSource, m.ParseDuration)
	if m.Summary.HasGPS {
		fmt.Fprintf(&b, "- **隐私警告**：检测到 GPS 坐标 `%.6f, %.6f`\n", m.Summary.Latitude, m.Summary.Longitude)
	}
	b.WriteString("\n")

	if m.AI != nil {
		b.WriteString("## AI 生成参数\n\n")
		fmt.Fprintf(&b, "- **来源**：%s\n", m.AI.Source)
		if m.AI.Model != "" {
			fmt.Fprintf(&b, "- **模型**：`%s`\n", m.AI.Model)
		}
		if m.AI.PositivePrompt != "" {
			fmt.Fprintf(&b, "- **正向提示词**：\n\n```text\n%s\n```\n\n", m.AI.PositivePrompt)
		}
		if m.AI.NegativePrompt != "" {
			fmt.Fprintf(&b, "- **负向提示词**：\n\n```text\n%s\n```\n\n", m.AI.NegativePrompt)
		}
	}

	for _, g := range m.Groups {
		fmt.Fprintf(&b, "## %s\n\n| 字段 | 值 |\n| :--- | :--- |\n", g.Name)
		for _, e := range g.Entries {
			val := strings.ReplaceAll(strings.ReplaceAll(e.Value, "\n", " "), "|", "\\|")
			fmt.Fprintf(&b, "| %s | %s |\n", e.Key, val)
		}
		b.WriteString("\n")
	}

	return []byte(b.String())
}

// BatchToCSV exports a slice of MediaMetadata into UTF-8 BOM CSV (Excel-friendly).
func BatchToCSV(items []*model.MediaMetadata) ([]byte, error) {
	var buf bytes.Buffer
	// UTF-8 BOM for Microsoft Excel compatibility on Windows
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(&buf)
	header := []string{
		"FileName", "Format", "MediaType", "FileSize", "Dimensions",
		"Camera", "Exposure", "VideoCodec", "DurationSec", "HasGPS", "Latitude", "Longitude",
		"AISource", "AIModel", "TakenAt", "FilePath",
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}

	for _, m := range items {
		if m == nil {
			continue
		}
		dim := ""
		if m.Summary.Width > 0 && m.Summary.Height > 0 {
			dim = fmt.Sprintf("%dx%d", m.Summary.Width, m.Summary.Height)
		}
		cam := strings.TrimSpace(m.Summary.CameraMake + " " + m.Summary.CameraModel)
		aiSrc, aiModel := "", ""
		if m.AI != nil {
			aiSrc = m.AI.Source
			aiModel = m.AI.Model
		}
		lat, lon := "", ""
		if m.Summary.HasGPS {
			lat = fmt.Sprintf("%.6f", m.Summary.Latitude)
			lon = fmt.Sprintf("%.6f", m.Summary.Longitude)
		}
		row := []string{
			m.FileName,
			m.Format,
			string(m.MediaType),
			fmt.Sprintf("%d", m.FileSize),
			dim,
			cam,
			m.Summary.ExposureSummary(),
			m.Summary.VideoCodec,
			fmt.Sprintf("%.2f", m.Summary.DurationSec),
			fmt.Sprintf("%t", m.Summary.HasGPS),
			lat,
			lon,
			aiSrc,
			aiModel,
			m.Summary.TakenAt,
			m.FilePath,
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
