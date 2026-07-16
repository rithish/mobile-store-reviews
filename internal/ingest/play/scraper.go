package play

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

const (
	defaultBatchURL           = "https://play.google.com/_/PlayStoreUi/data/batchexecute"
	defaultIncrementalPages   = 1
	defaultBackfillPages      = 50
	defaultReviewsPerPage     = 150
	defaultSortNewest         = 2
	batchExecutePrefix        = ")]}'"
)

type ScraperConfig struct {
	PackageName  string
	HTTPClient   *http.Client
	RequestDelay time.Duration
	BaseURL      string
}

type scraperSource struct {
	packageName  string
	client       *http.Client
	requestDelay time.Duration
	baseURL      string
}

func NewScraperSource(cfg ScraperConfig) ingest.ReviewSource {
	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	return &scraperSource{
		packageName:  cfg.PackageName,
		client:       client,
		requestDelay: cfg.RequestDelay,
		baseURL:      strings.TrimSuffix(cfg.BaseURL, "/"),
	}
}

func (s *scraperSource) Name() string {
	return "google_play"
}

func (s *scraperSource) Fetch(ctx context.Context, opts ingest.FetchOpts) ([]ingest.Review, error) {
	maxPages := opts.MaxPages
	if maxPages <= 0 {
		if opts.Backfill {
			maxPages = defaultBackfillPages
		} else {
			maxPages = defaultIncrementalPages
		}
	}

	var all []ingest.Review
	token := ""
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

		reviews, nextToken, err := s.fetchPage(ctx, token)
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
			all = append(all, r)
		}

		if nextToken == "" || nextToken == token {
			break
		}
		token = nextToken
	}
	return all, nil
}

func (s *scraperSource) fetchPage(ctx context.Context, token string) ([]ingest.Review, string, error) {
	reqURL, err := s.batchURL()
	if err != nil {
		return nil, "", err
	}

	body := buildBatchRequestBody(s.packageName, defaultSortNewest, defaultReviewsPerPage, token)
	form := url.Values{"f.req": {body}}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, "", fmt.Errorf("play: build batch request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=UTF-8")

	var reviews []ingest.Review
	var nextToken string
	err = ingest.DoWithRetry(ctx, ingest.RetryConfig{}, func() error {
		resp, err := s.client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("play: batch status %d", resp.StatusCode)
		}

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		reviews, nextToken, err = parseBatchExecuteResponse(data)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, "", fmt.Errorf("play: fetch reviews page: %w", err)
	}
	return reviews, nextToken, nil
}

func (s *scraperSource) batchURL() (string, error) {
	if s.baseURL != "" {
		return s.baseURL, nil
	}
	if s.packageName == "" {
		return "", fmt.Errorf("play: package name required")
	}
	return defaultBatchURL + "?hl=en", nil
}

func buildBatchRequestBody(packageName string, sort, count int, token string) string {
	tokenPart := "null"
	if token != "" {
		tokenPart = `"` + token + `"`
	}
	inner := fmt.Sprintf(
		`[null,null,[2,%d,[%d,null,%s]],["%s",7]]`,
		sort, count, tokenPart, packageName,
	)
	return fmt.Sprintf(`[[["UsvDTd",%q,null,"generic"]]]`, inner)
}

func parseBatchExecuteResponse(data []byte) ([]ingest.Review, string, error) {
	if len(data) == 0 {
		return nil, "", fmt.Errorf("play: empty batch response")
	}

	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, batchExecutePrefix) {
		trimmed = strings.TrimSpace(trimmed[len(batchExecutePrefix):])
	}

	if strings.HasPrefix(trimmed, "{") {
		return parseSimplifiedBatchResponse([]byte(trimmed))
	}

	start := strings.Index(trimmed, "[[")
	if start < 0 {
		return nil, "", fmt.Errorf("play: batch response missing payload")
	}
	trimmed = trimmed[start:]

	var outer []json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &outer); err != nil {
		return nil, "", fmt.Errorf("play: parse batch outer json: %w", err)
	}
	if len(outer) == 0 {
		return nil, "", fmt.Errorf("play: batch outer envelope empty")
	}

	var envelope []json.RawMessage
	if err := json.Unmarshal(outer[0], &envelope); err != nil {
		return nil, "", fmt.Errorf("play: parse batch envelope: %w", err)
	}
	if len(envelope) < 3 {
		return nil, "", fmt.Errorf("play: batch envelope too short")
	}

	var innerRaw string
	if err := json.Unmarshal(envelope[2], &innerRaw); err != nil {
		return nil, "", fmt.Errorf("play: parse batch inner payload: %w", err)
	}

	var inner []any
	if err := json.Unmarshal([]byte(innerRaw), &inner); err != nil {
		return nil, "", fmt.Errorf("play: parse batch inner json: %w", err)
	}

	reviews, err := reviewsFromInnerPayload(inner)
	if err != nil {
		return nil, "", err
	}
	return reviews, extractNextToken(inner), nil
}

