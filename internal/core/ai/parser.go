package ai

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"metascope/internal/model"
)

var loraRegex = regexp.MustCompile(`<lora:([^:>]+)(?::([^>]+))?>`)

// Parse inspects raw text chunks / metadata key-value pairs and extracts
// structured AIGC generation parameters if present.
func Parse(rawTags map[string]string) *model.AIMetadata {
	if len(rawTags) == 0 {
		return nil
	}

	// Normalize lookup map (case-insensitive)
	lower := make(map[string]string, len(rawTags))
	for k, v := range rawTags {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" {
			lower[strings.ToLower(strings.TrimSpace(k))] = trimmed
		}
	}

	// 1. ComfyUI (prompt / workflow JSON chunks)
	if ai := parseComfyUI(lower); ai != nil {
		return ai
	}

	// 2. NovelAI
	if ai := parseNovelAI(lower); ai != nil {
		return ai
	}

	// 3. Stable Diffusion WebUI / Forge (parameters or EXIF UserComment)
	for _, key := range []string{"parameters", "usercomment", "comment"} {
		if v, ok := lower[key]; ok {
			if ai := parseSDWebUI(v); ai != nil {
				return ai
			}
		}
	}

	// 4. Midjourney / Niji / InvokeAI
	if ai := parseMidjourneyOrInvoke(lower); ai != nil {
		return ai
	}

	return nil
}

func parseComfyUI(lower map[string]string) *model.AIMetadata {
	promptJSON := lower["prompt"]
	workflowJSON := lower["workflow"]
	if promptJSON == "" && workflowJSON == "" {
		return nil
	}

	// Validate JSON structure
	var promptNodes map[string]map[string]any
	if promptJSON != "" {
		if err := json.Unmarshal([]byte(promptJSON), &promptNodes); err != nil {
			promptNodes = nil
		}
	}
	if promptNodes == nil && workflowJSON != "" {
		if !json.Valid([]byte(workflowJSON)) {
			return nil
		}
	}
	if promptNodes == nil && workflowJSON == "" {
		return nil
	}

	res := &model.AIMetadata{
		Source:      "comfyui",
		ExtraParams: map[string]string{},
		NodeCount:   len(promptNodes),
	}
	if workflowJSON != "" {
		res.RawWorkflow = prettyJSON(workflowJSON)
	} else {
		res.RawWorkflow = prettyJSON(promptJSON)
	}
	res.RawText = promptJSON

	// Extract common KSampler / CheckpointLoader / CLIPTextEncode fields
	var clipTexts []string
	nodeIDs := make([]string, 0, len(promptNodes))
	for id := range promptNodes {
		nodeIDs = append(nodeIDs, id)
	}
	sort.Strings(nodeIDs)

	for _, id := range nodeIDs {
		node := promptNodes[id]
		classType, _ := node["class_type"].(string)
		inputs, _ := node["inputs"].(map[string]any)
		if inputs == nil {
			continue
		}

		ctLower := strings.ToLower(classType)
		switch {
		case strings.Contains(ctLower, "ksampler"):
			if v, ok := inputs["seed"]; ok {
				res.Seed = fmt.Sprint(v)
			}
			if v, ok := inputs["noise_seed"]; ok && res.Seed == "" {
				res.Seed = fmt.Sprint(v)
			}
			if v, ok := inputs["steps"]; ok {
				res.Steps = fmt.Sprint(v)
			}
			if v, ok := inputs["cfg"]; ok {
				res.CFGScale = fmt.Sprint(v)
			}
			if v, ok := inputs["sampler_name"]; ok {
				res.Sampler = fmt.Sprint(v)
			}
			if v, ok := inputs["scheduler"]; ok {
				res.Scheduler = fmt.Sprint(v)
			}
		case strings.Contains(ctLower, "checkpointloader") || strings.Contains(ctLower, "unetloader"):
			for _, k := range []string{"ckpt_name", "unet_name", "model_name"} {
				if v, ok := inputs[k].(string); ok && v != "" && res.Model == "" {
					res.Model = v
				}
			}
		case strings.Contains(ctLower, "loraloader"):
			if name, ok := inputs["lora_name"].(string); ok && name != "" {
				weight := ""
				if w, ok := inputs["strength_model"]; ok {
					weight = fmt.Sprint(w)
				}
				res.LoRAs = append(res.LoRAs, model.LoRAItem{Name: name, Weight: weight})
			}
		case strings.Contains(ctLower, "emptylatentimage"):
			w, okW := inputs["width"]
			h, okH := inputs["height"]
			if okW && okH && res.Size == "" {
				res.Size = fmt.Sprintf("%v×%v", w, h)
			}
		case strings.Contains(ctLower, "cliptextencode"):
			if txt, ok := inputs["text"].(string); ok && strings.TrimSpace(txt) != "" {
				clipTexts = append(clipTexts, strings.TrimSpace(txt))
			}
		}
	}

	if len(clipTexts) > 0 {
		res.PositivePrompt = clipTexts[0]
	}
	if len(clipTexts) > 1 {
		res.NegativePrompt = clipTexts[1]
	}
	return res
}

