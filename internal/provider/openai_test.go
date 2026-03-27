package provider

import "testing"

func TestNewOpenAIProviderUsesCustomBaseURL(t *testing.T) {
	p, err := NewOpenAIProvider(Config{
		APIKey:  "test-key",
		Model:   "gpt-test",
		APIBase: "https://proxy.example.com/v1/chat/completions",
	})
	if err != nil {
		t.Fatalf("NewOpenAIProvider returned error: %v", err)
	}
	openai, ok := p.(*OpenAIProvider)
	if !ok {
		t.Fatalf("expected OpenAIProvider, got %T", p)
	}
	if openai.base != "https://proxy.example.com/v1/chat/completions" {
		t.Fatalf("unexpected base url: %q", openai.base)
	}
}
