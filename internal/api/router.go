package api

import (
	"net/http"
	"strconv"

	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
)

// Options carries read-only config the API surfaces to the dashboard.
type Options struct {
	AppName           string
	GooglePlayPackage string
	AppStoreSlug      string
	AppStoreID        string
	AppStoreCountry   string
}

// NewRouter builds the HTTP handler tree.
func NewRouter(st *store.Store, opts Options) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	if st != nil {
		h := &handlers{store: st, opts: opts}
		mux.HandleFunc("GET /api/metrics/daily", h.handleMetricsDaily)
		mux.HandleFunc("GET /api/trends", h.handleTrends)
		mux.HandleFunc("GET /api/overview", h.handleOverview)
		mux.HandleFunc("GET /api/reviews", h.handleReviews)
		mux.HandleFunc("PUT /api/reviews/{id}/tags", h.handleReviewTags)
		mux.HandleFunc("GET /api/labels", h.handleLabels)
		mux.HandleFunc("GET /api/reports", h.handleReportsList)
		mux.HandleFunc("GET /api/reports/{id}", h.handleReportByID)
		mux.HandleFunc("GET /api/source", h.handleSource)
		mux.HandleFunc("GET /api/sync-status", h.handleSyncStatus)
		mux.Handle("/", newSPAHandler())
	}
	return mux
}

type handlers struct {
	store *store.Store
	opts  Options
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
