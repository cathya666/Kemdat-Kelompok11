package store

import (
	"context"
	"errors"

	"onprem_release/internal/model"

	"github.com/jackc/pgx/v5"
)

// The five queries below are YOURS. Study ListAuditLogs and LatestRelease in store.go
// first: they show how to run a query, scan the result, and turn "no rows" into ErrNotFound.
//
// Rules for every query:
//   - values reach SQL ONLY through placeholders ($1, $2, ...); never join strings
//   - the table and column names are in internal/db/schema.sql
//   - run `make test` (the store tests need `make up` and `make seed` first; see docs/TESTING.md)

// TASK S1 — find a user by username.
// SELECT id, username, password_hash, role FROM users WHERE username = <placeholder>
// Scan into a model.User. When there is no such user return ErrNotFound (look at pgx.ErrNoRows).
// S1 - Mencari user berdasarkan username.
func (s *Store) GetUserByUsername(
    ctx context.Context,
    username string,
) (*model.User, error) {

    var user model.User

    err := s.DB.QueryRow(
        ctx,
        `SELECT id, username, password_hash, role
         FROM users
         WHERE username = $1`,
        username,
    ).Scan(
        &user.ID,
        &user.Username,
        &user.PasswordHash,
        &user.Role,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return nil, ErrNotFound
    }

    if err != nil {
        return nil, err
    }

    return &user, nil
}

// TASK S2 — find a user by id. Same as S1, but WHERE id = <placeholder>. The AuthN middleware uses it.
// S2 - Mencari user berdasarkan ID.
func (s *Store) GetUserByID(
    ctx context.Context,
    id int,
) (*model.User, error) {

    var user model.User

    err := s.DB.QueryRow(
        ctx,
        `SELECT id, username, password_hash, role
         FROM users
         WHERE id = $1`,
        id,
    ).Scan(
        &user.ID,
        &user.Username,
        &user.PasswordHash,
        &user.Role,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return nil, ErrNotFound
    }

    if err != nil {
        return nil, err
    }

    return &user, nil
}

// TASK S3 — return every raw participant ordered by id (used only to build a release).
// Columns: id, full_name, phone, age, gender, postal_code, occupation, health_condition.
// Return an empty slice, not nil, when the table is empty. Do not forget rows.Close() and rows.Err().
// >>> [HABIBIE - JOB 2] S3 : mulai
func (s *Store) AllParticipants(ctx context.Context) ([]model.Participant, error) {
	rows, err := s.DB.Query(ctx,
		`SELECT id, full_name, phone, age, gender, postal_code, occupation, health_condition
		 FROM participants ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []model.Participant{}
	for rows.Next() {
		var p model.Participant
		if err := rows.Scan(&p.ID, &p.FullName, &p.Phone, &p.Age, &p.Gender,
			&p.PostalCode, &p.Occupation, &p.HealthCondition); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}
// <<< [HABIBIE - JOB 2] S3 : selesai

// TASK S4 — write one audit log row.
// Columns: user_id (may be NULL: l.UserID is a *int), username, method, path, query,
// status_code, ip_address, user_agent (id and timestamp are filled in automatically).
// An empty username must be stored as NULL (hint: NULLIF($n, ”)).
// S4 - Menyimpan audit log.
func (s *Store) InsertAuditLog(
    ctx context.Context,
    l model.AuditLog,
) error {

    _, err := s.DB.Exec(
        ctx,
        `INSERT INTO audit_logs (
            user_id,
            username,
            method,
            path,
            query,
            status_code,
            ip_address,
            user_agent
        )
        VALUES (
            $1,
            NULLIF($2, ''),
            $3,
            $4,
            $5,
            $6,
            $7,
            $8
        )`,
        l.UserID,
        l.Username,
        l.Method,
        l.Path,
        l.Query,
        l.StatusCode,
        l.IPAddress,
        l.UserAgent,
    )

    return err
}

// TASK S5 — save a release and return its new id.
// Table releases: created_by, report (JSON text), data (JSON text); id and created_at are automatic.
// Hint: INSERT ... RETURNING id, then Scan(&id).
// >>> [HABIBIE - JOB 2] S5 : mulai
func (s *Store) SaveRelease(ctx context.Context, createdBy, reportJSON, dataJSON string) (int, error) {
	var id int
	err := s.DB.QueryRow(ctx,
		`INSERT INTO releases (created_by, report, data) VALUES ($1, $2, $3) RETURNING id`,
		createdBy, reportJSON, dataJSON).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}
// <<< [HABIBIE - JOB 2] S5 : selesai
