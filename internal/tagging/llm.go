package tagging

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

type GeminiConfig struct {
	APIKey     string
	Model      string
	BaseURL    string // default https://generativelanguage.googleapis.com/v1beta
	HTTPClient *http.Client
}

type geminiClassifier struct {
	apiKey  string
	model   string
	baseURL string
	client  *http.Client
}

func NewGeminiClassifier(cfg GeminiConfig) Classifier {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = "https://generativelanguage.googleapis.com/v1beta"
	}
	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	return &geminiClassifier{
		apiKey: cfg.APIKey, model: cfg.Model, baseURL: base, client: client,
	}
}

func (c *geminiClassifier) Model() string { return c.model }

type geminiRequest struct {
	Contents          []geminiContent         `json:"contents"`
	SystemInstruction *geminiContent          `json:"systemInstruction,omitempty"`
	GenerationConfig  *geminiGenerationConfig `json:"generationConfig,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGenerationConfig struct {
	ResponseMIMEType string `json:"responseMimeType"`
	MaxOutputTokens  int    `json:"maxOutputTokens,omitempty"`
}

type geminiResponse struct {
	Candidates []struct {
		FinishReason string `json:"finishReason"`
		Content      struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	PromptFeedback *struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
}

func (c *geminiClassifier) Classify(ctx context.Context, text string) (Classification, error) {
	prompt := buildPrompt(text)
	system := "You are a precise app-review classifier. Reply with a single JSON object only. The first character of your reply must be '{'. Never add prose or markdown."
	log.Printf("tagging: llm request model=%s\nsystem:\n%s\nprompt:\n%s", c.model, system, prompt)

	reqBody, err := json.Marshal(geminiRequest{
		SystemInstruction: &geminiContent{
			Parts: []geminiPart{{Text: system}},
		},
		Contents: []geminiContent{
			{
				Role:  "user",
				Parts: []geminiPart{{Text: prompt}},
			},
		},
		GenerationConfig: &geminiGenerationConfig{
			ResponseMIMEType: "application/json",
			MaxOutputTokens:  1024,
		},
	})
	if err != nil {
		return Classification{}, fmt.Errorf("tagging: marshal llm request: %w", err)
	}

	endpoint := fmt.Sprintf("%s/models/%s:generateContent", c.baseURL, url.PathEscape(c.model))
	reqURL, err := url.Parse(endpoint)
	if err != nil {
		return Classification{}, fmt.Errorf("tagging: build llm url: %w", err)
	}
	q := reqURL.Query()
	q.Set("key", c.apiKey)
	reqURL.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL.String(), bytes.NewReader(reqBody))
	if err != nil {
		return Classification{}, fmt.Errorf("tagging: build llm request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return Classification{}, fmt.Errorf("tagging: llm request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Classification{}, fmt.Errorf("tagging: read llm response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		log.Printf("tagging: llm http error status=%d body=%s", resp.StatusCode, string(body))
		return Classification{}, fmt.Errorf("tagging: llm status %d: %s", resp.StatusCode, string(body))
	}

	var gr geminiResponse
	if err := json.Unmarshal(body, &gr); err != nil {
		log.Printf("tagging: llm raw response (unmarshal failed): %s", string(body))
		return Classification{}, fmt.Errorf("tagging: parse llm response: %w", err)
	}
	if gr.PromptFeedback != nil && gr.PromptFeedback.BlockReason != "" {
		log.Printf("tagging: llm blocked prompt reason=%s raw=%s", gr.PromptFeedback.BlockReason, string(body))
		return Classification{}, fmt.Errorf("tagging: llm blocked prompt: %s", gr.PromptFeedback.BlockReason)
	}
	if len(gr.Candidates) == 0 || len(gr.Candidates[0].Content.Parts) == 0 {
		log.Printf("tagging: llm raw response (no candidates): %s", string(body))
		return Classification{}, fmt.Errorf("tagging: llm returned no candidates")
	}
	candidate := gr.Candidates[0]
	out := strings.TrimSpace(candidate.Content.Parts[0].Text)
	log.Printf("tagging: llm response model=%s finishReason=%s\ncontent:\n%s", c.model, candidate.FinishReason, out)
	if out == "" {
		reason := candidate.FinishReason
		if reason == "" {
			reason = "unknown"
		}
		return Classification{}, fmt.Errorf("tagging: llm returned empty content (finishReason=%s)", reason)
	}
	return parseLLMContent(out)
}
