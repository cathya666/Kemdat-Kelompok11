package handler

import (
	"net/http"
	"strconv"
	"time"

	"onprem_release/internal/httpx"
	"onprem_release/internal/store"
)

// ListAuditLogs (admin): newest first.
// Filters: ?username=  ?from=  ?to= (RFC 3339, e.g. 2026-11-25T00:00:00Z)  ?limit= (default 100, max 500)
func (h *Handler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.AuditFilter{Username: q.Get("username"), Limit: 100}

	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 500 {
			httpx.Error(w, http.StatusBadRequest, "limit must be between 1 and 500")
			return
		}
		f.Limit = n
	}
	for name, dst := range map[string]**time.Time{"from": &f.From, "to": &f.To} {
		if v := q.Get(name); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				httpx.Error(w, http.StatusBadRequest, name+" must be an RFC 3339 time")
				return
			}
			*dst = &t
		}
	}

	logs, err := h.Store.ListAuditLogs(r.Context(), f)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, logs)
}
