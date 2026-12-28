// Package handler contains the HTTP handlers.
// PROVIDED: handler.go, audit.go, public.go, routes.go.
// YOURS: auth.go (task A1) and release.go (task R5).
package handler

import (
	"net/http"

	"onprem_release/internal/config"
	"onprem_release/internal/httpx"
	"onprem_release/internal/policy"
	"onprem_release/internal/store"
)

type Handler struct {
	Store  *store.Store
	Cfg    *config.Config
	Policy *policy.Policy
}

func New(s *store.Store, cfg *config.Config, p *policy.Policy) *Handler {
	return &Handler{Store: s, Cfg: cfg, Policy: p}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.Store.DB.Ping(r.Context()); err != nil {
		httpx.Error(w, http.StatusServiceUnavailable, "database unreachable")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
