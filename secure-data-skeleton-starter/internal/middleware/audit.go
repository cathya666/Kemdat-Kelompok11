package middleware

import (
    "context"
    "log"
    "net/http"

    "onprem_release/internal/httpx"
    "onprem_release/internal/model"
    "onprem_release/internal/store"
)

func Audit(s *store.Store) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

            // 1. Membuat informasi audit.
            info := &model.AuditInfo{}

            ctx := model.ContextWithAuditInfo(
                r.Context(),
                info,
            )

            r = r.WithContext(ctx)

            // 2. Mencatat status response.
            recorder := httpx.NewStatusRecorder(w)

            // 3. Menjalankan handler berikutnya.
            next.ServeHTTP(recorder, r)

            // 4. Membatasi username maksimal 50 karakter.
            username := []rune(info.Username)

            if len(username) > 50 {
                username = username[:50]
            }

            // 5. Menyiapkan audit log.
            auditLog := model.AuditLog{
                UserID:     info.UserID,
                Username:   string(username),
                Method:     r.Method,
                Path:       r.URL.Path,
                Query:      r.URL.RawQuery,
                StatusCode: recorder.Status,
                IPAddress:  httpx.ClientIP(r),
                UserAgent:  r.UserAgent(),
            }

            // 6. Menyimpan audit log meskipun request dibatalkan.
            if s == nil {
                log.Println("audit: store is nil")
                return
            }

            err := s.InsertAuditLog(
                context.WithoutCancel(r.Context()),
                auditLog,
            )

            if err != nil {
                log.Printf("audit insert failed: %v", err)
            }
        })
    }
}