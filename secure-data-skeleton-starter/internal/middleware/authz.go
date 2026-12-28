package middleware

import (
    "net/http"

    "onprem_release/internal/httpx"
    "onprem_release/internal/model"
)

func RequireRole(roles ...string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

            // 1. Mengambil informasi user dari context.
            user, exists := model.UserFromContext(r.Context())

            if !exists {
                httpx.Error(
                    w,
                    http.StatusUnauthorized,
                    "unauthorized",
                )
                return
            }

            // 2. Memeriksa role yang diizinkan.
            for _, role := range roles {
                if user.Role == role {
                    next.ServeHTTP(w, r)
                    return
                }
            }

            // 3. Role tidak memiliki izin.
            httpx.Error(
                w,
                http.StatusForbidden,
                "forbidden",
            )
        })
    }
}