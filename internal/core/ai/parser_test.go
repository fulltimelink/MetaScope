package ai

import "testing"

func TestParseSDWebUI(t *testing.T) {
	raw := `masterpiece, best quality, cyberpunk cityscape <lora:neon_city:0.8>
Negative prompt: blurry, lowres, watermark
Steps: 28, Sampler: DPM++ 2M, Schedule type: Karras, CFG scale: 7, Seed: 123456789, Size: 1024x1024, Model: dreamshaperXL`

	got := Parse(map[string]string{"parameters": raw})
	if got == nil {
		t.Fatal("expected non-nil AIMetadata")
	}
	if got.Source != "sd-webui" {
		t.Fatalf("got source %q, want sd-webui", got.Source)
	}
	if got.Steps != "28" || got.Seed != "123456789" || got.CFGScale != "7" || got.Model != "dreamshaperXL" {
		t.Fatalf("unexpected params: %+v", got)
	}
	if len(got.LoRAs) != 1 || got.LoRAs[0].Name != "neon_city" || got.LoRAs[0].Weight != "0.8" {
		t.Fatalf("unexpected LoRAs: %+v", got.LoRAs)
	}
}

func TestParseComfyUI(t *testing.T) {
	promptJSON := `{
		"3": {"class_type": "KSampler", "inputs": {"seed": 42, "steps": 20, "cfg": 6.5, "sampler_name": "euler", "scheduler": "normal"}},
		"4": {"class_type": "CheckpointLoaderSimple", "inputs": {"ckpt_name": "flux1-dev.safetensors"}},
		"6": {"class_type": "CLIPTextEncode", "inputs": {"text": "a serene mountain lake at dawn"}}
	}`

	got := Parse(map[string]string{"prompt": promptJSON})
	if got == nil {
		t.Fatal("expected non-nil ComfyUI AIMetadata")
	}
	if got.Source != "comfyui" {
		t.Fatalf("got source %q, want comfyui", got.Source)
	}
	if got.Model != "flux1-dev.safetensors" || got.Seed != "42" || got.Steps != "20" {
		t.Fatalf("unexpected comfyui params: %+v", got)
	}
	if got.PositivePrompt != "a serene mountain lake at dawn" {
		t.Fatalf("unexpected prompt: %q", got.PositivePrompt)
	}
}
