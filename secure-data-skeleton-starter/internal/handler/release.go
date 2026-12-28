package handler

import (
	"net/http"

	"onprem_release/internal/httpx"
)

// TASK R5 — create a public release (admin only).
//
// POST /api/v1/release        body (optional): {"k": 5, "l": 2}
//
// 1. Read k and l from the body; when missing, use the policy values (h.Policy.Release).
//    Tip: decode into  struct{ K *int `json:"k"`; L *int `json:"l"` }  — a nil pointer means "not sent".
//    k must be 2..100 and l must be 1..k, otherwise answer 400.
//    (An empty body is fine: httpx.DecodeJSON returns io.EOF then.)
// 2. Load all participants (h.Store.AllParticipants) and call anonymize.Anonymize
//    with h.Policy.Release, k and l.
// 3. If nothing is left, or the suppressed percentage is above policy
//    release.max_suppression_pct, answer 422 with {"error": "...", "report": <report>}
//    and save nothing: the generalization in policy.json must be adjusted.
// 4. Otherwise save the release (h.Store.SaveRelease: the report and the released
//    rows as JSON text with encoding/json, created by the username in the request
//    context, see model.UserFromContext) and answer 201 {"release_id": ..., "report": <report>}.
// Server errors: httpx.ServerError. See docs/API_CONTRACT.md.
func (h *Handler) CreateRelease(w http.ResponseWriter, r *http.Request) {
	httpx.NotImplemented(w, "task R5: CreateRelease")
}
