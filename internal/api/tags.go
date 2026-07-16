package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"git.redbus.com/platforms/mobile-store-reviews/internal/tagging"
)

func (h *handlers) handleLabels(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"types":  tagging.AllTypes(),
		"themes": tagging.AllThemes(),
	})
}

type humanTagsRequest struct {
	Type   string   `json:"type"`
	Themes []string `json:"themes"`
}

func (h *handlers) handleReviewTags(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	var body humanTagsRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if body.Type == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type required"})
		return
	}
	if err := h.store.SetHumanTags(r.Context(), id, body.Type, body.Themes); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
