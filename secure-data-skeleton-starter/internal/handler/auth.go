package handler

import (
    "errors"
    "net/http"
    "strings"
    "sync"
    "time"

    "onprem_release/internal/auth"
    "onprem_release/internal/httpx"
    "onprem_release/internal/model"
    "onprem_release/internal/store"
)

type loginRequest struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

var (
    lockMu      sync.Mutex
    failedCount = make(map[string]int)
    lockedUntil = make(map[string]time.Time)
)

const (
    maxFailedAttempts = 5
    lockoutDuration   = 15 * time.Minute
)

// Hash dummy untuk menyamakan proses verifikasi username yang tidak ditemukan.
var dummyHash = func() string {
    hash, err := auth.HashPassword("dummy-password-for-login")
    if err != nil {
        panic(err)
    }
    return hash
}()

func isAccountLocked(username string) bool {
    lockMu.Lock()
    defer lockMu.Unlock()

    until, exists := lockedUntil[username]

    if !exists {
        return false
    }

    if time.Now().Before(until) {
        return true
    }

    delete(lockedUntil, username)
    delete(failedCount, username)

    return false
}

func recordFailedAttempt(username string) {
    lockMu.Lock()
    defer lockMu.Unlock()

    failedCount[username]++

    if failedCount[username] >= maxFailedAttempts {
        lockedUntil[username] = time.Now().Add(lockoutDuration)
    }
}

func resetFailedAttempt(username string) {
    lockMu.Lock()
    defer lockMu.Unlock()

    delete(failedCount, username)
    delete(lockedUntil, username)
}

// Login menangani POST /api/v1/login.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
    var req loginRequest

    // 1. Membaca request JSON.
    if err := httpx.DecodeJSON(w, r, &req); err != nil {
        httpx.Error(w, http.StatusBadRequest, "invalid request body")
        return
    }

    req.Username = strings.TrimSpace(req.Username)

    // 2. Memastikan field wajib terisi.
    if req.Username == "" || req.Password == "" {
        httpx.Error(w, http.StatusBadRequest, "username and password are required")
        return
    }

    // 3. Mengirim username percobaan ke audit middleware.
    info := model.AuditInfoFromContext(r.Context())

    if info != nil {
        info.Username = req.Username
    }

    // 4. Memeriksa account lockout.
    if isAccountLocked(req.Username) {
        httpx.Error(w, http.StatusTooManyRequests, "account temporarily locked")
        return
    }

    // 5. Mencari user di database.
    user, err := h.Store.GetUserByUsername(
        r.Context(),
        req.Username,
    )

    if err != nil {
        if errors.Is(err, store.ErrNotFound) {
            // Tetap melakukan bcrypt agar waktu respons lebih seragam.
            auth.CheckPassword(req.Password, dummyHash)

            recordFailedAttempt(req.Username)

            httpx.Error(
                w,
                http.StatusUnauthorized,
                "invalid credentials",
            )
            return
        }

        httpx.ServerError(w, err)
        return
    }

    // 6. Memverifikasi password.
    if !auth.CheckPassword(req.Password, user.PasswordHash) {
        recordFailedAttempt(req.Username)

        httpx.Error(
            w,
            http.StatusUnauthorized,
            "invalid credentials",
        )
        return
    }

    // 7. Login berhasil, reset counter.
    resetFailedAttempt(req.Username)

    // 8. Membuat JWT.
    token, err := auth.GenerateToken(
        user,
        h.Cfg.JWTTTL,
    )

    if err != nil {
        httpx.ServerError(w, err)
        return
    }

    // 9. Mengisi identitas user untuk audit.
    if info != nil {
        id := user.ID
        info.UserID = &id
        info.Username = user.Username
    }

    // 10. Mengirim token.
    httpx.JSON(
        w,
        http.StatusOK,
        map[string]string{
            "token": token,
        },
    )
}