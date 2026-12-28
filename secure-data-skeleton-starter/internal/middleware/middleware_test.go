package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"onprem_release/internal/model"
)

func okHandler(called *bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*called = true
		w.WriteHeader(http.StatusOK)
	})
}

func TestRequireRole(t *testing.T) {
	tests := []struct {
		name string
		user *model.UserContext
		want int
	}{
		{"no user in the context", nil, http.StatusUnauthorized},
		{"analyst on an admin route", &model.UserContext{ID: 2, Username: "analyst", Role: "analyst"}, http.StatusForbidden},
		{"admin on an admin route", &model.UserContext{ID: 1, Username: "admin", Role: "admin"}, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			h := RequireRole("admin")(okHandler(&called))
			req := httptest.NewRequest(http.MethodGet, "/x", nil)
			if tt.user != nil {
				req = req.WithContext(model.ContextWithUser(req.Context(), *tt.user))
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
			if called != (tt.want == http.StatusOK) {
				t.Errorf("next handler called = %v, want %v", called, tt.want == http.StatusOK)
			}
		})
	}
}

// These requests must be refused before any database lookup, so no store is needed.
func TestAuthNRejectsMissingOrMalformedTokens(t *testing.T) {
	for _, header := range []string{"", "Bearer", "Bearer ", "Bearer abc.def", "Basic dXNlcjpwYXNz", "Token abc"} {
		called := false
		h := AuthN(nil)(okHandler(&called))
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("Authorization %q: status = %d, want 401", header, rec.Code)
		}
		if called {
			t.Errorf("Authorization %q: the next handler must not run", header)
		}
	}
}
