package appstore

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

type APIConfig struct {
	AppStoreID     string
	IssuerID       string
	KeyID          string
	PrivateKeyPath string
	HTTPClient     *http.Client
}

type apiSource struct {
	appStoreID string
	issuerID   string
	keyID      string
	client     *http.Client
	key        *ecdsa.PrivateKey
	token      string
	tokenExp   time.Time
}

func NewAPISource(cfg APIConfig) (ingest.ReviewSource, error) {
	if cfg.IssuerID == "" || cfg.KeyID == "" || cfg.PrivateKeyPath == "" {
		return nil, fmt.Errorf("appstore: issuer_id, key_id, and private_key_path required")
	}
	if cfg.AppStoreID == "" {
		return nil, fmt.Errorf("appstore: app store id required")
	}

	key, err := loadPrivateKey(cfg.PrivateKeyPath)
	if err != nil {
		return nil, err
	}

	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	return &apiSource{
		appStoreID: cfg.AppStoreID,
		issuerID:   cfg.IssuerID,
		keyID:      cfg.KeyID,
		client:     client,
		key:        key,
	}, nil
}

func (s *apiSource) Name() string {
	return "app_store"
}

func (s *apiSource) Fetch(ctx context.Context, opts ingest.FetchOpts) ([]ingest.Review, error) {
	token, err := s.authToken()
	if err != nil {
		return nil, err
	}

	var all []ingest.Review
	nextURL := fmt.Sprintf(
		"https://api.appstoreconnect.apple.com/v1/apps/%s/customerReviews?limit=200&sort=-createdDate",
		s.appStoreID,
	)

	for nextURL != "" {
		pageReviews, linksNext, err := s.fetchPage(ctx, nextURL, token)
		if err != nil {
			return all, err
		}

		for _, r := range pageReviews {
			if opts.Since != nil && r.CreatedAt.Before(*opts.Since) {
				return all, nil
			}
			all = append(all, r)
		}

		nextURL = linksNext
	}

	return all, nil
}

func (s *apiSource) authToken() (string, error) {
	now := time.Now().UTC()
	if s.token != "" && now.Before(s.tokenExp.Add(-time.Minute)) {
		return s.token, nil
	}

	token, exp, err := buildJWT(s.key, s.issuerID, s.keyID, now)
	if err != nil {
		return "", err
	}
	s.token = token
	s.tokenExp = exp
	return token, nil
}

func (s *apiSource) fetchPage(ctx context.Context, url, token string) ([]ingest.Review, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", fmt.Errorf("appstore: build api request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	var data []byte
	err = ingest.DoWithRetry(ctx, ingest.RetryConfig{}, func() error {
		resp, err := s.client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("appstore: api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		}

		data, err = io.ReadAll(resp.Body)
		return err
	})
	if err != nil {
		return nil, "", fmt.Errorf("appstore: fetch api page: %w", err)
	}

	reviews, nextURL, err := parseAPIReviewsResponse(data)
	if err != nil {
		return nil, "", err
	}
	return reviews, nextURL, nil
}

type customerReviewsResponse struct {
	Data  []customerReviewResource `json:"data"`
	Links struct {
		Next string `json:"next"`
	} `json:"links"`
}

type customerReviewResource struct {
	ID         string `json:"id"`
	Attributes struct {
		Rating           int    `json:"rating"`
		Title            string `json:"title"`
		Body             string `json:"body"`
		ReviewerNickname string `json:"reviewerNickname"`
		CreatedDate      string `json:"createdDate"`
		Territory        string `json:"territory"`
	} `json:"attributes"`
}

func parseAPIReviewsResponse(data []byte) ([]ingest.Review, string, error) {
	var resp customerReviewsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, "", fmt.Errorf("appstore: parse api reviews json: %w", err)
	}

	reviews := make([]ingest.Review, 0, len(resp.Data))
	for _, item := range resp.Data {
		if item.ID == "" {
			continue
		}
		createdAt := time.Now().UTC().Truncate(time.Second)
		if item.Attributes.CreatedDate != "" {
			if t, err := time.Parse(time.RFC3339, item.Attributes.CreatedDate); err == nil {
				createdAt = t.UTC()
			}
		}
		reviews = append(reviews, ingest.Review{
			Store:      ingest.StoreAppStore,
			ReviewID:   item.ID,
			Author:     item.Attributes.ReviewerNickname,
			Rating:     item.Attributes.Rating,
			Title:      item.Attributes.Title,
			Body:       item.Attributes.Body,
			Country:    item.Attributes.Territory,
			CreatedAt:  createdAt,
		})
	}

	return reviews, resp.Links.Next, nil
}
