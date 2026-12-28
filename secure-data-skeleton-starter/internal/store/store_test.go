package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"onprem_release/internal/config"
	"onprem_release/internal/db"
	"onprem_release/internal/model"
)

// These tests talk to your development database. Start it first:
//   make up && make seed      (then run: make test)
// They are skipped, not failed, when the database is not reachable.
func testStore(t *testing.T) *Store {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Skip("database settings are missing: run the tests with `make test`")
	}
	pool, err := db.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		t.Skip("database not reachable: run `make up` and `make seed` first")
	}
	t.Cleanup(pool.Close)
	return New(pool)
}

func TestGetUserByUsername(t *testing.T) {
	s, ctx := testStore(t), context.Background()
	u, err := s.GetUserByUsername(ctx, "admin")
	if err != nil {
		t.Fatalf("admin must exist after make seed: %v", err)
	}
	if u.Username != "admin" || u.Role != "admin" || u.PasswordHash == "" || u.ID == 0 {
		t.Errorf("unexpected user: %+v", u)
	}
	if _, err := s.GetUserByUsername(ctx, "no_such_user"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown user must give ErrNotFound, got %v", err)
	}
}

func TestGetUserByID(t *testing.T) {
	s, ctx := testStore(t), context.Background()
	admin, err := s.GetUserByUsername(ctx, "admin")
	if err != nil {
		t.Skipf("needs GetUserByUsername and seeded data: %v", err)
	}
	u, err := s.GetUserByID(ctx, admin.ID)
	if err != nil || u.Username != "admin" {
		t.Fatalf("GetUserByID(%d) = %+v, %v", admin.ID, u, err)
	}
	if _, err := s.GetUserByID(ctx, 999999); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown id must give ErrNotFound, got %v", err)
	}
}

func TestSQLInjectionInUsernameIsHarmless(t *testing.T) {
	s, ctx := testStore(t), context.Background()
	for _, evil := range []string{"' OR '1'='1", "admin'--", "x'; DROP TABLE users; --"} {
		if u, err := s.GetUserByUsername(ctx, evil); !errors.Is(err, ErrNotFound) {
			t.Errorf("username %q must find nobody (use placeholders!), got %+v, %v", evil, u, err)
		}
	}
}

func TestAllParticipants(t *testing.T) {
	s, ctx := testStore(t), context.Background()
	list, err := s.AllParticipants(ctx)
	if err != nil {
		t.Fatalf("AllParticipants: %v", err)
	}
	if len(list) != 612 {
		t.Errorf("got %d participants, want 612 (did you run make seed?)", len(list))
	}
	if len(list) > 0 && (list[0].FullName == "" || list[0].Age == 0 || list[0].HealthCondition == "") {
		t.Errorf("rows are not scanned completely: %+v", list[0])
	}
}

func TestSaveAndLatestRelease(t *testing.T) {
	s, ctx := testStore(t), context.Background()
	id, err := s.SaveRelease(ctx, "admin", `{"k_target":5,"l_target":2}`, `[{"age_range":"30-39"}]`)
	if err != nil || id == 0 {
		t.Fatalf("SaveRelease = %d, %v", id, err)
	}
	t.Cleanup(func() { _, _ = s.DB.Exec(context.Background(), `DELETE FROM releases WHERE id = $1`, id) })
	rel, err := s.LatestRelease(ctx)
	if err != nil {
		t.Fatalf("LatestRelease: %v", err)
	}
	if rel.ID != id || rel.CreatedBy != "admin" || rel.Data != `[{"age_range":"30-39"}]` {
		t.Errorf("the latest release is not the one just saved: %+v", rel)
	}
}

func TestInsertAndListAuditLogs(t *testing.T) {
	s, ctx := testStore(t), context.Background()
	marker := "/test/" + time.Now().Format("150405.000000")
	t.Cleanup(func() { _, _ = s.DB.Exec(context.Background(), `DELETE FROM audit_logs WHERE path = $1`, marker) })

	err := s.InsertAuditLog(ctx, model.AuditLog{Method: "GET", Path: marker, StatusCode: 401, IPAddress: "127.0.0.1", UserAgent: "test"})
	if err != nil {
		t.Fatalf("InsertAuditLog: %v", err)
	}
	logs, err := s.ListAuditLogs(ctx, AuditFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListAuditLogs: %v", err)
	}
	found := false
	for _, l := range logs {
		if l.Path == marker {
			found = true
			if l.StatusCode != 401 || l.Method != "GET" || l.Username != "" || l.UserID != nil {
				t.Errorf("entry was stored wrongly (an empty username must be NULL): %+v", l)
			}
		}
	}
	if !found {
		t.Error("the entry just inserted is not in the list")
	}
}
