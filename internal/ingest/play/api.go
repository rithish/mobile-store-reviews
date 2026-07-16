package play

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
	"google.golang.org/api/androidpublisher/v3"
	"google.golang.org/api/option"
)

type APIConfig struct {
	PackageName              string
	ServiceAccountJSONPath   string
}

type apiSource struct {
	packageName string
	service     *androidpublisher.Service
}

func NewAPISource(cfg APIConfig) (ingest.ReviewSource, error) {
	if cfg.ServiceAccountJSONPath == "" {
		return nil, fmt.Errorf("play: service account JSON path required")
	}
	if cfg.PackageName == "" {
		return nil, fmt.Errorf("play: package name required")
	}

	service, err := androidpublisher.NewService(
		context.Background(),
		option.WithCredentialsFile(cfg.ServiceAccountJSONPath),
	)
	if err != nil {
		return nil, fmt.Errorf("play: create android publisher client: %w", err)
	}

	return &apiSource{
		packageName: cfg.PackageName,
		service:     service,
	}, nil
}

func (s *apiSource) Name() string {
	return "google_play"
}

func (s *apiSource) Fetch(ctx context.Context, opts ingest.FetchOpts) ([]ingest.Review, error) {
	var all []ingest.Review
	token := ""

	for {
		call := s.service.Reviews.List(s.packageName).Context(ctx).MaxResults(100)
		if token != "" {
			call = call.Token(token)
		}

		resp, err := call.Do()
		if err != nil {
			return all, fmt.Errorf("play: list reviews: %w", err)
		}

		for _, review := range resp.Reviews {
			r, ok := reviewFromAPI(review)
			if !ok {
				continue
			}
			if opts.Since != nil && r.CreatedAt.Before(*opts.Since) {
				return all, nil
			}
			all = append(all, r)
		}

		if resp.TokenPagination == nil || resp.TokenPagination.NextPageToken == "" {
			break
		}
		next := resp.TokenPagination.NextPageToken
		if next == token {
			break
		}
		token = next
	}

	return all, nil
}

type reviewsListResponse struct {
	Reviews         []apiReview         `json:"reviews"`
	TokenPagination *apiTokenPagination `json:"tokenPagination"`
}

type apiTokenPagination struct {
	NextPageToken string `json:"nextPageToken"`
}

type apiReview struct {
	ReviewID   string       `json:"reviewId"`
	AuthorName string       `json:"authorName"`
	Comments   []apiComment `json:"comments"`
}

type apiComment struct {
	UserComment *apiUserComment `json:"userComment"`
}

type apiUserComment struct {
	Text             string          `json:"text"`
	StarRating       int             `json:"starRating"`
	LastModified     *apiTimestamp   `json:"lastModified"`
	AppVersionName   string          `json:"appVersionName"`
	ReviewerLanguage string          `json:"reviewerLanguage"`
}

type apiTimestamp struct {
	Seconds string `json:"seconds"`
}

func parseAPIReviewsResponse(data []byte) ([]ingest.Review, string, error) {
	var resp reviewsListResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, "", fmt.Errorf("play: parse api reviews json: %w", err)
	}

	reviews := make([]ingest.Review, 0, len(resp.Reviews))
	for _, review := range resp.Reviews {
		r, ok := reviewFromAPIPayload(review)
		if ok {
			reviews = append(reviews, r)
		}
	}

	nextToken := ""
	if resp.TokenPagination != nil {
		nextToken = resp.TokenPagination.NextPageToken
	}
	return reviews, nextToken, nil
}

func reviewFromAPI(review *androidpublisher.Review) (ingest.Review, bool) {
	if review == nil || review.ReviewId == "" {
		return ingest.Review{}, false
	}
	for _, comment := range review.Comments {
		if comment.UserComment == nil {
			continue
		}
		uc := comment.UserComment
		createdAt := time.Now().UTC().Truncate(time.Second)
		if uc.LastModified != nil && uc.LastModified.Seconds > 0 {
			createdAt = time.Unix(uc.LastModified.Seconds, 0).UTC()
		}
		return ingest.Review{
			Store:      ingest.StoreGooglePlay,
			ReviewID:   review.ReviewId,
			Author:     review.AuthorName,
			Rating:     int(uc.StarRating),
			Title:      titleFromBody(uc.Text),
			Body:       uc.Text,
			AppVersion: uc.AppVersionName,
			Country:    uc.ReviewerLanguage,
			CreatedAt:  createdAt,
		}, true
	}
	return ingest.Review{}, false
}

func reviewFromAPIPayload(review apiReview) (ingest.Review, bool) {
	if review.ReviewID == "" {
		return ingest.Review{}, false
	}
	for _, comment := range review.Comments {
		if comment.UserComment == nil {
			continue
		}
		uc := comment.UserComment
		createdAt := time.Now().UTC().Truncate(time.Second)
		if uc.LastModified != nil && uc.LastModified.Seconds != "" {
			if seconds, err := strconv.ParseInt(uc.LastModified.Seconds, 10, 64); err == nil && seconds > 0 {
				createdAt = time.Unix(seconds, 0).UTC()
			}
		}
		return ingest.Review{
			Store:      ingest.StoreGooglePlay,
			ReviewID:   review.ReviewID,
			Author:     review.AuthorName,
			Rating:     uc.StarRating,
			Title:      titleFromBody(uc.Text),
			Body:       uc.Text,
			AppVersion: uc.AppVersionName,
			Country:    uc.ReviewerLanguage,
			CreatedAt:  createdAt,
		}, true
	}
	return ingest.Review{}, false
}
