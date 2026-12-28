package handler

import (
	"net/http"

	"onprem_release/internal/middleware"
)

// chain wraps h with the middlewares; the FIRST one listed is the OUTERMOST.
//   chain(h, audit, authn, admin)  =>  request -> audit -> authn -> admin -> h
func chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// Routes wires every endpoint. PROVIDED.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	audit := middleware.Audit(h.Store)
	authn := middleware.AuthN(h.Store)
	admin := middleware.RequireRole("admin")

	mux.HandleFunc("GET /healthz", h.Health)
	mux.Handle("POST /api/v1/login", chain(http.HandlerFunc(h.Login), audit))
	mux.Handle("GET /api/v1/public/release", chain(http.HandlerFunc(h.PublicRelease), audit))
	mux.Handle("POST /api/v1/release", chain(http.HandlerFunc(h.CreateRelease), audit, authn, admin))
	mux.Handle("GET /api/v1/audit-logs", chain(http.HandlerFunc(h.ListAuditLogs), audit, authn, admin))

	return mux
}
