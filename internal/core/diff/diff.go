package diff

import (
	"sort"

	"metascope/internal/model"
)

// Compare aligns metadata fields across 2 or more MediaMetadata items and classifies differences.
func Compare(items []*model.MediaMetadata, ignoreFileGroup bool) *model.DiffResult {
	res := &model.DiffResult{}
	if len(items) == 0 {
		return res
	}

	n := len(items)
	res.FileNames = make([]string, n)
	res.FilePaths = make([]string, n)

	type keyRef struct {
		groupID   string
		groupName string
		key       string
		label     string
	}
	rowMap := make(map[string]*model.DiffRow)
	var orderedKeys []string

	for idx, item := range items {
		if item == nil {
			continue
		}
		res.FileNames[idx] = item.FileName
		res.FilePaths[idx] = item.FilePath

		for _, g := range item.Groups {
			if ignoreFileGroup && g.ID == "file" {
				continue
			}
			for _, e := range g.Entries {
				composite := g.ID + "::" + e.Key
				row, ok := rowMap[composite]
				if !ok {
					row = &model.DiffRow{
						GroupID:   g.ID,
						GroupName: g.Name,
						Key:       e.Key,
						Label:     e.Label,
						Values:    make([]string, n),
						Present:   make([]bool, n),
					}
					rowMap[composite] = row
					orderedKeys = append(orderedKeys, composite)
				}
				row.Values[idx] = e.Value
				row.Present[idx] = true
			}
		}
	}

	sort.Strings(orderedKeys)
	for _, k := range orderedKeys {
		row := rowMap[k]
		row.Status = classifyRow(row)
		switch row.Status {
		case model.DiffModified:
			res.ModifiedCount++
		case model.DiffAdded:
			res.AddedCount++
		case model.DiffRemoved:
			res.RemovedCount++
		default:
			res.SameCount++
		}
		res.Rows = append(res.Rows, *row)
	}

	return res
}

func classifyRow(row *model.DiffRow) model.DiffStatus {
	if len(row.Values) < 2 {
		return model.DiffUnchanged
	}
	basePresent := row.Present[0]
	baseVal := row.Values[0]

	allSame := true
	anyOtherPresent := false
	for i := 1; i < len(row.Values); i++ {
		if row.Present[i] {
			anyOtherPresent = true
		}
		if row.Present[i] != basePresent || row.Values[i] != baseVal {
			allSame = false
		}
	}
	if allSame {
		return model.DiffUnchanged
	}
	if !basePresent && anyOtherPresent {
		return model.DiffAdded
	}
	if basePresent && !anyOtherPresent {
		return model.DiffRemoved
	}
	return model.DiffModified
}
