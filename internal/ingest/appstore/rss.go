package appstore

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

const (
	defaultIncrementalPages = 1
	defaultBackfillPages    = 10
)

type RSSConfig struct {
	AppID        string
	Country      string
	HTTPClient   *http.Client
	BaseURL      string
	RequestDelay time.Duration
}

type rssSource struct {
	appID        string
	country      string
	client       *http.Client
	baseURL      string
	requestDelay time.Duration
}

func NewRSSSource(cfg RSSConfig) ingest.ReviewSource {
	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	country := cfg.Country
	if country == "" {
		country = "us"
	}
	return &rssSource{
		appID:        cfg.AppID,
		country:      country,
		client:       client,
		baseURL:      strings.TrimSuffix(cfg.BaseURL, "/"),
		requestDelay: cfg.RequestDelay,
	}
}

func (s *rssSource) Name() string {
	return "app_store"
}

type rssFeed struct {
	Feed struct {
		Entry json.RawMessage `json:"entry"`
	} `json:"feed"`
}

type rssEntry struct {
	ID struct {
		Label string `json:"label"`
	} `json:"id"`
	Author struct {
		Name struct {
			Label string `json:"label"`
		} `json:"name"`
	} `json:"author"`
	Rating struct {
		Label string `json:"label"`
	} `json:"im:rating"`
	Title struct {
		Label string `json:"label"`
	} `json:"title"`
	Content struct {
		Label string `json:"label"`
	} `json:"content"`
	Version struct {
		Label string `json:"label"`
	} `json:"im:version"`
	Updated struct {
		Label string `json:"label"`
	} `json:"updated"`
}

func parseRSSJSON(data []byte) ([]ingest.Review, error) {
	var feed rssFeed
	if err := json.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("appstore: parse rss json: %w", err)
	}
	if len(feed.Feed.Entry) == 0 {
		return nil, nil
	}

	entries, err := decodeEntries(feed.Feed.Entry)
	if err != nil {
		return nil, err
	}

	reviews := make([]ingest.Review, 0, len(entries))
	for _, entry := range entries {
		if entry.Rating.Label == "" {
			continue
		}
		rating, err := strconv.Atoi(entry.Rating.Label)
		if err != nil {
			continue
		}
		createdAt := time.Now().UTC().Truncate(time.Second)
		if entry.Updated.Label != "" {
			if t, err := time.Parse(time.RFC3339, entry.Updated.Label); err == nil {
				createdAt = t.UTC()
			}
		}
		reviews = append(reviews, ingest.Review{
			Store:      ingest.StoreAppStore,
			ReviewID:   entry.ID.Label,
			Author:     entry.Author.Name.Label,
			Rating:     rating,
			Title:      entry.Title.Label,
			Body:       entry.Content.Label,
			AppVersion: entry.Version.Label,
			CreatedAt:  createdAt,
		})
	}
	return reviews, nil
}

func decodeEntries(raw json.RawMessage) ([]rssEntry, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	switch raw[0] {
	case '[':
		var entries []rssEntry
		if err := json.Unmarshal(raw, &entries); err != nil {
			return nil, fmt.Errorf("appstore: parse rss entries: %w", err)
		}
		return entries, nil
	case '{':
		var entry rssEntry
		if err := json.Unmarshal(raw, &entry); err != nil {
			return nil, fmt.Errorf("appstore: parse rss entry: %w", err)
		}
		return []rssEntry{entry}, nil
	default:
		return nil, nil
	}
}

func (s *rssSource) Fetch(ctx context.Context, opts ingest.FetchOpts) ([]ingest.Review, error) {
	maxPages := opts.MaxPages
	if maxPages <= 0 {
		if opts.Backfill {
			maxPages = defaultBackfillPages
		} else {
			maxPages = defaultIncrementalPages
		}
	}

	var all []ingest.Review
	for page := 1; page <= maxPages; page++ {
		if page > 1 && s.requestDelay > 0 {
			timer := time.NewTimer(s.requestDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return all, ctx.Err()
			case <-timer.C:
			}
		}

		reviews, err := s.fetchPage(ctx, page)
		if err != nil {
			return all, err
		}
		if len(reviews) == 0 {
			break
		}

		for _, r := range reviews {
			if opts.Since != nil && r.CreatedAt.Before(*opts.Since) {
				return all, nil
			}
			r.Country = s.country
			all = append(all, r)
		}
	}
	return all, nil
}

func (s *rssSource) fetchPage(ctx context.Context, page int) ([]ingest.Review, error) {
	url := s.pageURL(page)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("appstore: build rss request: %w", err)
	}

	var reviews []ingest.Review
	err = ingest.DoWithRetry(ctx, ingest.RetryConfig{}, func() error {
		resp, err := s.client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("appstore: rss status %d", resp.StatusCode)
		}

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		reviews, err = parseRSSJSON(data)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("appstore: fetch rss page %d: %w", page, err)
	}
	return reviews, nil
}

func (s *rssSource) pageURL(page int) string {
	if s.baseURL != "" {
		return s.baseURL
	}
	return fmt.Sprintf(
		"https://itunes.apple.com/%s/rss/customerreviews/page=%d/id=%s/sortby=mostrecent/json",
		s.country, page, s.appID,
	)
}