type simplifiedBatchResponse struct {
	Reviews   []ingest.Review `json:"reviews"`
	NextToken string          `json:"nextToken"`
}

func parseSimplifiedBatchResponse(data []byte) ([]ingest.Review, string, error) {
	var simplified simplifiedBatchResponse
	if err := json.Unmarshal(data, &simplified); err != nil {
		return nil, "", fmt.Errorf("play: parse simplified batch json: %w", err)
	}
	for i := range simplified.Reviews {
		simplified.Reviews[i].Store = ingest.StoreGooglePlay
	}
	return simplified.Reviews, simplified.NextToken, nil
}

func reviewsFromInnerPayload(inner []any) ([]ingest.Review, error) {
	if len(inner) == 0 {
		return nil, nil
	}
	reviewItems, ok := inner[0].([]any)
	if !ok {
		return nil, fmt.Errorf("play: batch reviews list missing")
	}

	reviews := make([]ingest.Review, 0, len(reviewItems))
	for _, item := range reviewItems {
		raw, ok := item.([]any)
		if !ok {
			continue
		}
		review, ok := reviewFromRaw(raw)
		if !ok {
			continue
		}
		reviews = append(reviews, review)
	}
	return reviews, nil
}

func reviewFromRaw(raw []any) (ingest.Review, bool) {
	reviewID := stringAt(raw, 0)
	if reviewID == "" {
		return ingest.Review{}, false
	}

	author := ""
	if userInfo, ok := raw[1].([]any); ok {
		author = stringAt(userInfo, 0)
	}

	rating := intAt(raw, 2)
	title := stringAt(raw, 3)
	body := stringAt(raw, 4)
	if title == "" {
		title = titleFromBody(body)
	}
	appVersion := stringAt(raw, 10)

	createdAt := time.Now().UTC().Truncate(time.Second)
	if ts, ok := raw[5].([]any); ok && len(ts) > 0 {
		if seconds := int64At(ts, 0); seconds > 0 {
			createdAt = time.Unix(seconds, 0).UTC()
		}
	}

	return ingest.Review{
		Store:      ingest.StoreGooglePlay,
		ReviewID:   reviewID,
		Author:     author,
		Rating:     rating,
		Title:      title,
		Body:       body,
		AppVersion: appVersion,
		CreatedAt:  createdAt,
	}, true
}

func extractNextToken(inner []any) string {
	for i := len(inner) - 1; i >= 1; i-- {
		tokenInfo, ok := inner[i].([]any)
		if !ok || len(tokenInfo) == 0 {
			continue
		}
		token := stringAt(tokenInfo, len(tokenInfo)-1)
		if token != "" {
			return token
		}
	}
	return ""
}

func stringAt(values []any, idx int) string {
	if idx < 0 || idx >= len(values) || values[idx] == nil {
		return ""
	}
	switch v := values[idx].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatInt(int64(v), 10)
	default:
		return fmt.Sprint(v)
	}
}

func intAt(values []any, idx int) int {
	if idx < 0 || idx >= len(values) || values[idx] == nil {
		return 0
	}
	switch v := values[idx].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	default:
		return 0
	}
}

func int64At(values []any, idx int) int64 {
	if idx < 0 || idx >= len(values) || values[idx] == nil {
		return 0
	}
	switch v := values[idx].(type) {
	case float64:
		return int64(v)
	case int:
		return int64(v)
	case int64:
		return v
	default:
		return 0
	}
}
