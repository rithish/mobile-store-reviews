package store

import (
	"context"
	"testing"
)

func TestLLMCachePutGet(t *testing.T) {
	st := openMigrated(t)
	defer st.Close()
	ctx := context.Background()

	_, ok, err := st.GetLLMCache(ctx, "hash1")
	if err != nil {
		t.Fatalf("GetLLMCache: %v", err)
	}
	if ok {
		t.Fatal("expected cache miss")
	}

	if err := st.PutLLMCache(ctx, LLMCacheEntry{
		TextHash: "hash1", Model: "gpt-x", Type: "bug",
		Themes: []string{"payment"}, Confidence: 0.9,
	}); err != nil {
		t.Fatalf("PutLLMCache: %v", err)
	}

	entry, ok, err := st.GetLLMCache(ctx, "hash1")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected cache hit")
	}
	if entry.Type != "bug" || len(entry.Themes) != 1 || entry.Themes[0] != "payment" {
		t.Errorf("unexpected entry: %+v", entry)
	}
}
