package middleware

import (
    "net/http"
    "strings"

    "onprem_release/internal/auth"
    "onprem_release/internal/httpx"
    "onprem_release/internal/model"
    "onprem_release/internal/store"
)

func AuthN(s *store.Store) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

            // 1. Membaca Authorization header.
            header := r.Header.Get("Authorization")
            parts := strings.Fields(header)

            if len(parts) != 2 ||
                !strings.EqualFold(parts[0], "Bearer") {
                httpx.Error(w, http.StatusUnauthorized, "unauthorized")
                return
            }

            // 2. Validasi JWT.
            claims, err := auth.ValidateToken(parts[1])

            if err != nil {
                httpx.Error(w, http.StatusUnauthorized, "unauthorized")
                return
            }

            // 3. Memastikan store tersedia.
            if s == nil {
                httpx.Error(w, http.StatusUnauthorized, "unauthorized")
                return
            }

            // 4. Memeriksa user masih ada di database.
            user, err := s.GetUserByID(
                r.Context(),
                claims.UserID,
            )

            if err != nil {
                httpx.Error(w, http.StatusUnauthorized, "unauthorized")
                return
            }

            // 5. Mengisi audit hanya setelah identitas terverifikasi.
            info := model.AuditInfoFromContext(r.Context())

            if info != nil {
                id := user.ID
                info.UserID = &id
                info.Username = user.Username
            }

            // 6. Role berasal dari database, bukan JWT.
            userCtx := model.UserContext{
                ID:       user.ID,
                Username: user.Username,
                Role:     user.Role,
            }

            ctx := model.ContextWithUser(
                r.Context(),
                userCtx,
            )

            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}