package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.redbus.com/platforms/mobile-store-reviews/internal/analytics"
)

func TestBuildChatCardIncludesSpikeAndExamples(t *testing.T) {
	card := buildChatCard(analytics.Trend{
		Dimension: analytics.DimensionTheme, Label: "payment",
		Severity: analytics.SeverityHigh, CurrentValue: 0.12, BaselineValue: 0.05,
		PctChange: 140, ZScore: 2.5, WindowDays: 7, BaselineDays: 28,
	}, []ReviewSnippet{{Rating: 2, Title: "UPI failed", Body: "payment did not go through"}}, "http://localhost:9000")

	raw, err := json.Marshal(card)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{"payment", "Severity: HIGH", "UPI failed", "/trends"} {
		if !strings.Contains(s, want) {
			t.Errorf("card missing %q", want)
		}
	}
}

func TestGoogleChatSenderPostsWebhook(t *testing.T) {
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	snd := NewGoogleChatSender(GoogleChatConfig{
		WebhookURL: srv.URL, DashboardURL: "http://localhost:9000", HTTPClient: srv.Client(),
	})
	err := snd.Send(context.Background(), analytics.Trend{
		Dimension: analytics.DimensionType, Label: "bug", Severity: analytics.SeverityMedium,
		WindowDays: 7, BaselineDays: 28,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotBody) == 0 || !strings.Contains(string(gotBody), "cardsV2") {
		t.Fatalf("unexpected body: %s", gotBody)
	}
}
