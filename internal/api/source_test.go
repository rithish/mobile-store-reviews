package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSourceEndpointReflectsOptions(t *testing.T) {
	st := openTestStore(t)
	opts := Options{
		AppName:           "BusLane",
		GooglePlayPackage: "com.buslane.app",
		AppStoreSlug:      "buslane-bus-tickets",
		AppStoreID:        "12345",
		AppStoreCountry:   "in",
	}
	srv := httptest.NewServer(NewRouter(st, opts))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/source")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"app_name":            "BusLane",
		"google_play_package": "com.buslane.app",
		"app_store_slug":      "buslane-bus-tickets",
		"app_store_id":        "12345",
		"app_store_country":   "in",
	}
	for key, wantValue := range want {
		if body[key] != wantValue {
			t.Errorf("%s = %q, want %q", key, body[key], wantValue)
		}
	}
}

func TestSyncStatusOnEmptyDatabase(t *testing.T) {
	st := openTestStore(t)
	srv := httptest.NewServer(NewRouter(st, Options{}))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/sync-status")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	// No run yet is a normal state, not an error: 200 with an empty sentinel.
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["finished_at"] != "" {
		t.Errorf("finished_at = %q, want empty", body["finished_at"])
	}
}
