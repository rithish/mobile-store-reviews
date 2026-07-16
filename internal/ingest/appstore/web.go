package appstore

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

var serializedDataRE = regexp.MustCompile(`(?s)<script[^>]*id="serialized-server-data"[^>]*>(.*?)</script>`)

type WebConfig struct {
	AppID        string
	Slug         string
	Country      string
	HTTPClient   *http.Client
	BaseURL      string
	RequestDelay time.Duration
}

type webSource struct {
	appID        string
	slug         string
	country      string
	client       *http.Client
	baseURL      string
	requestDelay time.Duration
}

// NewWebSource fetches reviews from the App Store product page HTML.
// Apple's iTunes RSS customer-reviews feed no longer returns entries; the web
// page embeds reviews in a serialized-server-data JSON blob (~24 per country).
func NewWebSource(cfg WebConfig) ingest.ReviewSource {
	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	country := cfg.Country
	if country == "" {
		country = "in"
	}
	return &webSource{
		appID:        cfg.AppID,
		slug:         cfg.Slug,
		country:      country,
		client:       client,
		baseURL:      strings.TrimSuffix(cfg.BaseURL, "/"),
		requestDelay: cfg.RequestDelay,
	}
}

func (s *webSource) Name() string {
	return "app_store"
}

func (s *webSource) Fetch(ctx context.Context, opts ingest.FetchOpts) ([]ingest.Review, error) {
	if s.requestDelay > 0 {
		timer := time.NewTimer(s.requestDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}

	html, err := s.fetchHTML(ctx)
	if err != nil {
		return nil, err
	}

	reviews, err := parseWebPageReviews(html, s.country)
	if err != nil {
		return nil, err
	}

	if opts.Since == nil {
		return reviews, nil
	}

	filtered := make([]ingest.Review, 0, len(reviews))
	for _, r := range reviews {
		if r.CreatedAt.Before(*opts.Since) {
			continue
		}
		filtered = append(filtered, r)
	}
	return filtered, nil
}

func (s *webSource) fetchHTML(ctx context.Context) (string, error) {
	url := s.pageURL()
	var html string
	err := ingest.DoWithRetry(ctx, ingest.RetryConfig{}, func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
		req.Header.Set("Accept-Language", "en-GB,en;q=0.9")

		resp, err := s.client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("appstore: web page status %d", resp.StatusCode)
		}

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		html = string(data)
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("appstore: fetch web page: %w", err)
	}
	return html, nil
}

func (s *webSource) pageURL() string {
	if s.baseURL != "" {
		return s.baseURL
	}
	slug := s.slug
	if slug == "" {
		slug = "app"
	}
	return fmt.Sprintf("https://apps.apple.com/%s/app/%s/id%s", s.country, slug, s.appID)
}

func parseWebPageReviews(html string, country string) ([]ingest.Review, error) {
	match := serializedDataRE.FindStringSubmatch(html)
	if len(match) < 2 {
		return nil, fmt.Errorf("appstore: serialized-server-data not found in page")
	}

	var payload any
	if err := json.Unmarshal([]byte(match[1]), &payload); err != nil {
		return nil, fmt.Errorf("appstore: parse serialized-server-data: %w", err)
	}

	byID := make(map[string]ingest.Review)
	collectWebReviews(payload, country, byID)

	out := make([]ingest.Review, 0, len(byID))
	for _, r := range byID {
		out = append(out, r)
	}
	return out, nil
}

func collectWebReviews(node any, country string, byID map[string]ingest.Review) {
	switch v := node.(type) {
	case map[string]any:
		if kind, _ := v["$kind"].(string); kind == "Review" {
			if r, ok := reviewFromWebObject(v, country); ok {
				byID[r.ReviewID] = r
			}
		}
		for _, child := range v {
			collectWebReviews(child, country, byID)
		}
	case []any:
		for _, child := range v {
			collectWebReviews(child, country, byID)
		}
	}
}

func reviewFromWebObject(obj map[string]any, country string) (ingest.Review, bool) {
	id, _ := obj["id"].(string)
	if id == "" {
		return ingest.Review{}, false
	}

	rating := intFromAny(obj["rating"])
	if rating < 1 || rating > 5 {
		return ingest.Review{}, false
	}

	title, _ := obj["title"].(string)
	body, _ := obj["contents"].(string)
	author, _ := obj["reviewerName"].(string)

	createdAt := time.Now().UTC().Truncate(time.Second)
	if raw, _ := obj["date"].(string); raw != "" {
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			createdAt = t.UTC()
		}
	}

	return ingest.Review{
		Store:     ingest.StoreAppStore,
		ReviewID:  id,
		Author:    author,
		Rating:    rating,
		Title:     title,
		Body:      body,
		Country:   country,
		CreatedAt: createdAt,
	}, true
}

func intFromAny(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return 0
	}
}
