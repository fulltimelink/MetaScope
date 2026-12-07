package model

// AIMetadata stores parsed AIGC generation parameters from SD WebUI, ComfyUI, NovelAI, etc.
type AIMetadata struct {
	Source         string            `json:"source"` // "sd-webui", "comfyui", "novelai", "midjourney", "invokeai"
	PositivePrompt string            `json:"positive_prompt,omitempty"`
	NegativePrompt string            `json:"negative_prompt,omitempty"`
	Model          string            `json:"model,omitempty"`
	Seed           string            `json:"seed,omitempty"`
	Steps          string            `json:"steps,omitempty"`
	Sampler        string            `json:"sampler,omitempty"`
	Scheduler      string            `json:"scheduler,omitempty"`
	CFGScale       string            `json:"cfg_scale,omitempty"`
	Size           string            `json:"size,omitempty"`
	LoRAs          []LoRAItem        `json:"loras,omitempty"`
	ExtraParams    map[string]string `json:"extra_params,omitempty"`
	RawText        string            `json:"raw_text,omitempty"`
	RawWorkflow    string            `json:"raw_workflow,omitempty"` // ComfyUI workflow/prompt JSON
	NodeCount      int               `json:"node_count,omitempty"`
}

// LoRAItem represents a LoRA model reference extracted from prompts or nodes.
type LoRAItem struct {
	Name   string `json:"name"`
	Weight string `json:"weight,omitempty"`
}
