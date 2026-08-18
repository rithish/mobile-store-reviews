package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
	"git.redbus.com/platforms/mobile-store-reviews/internal/tagging"
)

func TestLabelsAndHumanTagCorrection(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	_, err := st.UpsertReviews(ctx, []ingest.Review{{
		Store: ingest.StoreGooglePlay, ReviewID: "tag1", Rating: 2, Body: "crash",
	}})
	if err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := st.DB().QueryRow("SELECT id FROM reviews LIMIT 1;").Scan(&id); err != nil {
		t.Fatal(err)
	}
	_ = st.ReplaceAutoTags(ctx, id, []tagging.Tag{{
		ReviewID: id, Dimension: tagging.DimensionType, Label: "other", Source: tagging.SourceRule,
	}})

	srv := httptest.NewServer(NewRouter(st, Options{}))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/labels")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var labels map[string][]string
	if err := json.NewDecoder(resp.Body).Decode(&labels); err != nil {
		t.Fatal(err)
	}
	if len(labels["types"]) != 4 {
		t.Errorf("types = %v", labels["types"])
	}

	body, _ := json.Marshal(map[string]any{"type": "bug", "themes": []string{"payment"}})
	req, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("%s/api/reviews/%d/tags", srv.URL, id), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	putResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer putResp.Body.Close()
	if putResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT status = %d", putResp.StatusCode)
	}

	tags, err := st.TagsForReview(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 {
		t.Fatalf("tags = %+v", tags)
	}
}
