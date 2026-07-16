package tagging

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseLLMContent(t *testing.T) {
	c, err := parseLLMContent(`{"type":"bug","themes":["payment"],"confidence":0.82}`)
	if err != nil {
		t.Fatalf("parseLLMContent: %v", err)
	}
	if c.Type != "bug" || len(c.Themes) != 1 || c.Themes[0] != "payment" {
		t.Errorf("unexpected classification: %+v", c)
	}
	if !c.Resolved {
		t.Error("expected Resolved=true")
	}
}

func TestParseLLMContentDropsInvalidLabels(t *testing.T) {
	c, err := parseLLMContent(`{"type":"nonsense","themes":["payment","bogus"],"confidence":0.5}`)
	if err != nil {
		t.Fatalf("parseLLMContent: %v", err)
	}
	if c.Type != DefaultType {
		t.Errorf("invalid type should fall back to default, got %q", c.Type)
	}
	if len(c.Themes) != 1 || c.Themes[0] != "payment" {
		t.Errorf("bogus theme should be dropped, got %v", c.Themes)
	}
}

func TestParseLLMContentToleratesTrailingJunk(t *testing.T) {
	// Gemini sometimes appends an extra brace or second object after valid JSON.
	cases := []string{
		`{"type":"bug","themes":["payment"],"confidence":0.9}}`,
		`{"type":"bug","themes":["payment"],"confidence":0.9}
}`,
		`{"type":"bug","themes":["payment"],"confidence":0.9}{"type":"feature","themes":[],"confidence":0.1}`,
	}
	for _, raw := range cases {
		c, err := parseLLMContent(raw)
		if err != nil {
			t.Fatalf("parseLLMContent(%q): %v", raw, err)
		}
		if c.Type != "bug" || !c.Resolved {
			t.Errorf("parseLLMContent(%q) = %+v, want bug/resolved", raw, c)
		}
	}
}

func TestParseLLMContentRejectsEmptyAndTruncated(t *testing.T) {
	if _, err := parseLLMContent(""); err == nil {
		t.Fatal("empty content should error")
	}
	if _, err := parseLLMContent(`{"type":`); err == nil {
		t.Fatal("unrecoverable truncated JSON should error")
	}
}

func TestParseLLMContentRepairsMissingClosingBrace(t *testing.T) {
	// Real Gemini failure mode: pretty-printed object missing final '}'.
	raw := "{\n  \"type\": \"other\",\n  \"themes\": [],\n  \"confidence\": 0.9"
	c, err := parseLLMContent(raw)
	if err != nil {
		t.Fatalf("parseLLMContent: %v", err)
	}
	if c.Type != "other" || !c.Resolved {
		t.Errorf("got %+v, want other/resolved", c)
	}
}

func TestParseLLMContentExtractsJSONAfterPreamble(t *testing.T) {
	raw := "Here is the JSON requested:\n```json\n{\"type\":\"issue\",\"themes\":[],\"confidence\":0.9}\n```"
	c, err := parseLLMContent(raw)
	if err != nil {
		t.Fatalf("parseLLMContent: %v", err)
	}
	if c.Type != "issue" || !c.Resolved {
		t.Errorf("got %+v, want issue/resolved", c)
	}
}

func TestGeminiClassifierUsesHTTP(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("..", "..", "testdata", "tagging", "llm_response.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") == "" {
			t.Error("missing Gemini API key query param")
		}
		if !strings.Contains(r.URL.Path, ":generateContent") {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	clf := NewGeminiClassifier(GeminiConfig{
		APIKey:     "test-key",
		Model:      "gemini-test",
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
	})
	c, err := clf.Classify(context.Background(), "payment failed, app crashed")
	if err != nil {
		t.Fatalf("Classify: %v", err)
	}
	if c.Type != "bug" {
		t.Errorf("type = %q, want bug", c.Type)
	}
}
