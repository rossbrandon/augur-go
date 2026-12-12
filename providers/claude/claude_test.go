package claude

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	augur "github.com/rossbrandon/augur-go"
)

func TestNewProvider_Defaults(t *testing.T) {
	p := NewProvider("test-key")

	if p.apiKey != "test-key" {
		t.Errorf("expected apiKey %q, got %q", "test-key", p.apiKey)
	}
	if p.model != defaultModel {
		t.Errorf("expected model %q, got %q", defaultModel, p.model)
	}
	if p.baseURL != "" {
		t.Errorf("expected empty baseURL, got %q", p.baseURL)
	}
	if p.httpClient != nil {
		t.Error("expected nil httpClient")
	}
}

func TestNewProvider_WithOptions(t *testing.T) {
	customClient := &http.Client{}

	p := NewProvider("key-2",
		WithModel("claude-haiku-4-5"),
		WithBaseURL("https://proxy.example.com"),
		WithHTTPClient(customClient),
	)

	if p.model != "claude-haiku-4-5" {
		t.Errorf("expected model %q, got %q", "claude-haiku-4-5", p.model)
	}
	if p.baseURL != "https://proxy.example.com" {
		t.Errorf("expected baseURL %q, got %q", "https://proxy.example.com", p.baseURL)
	}
	if p.httpClient != customClient {
		t.Error("expected custom httpClient to be set")
	}
}

func TestProvider_Name(t *testing.T) {
	p := NewProvider("")
	if name := p.Name(); name != "claude" {
		t.Errorf("expected name %q, got %q", "claude", name)
	}
}

func TestProvider_Execute_Temperature(t *testing.T) {
	tests := []struct {
		name        string
		temperature *float64
	}{
		{name: "omitted when unset", temperature: nil},
		{name: "sent when set to zero", temperature: augur.Float64(0)},
		{name: "sent when set to non-zero", temperature: augur.Float64(0.7)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body map[string]any
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				if err := json.Unmarshal(raw, &body); err != nil {
					t.Errorf("request body is not JSON: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[{"type":"text","text":"{}"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`))
			}))
			defer srv.Close()

			p := NewProvider("test-key", WithBaseURL(srv.URL))
			_, err := p.Execute(context.Background(), &augur.ProviderParams{
				SystemPrompt: "system",
				UserPrompt:   "user",
				Temperature:  tt.temperature,
				MaxTokens:    64,
			})
			if err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			got, present := body["temperature"]
			if tt.temperature == nil {
				if present {
					t.Errorf("expected no temperature in request, got %v", got)
				}
				return
			}
			if !present || got != *tt.temperature {
				t.Errorf("expected temperature %v in request, got %v (present: %t)", *tt.temperature, got, present)
			}
		})
	}
}