func parseNovelAI(lower map[string]string) *model.AIMetadata {
	sw := lower["software"]
	if !strings.Contains(strings.ToLower(sw), "novelai") {
		return nil
	}

	res := &model.AIMetadata{
		Source:         "novelai",
		PositivePrompt: lower["description"],
		ExtraParams:    map[string]string{},
		RawText:        lower["comment"],
	}
	if lower["source"] != "" {
		res.Model = lower["source"]
	}

	if comment := lower["comment"]; comment != "" && json.Valid([]byte(comment)) {
		var m map[string]any
		if err := json.Unmarshal([]byte(comment), &m); err == nil {
			if v, ok := m["prompt"].(string); ok && v != "" {
				res.PositivePrompt = v
			}
			if v, ok := m["uc"].(string); ok {
				res.NegativePrompt = v
			}
			if v, ok := m["seed"]; ok {
				res.Seed = fmt.Sprint(v)
			}
			if v, ok := m["steps"]; ok {
				res.Steps = fmt.Sprint(v)
			}
			if v, ok := m["sampler"]; ok {
				res.Sampler = fmt.Sprint(v)
			}
			if v, ok := m["scale"]; ok {
				res.CFGScale = fmt.Sprint(v)
			}
		}
	}
	return res
}

func parseSDWebUI(raw string) *model.AIMetadata {
	// Must contain typical A1111/Forge parameter signature
	if !strings.Contains(raw, "Steps:") && !strings.Contains(raw, "Negative prompt:") {
		return nil
	}

	res := &model.AIMetadata{
		Source:      "sd-webui",
		ExtraParams: map[string]string{},
		RawText:     raw,
	}

	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	var posLines, negLines []string
	var paramLine string
	mode := "pos"

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Negative prompt:") {
			mode = "neg"
			rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "Negative prompt:"))
			if rest != "" {
				negLines = append(negLines, rest)
			}
			continue
		}
		if strings.HasPrefix(trimmed, "Steps:") {
			paramLine = trimmed
			mode = "params"
			continue
		}
		switch mode {
		case "pos":
			if trimmed != "" {
				posLines = append(posLines, trimmed)
			}
		case "neg":
			if trimmed != "" {
				negLines = append(negLines, trimmed)
			}
		}
	}

	res.PositivePrompt = strings.Join(posLines, "\n")
	res.NegativePrompt = strings.Join(negLines, "\n")

	// Extract <lora:name:weight> from positive prompt
	for _, m := range loraRegex.FindAllStringSubmatch(res.PositivePrompt, -1) {
		res.LoRAs = append(res.LoRAs, model.LoRAItem{Name: m[1], Weight: m[2]})
	}

	// Parse comma-separated Key: Value pairs on the parameter line
	if paramLine != "" {
		for _, pair := range splitParams(paramLine) {
			idx := strings.Index(pair, ":")
			if idx <= 0 {
				continue
			}
			k := strings.TrimSpace(pair[:idx])
			v := strings.Trim(strings.TrimSpace(pair[idx+1:]), `"`)
			switch strings.ToLower(k) {
			case "steps":
				res.Steps = v
			case "sampler":
				res.Sampler = v
			case "schedule type", "scheduler":
				res.Scheduler = v
			case "cfg scale":
				res.CFGScale = v
			case "seed":
				res.Seed = v
			case "size":
				res.Size = v
			case "model":
				res.Model = v
			default:
				res.ExtraParams[k] = v
			}
		}
	}

	return res
}

func parseMidjourneyOrInvoke(lower map[string]string) *model.AIMetadata {
	if inv, ok := lower["invokeai_metadata"]; ok && json.Valid([]byte(inv)) {
		res := &model.AIMetadata{
			Source:      "invokeai",
			RawText:     inv,
			RawWorkflow: prettyJSON(inv),
			ExtraParams: map[string]string{},
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(inv), &m); err == nil {
			if v, ok := m["positive_prompt"].(string); ok {
				res.PositivePrompt = v
			}
			if v, ok := m["negative_prompt"].(string); ok {
				res.NegativePrompt = v
			}
			if v, ok := m["seed"]; ok {
				res.Seed = fmt.Sprint(v)
			}
			if v, ok := m["steps"]; ok {
				res.Steps = fmt.Sprint(v)
			}
			if v, ok := m["cfg_scale"]; ok {
				res.CFGScale = fmt.Sprint(v)
			}
		}
		return res
	}

	desc := lower["description"]
	if desc != "" && (strings.Contains(desc, "Job ID:") || (strings.Contains(desc, "--v ") && strings.Contains(desc, "--ar "))) {
		return &model.AIMetadata{
			Source:         "midjourney",
			PositivePrompt: desc,
			RawText:        desc,
			ExtraParams:    map[string]string{},
		}
	}
	return nil
}

func splitParams(line string) []string {
	var parts []string
	var cur strings.Builder
	inQuote := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '"' {
			inQuote = !inQuote
		}
		if ch == ',' && !inQuote {
			parts = append(parts, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(ch)
	}
	if cur.Len() > 0 {
		parts = append(parts, cur.String())
	}
	return parts
}

func prettyJSON(s string) string {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return s
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return s
	}
	return string(b)
}
