package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"onprem_release/internal/httpx"
	"onprem_release/internal/store"
)

// PublicRelease serves the latest anonymized release. No login needed: it
// contains only k-anonymous, l-diverse rows. The response declares which columns
// are the quasi-identifiers and which is the sensitive attribute.
func (h *Handler) PublicRelease(w http.ResponseWriter, r *http.Request) {
	rel, err := h.Store.LatestRelease(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "no release has been published yet")
		return
	}
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	var rep struct {
		K int `json:"k_target"`
		L int `json:"l_target"`
	}
	if err := json.Unmarshal([]byte(rel.Report), &rep); err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"release_id":        rel.ID,
		"created_at":        rel.CreatedAt,
		"k":                 rep.K,
		"l":                 rep.L,
		"quasi_identifiers": []string{"age_range", "gender", "postal_prefix", "occupation_group"},
		"sensitive":         "health_condition",
		"report":            json.RawMessage(rel.Report),
		"rows":              json.RawMessage(rel.Data),
	})
}
