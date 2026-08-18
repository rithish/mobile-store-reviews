package api

import (
	"net/http"
	"strconv"

	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
)

func (h *handlers) handleOverview(w http.ResponseWriter, r *http.Request) {
	o, err := h.store.OverviewStats(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (h *handlers) handleReviews(w http.ResponseWriter, r *http.Request) {
	limit, offset := 50, 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			offset = n
		}
	}
	filter := store.ReviewFilter{
		Store:  r.URL.Query().Get("store"),
		Type:   r.URL.Query().Get("type"),
		Theme:  r.URL.Query().Get("theme"),
		Limit:  limit,
		Offset: offset,
	}
	reviews, err := h.store.ListReviews(r.Context(), filter)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	total, err := h.store.CountReviews(r.Context(), filter)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reviews": reviews, "total": total})
}
