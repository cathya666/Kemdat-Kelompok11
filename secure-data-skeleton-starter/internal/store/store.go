// Package store holds the SQL queries. PROVIDED here: the Store type, ListAuditLogs and
// LatestRelease (use them as worked examples). YOURS: the five queries in queries.go.
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"onprem_release/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	DB *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Store { return &Store{DB: db} }

// ---- audit log ----

type AuditFilter struct {
	Username string
	From     *time.Time
	To       *time.Time
	Limit    int
}

// ListAuditLogs returns the newest entries first. Filters are optional.
// fmt.Sprintf only numbers the placeholders; values always travel in args.
func (s *Store) ListAuditLogs(ctx context.Context, f AuditFilter) ([]model.AuditLog, error) {
	query := `SELECT id, timestamp, user_id, COALESCE(username, ''), method, path, COALESCE(query, ''),
	                 status_code, ip_address, COALESCE(user_agent, '')
	          FROM audit_logs WHERE 1=1`
	args := []any{}
	if f.Username != "" {
		args = append(args, f.Username)
		query += fmt.Sprintf(" AND username = $%d", len(args))
	}
	if f.From != nil {
		args = append(args, *f.From)
		query += fmt.Sprintf(" AND timestamp >= $%d", len(args))
	}
	if f.To != nil {
		args = append(args, *f.To)
		query += fmt.Sprintf(" AND timestamp <= $%d", len(args))
	}
	args = append(args, f.Limit)
	query += fmt.Sprintf(" ORDER BY timestamp DESC, id DESC LIMIT $%d", len(args))

	rows, err := s.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []model.AuditLog{}
	for rows.Next() {
		var l model.AuditLog
		if err := rows.Scan(&l.ID, &l.Timestamp, &l.UserID, &l.Username, &l.Method, &l.Path, &l.Query,
			&l.StatusCode, &l.IPAddress, &l.UserAgent); err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, rows.Err()
}

// ---- releases ----

type Release struct {
	ID        int
	CreatedAt time.Time
	CreatedBy string
	Report    string // JSON text
	Data      string // JSON text (array of released rows)
}

func (s *Store) LatestRelease(ctx context.Context) (*Release, error) {
	var r Release
	err := s.DB.QueryRow(ctx,
		`SELECT id, created_at, created_by, report, data FROM releases ORDER BY id DESC LIMIT 1`).
		Scan(&r.ID, &r.CreatedAt, &r.CreatedBy, &r.Report, &r.Data)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}
