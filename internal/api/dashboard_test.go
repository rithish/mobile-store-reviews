package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

func TestOverviewEndpoint(t *testing.T) {
	st := openTestStore(t)
	srv := httptest.NewServer(NewRouter(st, Options{}))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/overview")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["total_reviews"]; !ok {
		t.Errorf("body = %v", body)
	}
}

// TestReviewsWireFormatIncludesMetaFieldKeys guards the actual JSON wire format for
// app_version/country, not just the Go struct. Decoding into map[string]any (rather than
// the typed Review struct) means a typo in either json tag - e.g. `json:"app_versionX"` -
// would fail this test even though it would still compile, pass every Go test that
// decodes into the typed struct, and pass tsc and vitest, surfacing only as a silently
// truncated meta line in the Inbox.
func TestReviewsWireFormatIncludesMetaFieldKeys(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()

	if _, err := st.UpsertReviews(ctx, []ingest.Review{{
		Store: ingest.StoreGooglePlay, ReviewID: "wire1", Rating: 5,
		Title: "wire", Body: "format check", AppVersion: "9.9.9", Country: "SE",
		CreatedAt: time.Date(2026, 6, 22, 0, 0, 0, 0, time.UTC),
	}}); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(NewRouter(st, Options{}))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/reviews")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	var body struct {
		Reviews []map[string]any `json:"reviews"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Reviews) != 1 {
		t.Fatalf("len(reviews) = %d, want 1", len(body.Reviews))
	}

	review := body.Reviews[0]
	if got, ok := review["app_version"]; !ok || got != "9.9.9" {
		t.Errorf(`review["app_version"] = %v (present=%v), want "9.9.9"`, got, ok)
	}
	if got, ok := review["country"]; !ok || got != "SE" {
		t.Errorf(`review["country"] = %v (present=%v), want "SE"`, got, ok)
	}
}

func getStatus(t *testing.T, url string) int {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func TestSPAFallbackRewritesDeepLinks(t *testing.T) {
	st := openTestStore(t)
	srv := httptest.NewServer(NewRouter(st, Options{}))
	defer srv.Close()

	// A deep link must be rewritten to "/" rather than 404ing on its own,
	// so the two agree: 200 when the dashboard has been built into
	// internal/api/static/, 404 when it has not. Asserting they agree keeps
	// this test honest whether or not `make web` has run.
	root := getStatus(t, srv.URL+"/")
	deep := getStatus(t, srv.URL+"/trends")
	if root != deep {
		t.Errorf("deep link status = %d, root = %d; SPA fallback not applied", deep, root)
	}

	// A dotted path must NOT be rewritten - it is an asset request.
	if asset := getStatus(t, srv.URL+"/missing.js"); asset != http.StatusNotFound {
		t.Errorf("missing asset status = %d, want 404", asset)
	}
}

func TestReviewsEndpointReturnsTotal(t *testing.T) {
	st := openTestStore(t)
	srv := httptest.NewServer(NewRouter(st, Options{}))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/reviews?limit=5")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var body struct {
		Reviews []map[string]any `json:"reviews"`
		Total   *int             `json:"total"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Total == nil {
		t.Fatal("response has no total field")
	}
	if *body.Total != len(body.Reviews) {
		t.Errorf("total = %d, len(reviews) = %d", *body.Total, len(body.Reviews))
	}
}
