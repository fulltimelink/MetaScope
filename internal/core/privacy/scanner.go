package privacy

import (
	"strings"

	"metascope/internal/model"
)

// Scan inspects all metadata groups in m, marks sensitive entries, and populates m.Privacy.
func Scan(m *model.MediaMetadata) {
	if m == nil {
		return
	}
	report := model.PrivacyReport{}
	seen := make(map[string]bool)

	for gi := range m.Groups {
		g := &m.Groups[gi]
		for ei := range g.Entries {
			e := &g.Entries[ei]
			if strings.TrimSpace(e.Value) == "" {
				continue
			}
			sev, reason := classifyField(g.ID, e.Key, e.Value)
			if sev == "" {
				continue
			}
			e.PrivacyRisk = true
			sig := g.ID + ":" + strings.ToLower(e.Key)
			if !seen[sig] {
				seen[sig] = true
				report.Findings = append(report.Findings, model.PrivacyFinding{
					Group:    g.Name,
					Key:      e.Key,
					Label:    e.Label,
					Value:    e.Value,
					Severity: sev,
					Reason:   reason,
				})
			}
		}
	}

	report.HasRisk = len(report.Findings) > 0
	m.Privacy = report
}

func classifyField(groupID, key, value string) (model.PrivacySeverity, string) {
	k := strings.ToLower(key)
	gid := strings.ToLower(groupID)

	// High severity: GPS location
	if gid == "gps" || strings.HasPrefix(k, "gps") || strings.Contains(k, "latitude") || strings.Contains(k, "longitude") || strings.Contains(k, "location") {
		return model.SeverityHigh, "包含精确地理位置坐标，可能泄露拍摄地点或住址"
	}

	// Medium severity: Device serial numbers, owner/artist, local paths
	switch {
	case strings.Contains(k, "serialnumber") || strings.Contains(k, "bodyserial") || strings.Contains(k, "lensserial") || strings.Contains(k, "internalserial"):
		return model.SeverityMedium, "包含设备或镜头唯一序列号"
	case k == "artist" || k == "creator" || k == "ownername" || k == "cameraownername" || k == "author" || k == "by-line":
		return model.SeverityMedium, "包含创作者或设备所有者姓名"
	case strings.Contains(k, "hostcomputer") || strings.Contains(k, "documentid") || strings.Contains(k, "originaldocumentid"):
		return model.SeverityLow, "包含设备主机名或编辑软件文档标识"
	case strings.Contains(value, ":\\Users\\") || strings.Contains(value, "/Users/") || strings.Contains(value, "/home/"):
		return model.SeverityMedium, "字段值包含本地用户目录路径"
	}

	// Low severity: Software / editing history
	if k == "software" || k == "creatortool" || k == "processingsoftware" {
		return model.SeverityLow, "包含后期处理软件信息"
	}

	return "", ""
}
