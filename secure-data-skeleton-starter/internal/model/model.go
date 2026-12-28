// PROVIDED: data types shared by the store, handlers and middleware.
package model

import (
	"context"
	"time"
)

type User struct {
	ID           int
	Username     string
	PasswordHash string
	Role         string
}

// Participant is one row of the raw data (personal data!).
type Participant struct {
	ID              int    `json:"id"`
	FullName        string `json:"full_name"`
	Phone           string `json:"phone"`
	Age             int    `json:"age"`
	Gender          string `json:"gender"`
	PostalCode      string `json:"postal_code"`
	Occupation      string `json:"occupation"`
	HealthCondition string `json:"health_condition"`
}

type AuditLog struct {
	ID         int       `json:"id"`
	Timestamp  time.Time `json:"timestamp"`
	UserID     *int      `json:"user_id"`
	Username   string    `json:"username"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	Query      string    `json:"query"`
	StatusCode int       `json:"status_code"`
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
}

// UserContext is what AuthN puts into the request context.
type UserContext struct {
	ID       int
	Username string
	Role     string
}

// AuditInfo is filled in by AuthN / Login so that the Audit middleware, which
// wraps them from the outside, can log a verified identity.
type AuditInfo struct {
	UserID   *int
	Username string
}

type ctxKey string

const (
	userCtxKey  ctxKey = "user"
	auditCtxKey ctxKey = "audit"
)

func ContextWithUser(ctx context.Context, u UserContext) context.Context {
	return context.WithValue(ctx, userCtxKey, u)
}

func UserFromContext(ctx context.Context) (UserContext, bool) {
	u, ok := ctx.Value(userCtxKey).(UserContext)
	return u, ok
}

func ContextWithAuditInfo(ctx context.Context, a *AuditInfo) context.Context {
	return context.WithValue(ctx, auditCtxKey, a)
}

func AuditInfoFromContext(ctx context.Context) *AuditInfo {
	a, _ := ctx.Value(auditCtxKey).(*AuditInfo)
	return a
}
