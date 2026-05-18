package client

import (
	"testing"

	"oc-go-cc/internal/config"
)

func TestIsAnthropicModelOnlyRoutesNativeAnthropicModels(t *testing.T) {
	tests := []struct {
		name    string
		modelID string
		want    bool
	}{
		{
			name:    "minimax m2.5 uses anthropic endpoint",
			modelID: "minimax-m2.5",
			want:    true,
		},
		{
			name:    "minimax m2.7 uses anthropic endpoint",
			modelID: "minimax-m2.7",
			want:    true,
		},
		{
			name:    "deepseek pro uses openai endpoint",
			modelID: "deepseek-v4-pro",
			want:    false,
		},
		{
			name:    "deepseek flash uses openai endpoint",
			modelID: "deepseek-v4-flash",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsAnthropicModel(tt.modelID); got != tt.want {
				t.Fatalf("IsAnthropicModel(%q) = %v, want %v", tt.modelID, got, tt.want)
			}
		})
	}
}

func TestUsesAnthropicEndpointAllowsPerModelOverride(t *testing.T) {
	model := config.ModelConfig{
		ModelID:              "deepseek-v4-flash",
		UseAnthropicEndpoint: true,
	}
	if !UsesAnthropicEndpoint(model) {
		t.Fatal("UsesAnthropicEndpoint() = false, want true")
	}
}

func TestGetEndpointUsesPerModelOverrides(t *testing.T) {
	client := &OpenCodeClient{
		openAIConfig: EndpointConfig{
			BaseURL: "https://default-openai.example/v1/chat/completions",
			APIKey:  "default-openai-key",
		},
		anthropicConfig: EndpointConfig{
			BaseURL: "https://default-anthropic.example/v1/messages",
			APIKey:  "default-anthropic-key",
		},
	}

	openAIModel := config.ModelConfig{
		ModelID: "deepseek-v4-flash",
		BaseURL: "https://override-openai.example/v1/chat/completions",
		APIKey:  "override-openai-key",
	}
	openAIEndpoint := client.getEndpoint(openAIModel)
	if openAIEndpoint.BaseURL != openAIModel.BaseURL {
		t.Fatalf("openAI endpoint base URL = %q, want %q", openAIEndpoint.BaseURL, openAIModel.BaseURL)
	}
	if openAIEndpoint.APIKey != openAIModel.APIKey {
		t.Fatalf("openAI endpoint API key = %q, want %q", openAIEndpoint.APIKey, openAIModel.APIKey)
	}

	anthropicModel := config.ModelConfig{
		ModelID:          "minimax-m2.5",
		AnthropicBaseURL: "https://override-anthropic.example/v1/messages",
		APIKey:           "override-anthropic-key",
	}
	anthropicEndpoint := client.getEndpoint(anthropicModel)
	if anthropicEndpoint.BaseURL != anthropicModel.AnthropicBaseURL {
		t.Fatalf("anthropic endpoint base URL = %q, want %q", anthropicEndpoint.BaseURL, anthropicModel.AnthropicBaseURL)
	}
	if anthropicEndpoint.APIKey != anthropicModel.APIKey {
		t.Fatalf("anthropic endpoint API key = %q, want %q", anthropicEndpoint.APIKey, anthropicModel.APIKey)
	}
}
