package api

import (
	"net/http"
	"strconv"

	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
)

// NewRouter builds the HTTP handler tree.
func NewRouter(st *store.Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	if st != nil {
		h := &handlers{store: st}
		mux.HandleFunc("GET /api/metrics/daily", h.handleMetricsDaily)
		mux.HandleFunc("GET /api/trends", h.handleTrends)
		mux.HandleFunc("GET /api/overview", h.handleOverview)
		mux.HandleFunc("GET /api/reviews", h.handleReviews)
		mux.HandleFunc("PUT /api/reviews/{id}/tags", h.handleReviewTags)
		mux.HandleFunc("GET /api/labels", h.handleLabels)
		mux.HandleFunc("GET /api/reports", h.handleReportsList)
		mux.HandleFunc("GET /api/reports/{id}", h.handleReportByID)
		mux.Handle("/", newSPAHandler())
	}
	return mux
}

type handlers struct {
	store *store.Store
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handlers) handleMetricsDaily(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dimension := r.URL.Query().Get("dimension")
	limit := 500
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	metrics, err := h.store.ListMetricsDailyFiltered(ctx, dimension, limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"metrics": metrics})
}

func (h *handlers) handleTrends(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	status := r.URL.Query().Get("status")
	trends, err := h.store.ListTrends(ctx, status)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"trends": trends})
}
