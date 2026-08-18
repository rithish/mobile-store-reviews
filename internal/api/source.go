package api

import "net/http"

func (h *handlers) handleSource(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"app_name":            h.opts.AppName,
		"google_play_package": h.opts.GooglePlayPackage,
		"app_store_slug":      h.opts.AppStoreSlug,
		"app_store_id":        h.opts.AppStoreID,
		"app_store_country":   h.opts.AppStoreCountry,
	})
}

func (h *handlers) handleSyncStatus(w http.ResponseWriter, r *http.Request) {
	status, ok, err := h.store.LatestSyncRun(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if !ok {
		// Never having synced is a normal state, not a 404.
		writeJSON(w, http.StatusOK, map[string]string{"source": "", "finished_at": "", "status": ""})
		return
	}
	writeJSON(w, http.StatusOK, status)
}
