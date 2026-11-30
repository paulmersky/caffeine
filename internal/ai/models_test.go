package ai

import "testing"

func TestIsGeminiTextModel(t *testing.T) {
	// Advanced chat/reasoning models (and Gemma) must stay offerable so a
	// paid-tier user can still pick a capable model for the critique.
	keep := []string{
		"gemini-2.5-flash",
		"gemini-2.5-pro",
		"gemini-2.0-flash",
		"gemini-1.5-pro",
		"gemini-3-pro-preview",
		"gemma-3-27b-it",
	}
	for _, id := range keep {
		if !isGeminiTextModel(id) {
			t.Errorf("isGeminiTextModel(%q) = false, want true (should be offered)", id)
		}
	}

	// Deep-research agents (billing-only, free-tier quota 0) and non-text
	// variants must be hidden from the model picker.
	drop := []string{
		"deep-research-max-preview-04-2026", // the model that triggered this
		"deep-research-pro-preview",
		"gemini-2.5-flash-image",
		"gemini-2.5-flash-tts",
		"text-embedding-004",
		"lyria-realtime",
		"gemini-2.5-flash-image-banana",
	}
	for _, id := range drop {
		if isGeminiTextModel(id) {
			t.Errorf("isGeminiTextModel(%q) = true, want false (should be hidden)", id)
		}
	}
}
