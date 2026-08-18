package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
)

func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestTrendsEndpointReturnsEmptyArrayNotNull(t *testing.T) {
	st := openTestStore(t)
	srv := httptest.NewServer(NewRouter(st, Options{}))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/trends?status=active")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var body map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	raw, ok := body["trends"]
	if !ok {
		t.Fatal("missing trends key")
	}
	if string(raw) == "null" {
		t.Error(`trends = null, want []`)
	}
	if string(raw) != "[]" {
		t.Errorf("trends = %s, want []", raw)
	}
}
