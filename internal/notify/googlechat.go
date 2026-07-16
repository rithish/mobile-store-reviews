package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"git.redbus.com/platforms/mobile-store-reviews/internal/analytics"
)

// GoogleChatConfig configures the incoming webhook sender.
type GoogleChatConfig struct {
	WebhookURL   string
	DashboardURL string
	HTTPClient   *http.Client
}

type googleChatSender struct {
	webhookURL   string
	dashboardURL string
	client       *http.Client
}

func NewGoogleChatSender(cfg GoogleChatConfig) Sender {
	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	return &googleChatSender{
		webhookURL: cfg.WebhookURL, dashboardURL: cfg.DashboardURL, client: client,
	}
}

func (s *googleChatSender) Send(ctx context.Context, trend analytics.Trend, examples []ReviewSnippet) error {
	payload := buildChatCard(trend, examples, s.dashboardURL)
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("notify: marshal chat card: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("notify: build chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("notify: chat webhook: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("notify: chat status %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}

func buildChatCard(trend analytics.Trend, examples []ReviewSnippet, dashboardURL string) map[string]any {
	title := fmt.Sprintf("Review spike: %s / %s", trend.Dimension, trend.Label)
	summary := fmt.Sprintf(
		"Severity: %s\nRecent rate: %.2f%% vs baseline: %.2f%% (%.0f%% change, z=%.1f)\nWindow: %dd recent vs %dd baseline",
		strings.ToUpper(trend.Severity),
		trend.CurrentValue*100, trend.BaselineValue*100, trend.PctChange, trend.ZScore,
		trend.WindowDays, trend.BaselineDays,
	)

	widgets := []map[string]any{
		{"textParagraph": map[string]any{"text": summary}},
	}
	for i, ex := range examples {
		text := strings.TrimSpace(ex.Title)
		if ex.Body != "" {
			if text != "" {
				text += " — "
			}
			text += ex.Body
		}
		if len(text) > 240 {
			text = text[:237] + "..."
		}
		widgets = append(widgets, map[string]any{
			"decoratedText": map[string]any{
				"topLabel": fmt.Sprintf("Example %d (%d★)", i+1, ex.Rating),
				"text":     text,
			},
		})
	}
	if dashboardURL != "" {
		widgets = append(widgets, map[string]any{
			"buttonList": map[string]any{
				"buttons": []map[string]any{{
					"text": "Open dashboard",
					"onClick": map[string]any{
						"openLink": map[string]any{"url": strings.TrimRight(dashboardURL, "/") + "/trends"},
					},
				}},
			},
		})
	}

	return map[string]any{
		"cardsV2": []map[string]any{{
			"cardId": fmt.Sprintf("spike-%s-%s", trend.Dimension, trend.Label),
			"card": map[string]any{
				"header": map[string]any{
					"title":    title,
					"subtitle": "mobile-store-reviews",
				},
				"sections": []map[string]any{{"widgets": widgets}},
			},
		}},
	}
}
