// PROVIDED (lecturer tooling): fills the database with synthetic data.
//   - 3 users, all with SEED_PASSWORD: admin (admin), analyst (analyst),
//     lockout_test (analyst, used by the grader to test the login lockout)
//   - 612 participants.
//
// It uses YOUR auth.HashPassword, so write that first. Safe to run repeatedly.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"

	"onprem_release/internal/auth"
	"onprem_release/internal/config"
	"onprem_release/internal/todo"

	"github.com/jackc/pgx/v5"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v (did you run `make up`?)", err)
	}
	defer conn.Close(ctx)

	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Fatalf("begin: %v", err)
	}
	defer tx.Rollback(ctx)

	must := func(_ any, err error) {
		if err != nil {
			log.Fatalf("seed: %v", err)
		}
	}

	must(tx.Exec(ctx, `TRUNCATE users, participants, releases, audit_logs RESTART IDENTITY CASCADE`))

	// ---- users (ids 1, 2, 3) ----
	for _, u := range []struct{ name, role string }{
		{"admin", "admin"}, {"analyst", "analyst"}, {"lockout_test", "analyst"},
	} {
		hash, err := auth.HashPassword(cfg.SeedPassword)
		if errors.Is(err, todo.ErrNotImplemented) {
			log.Fatalf("auth.HashPassword is not written yet: finish it, then run `make seed` again")
		}
		if err != nil {
			log.Fatalf("hash: %v", err)
		}
		must(tx.Exec(ctx, `INSERT INTO users (username, password_hash, role) VALUES ($1, $2, $3)`, u.name, hash, u.role))
	}

	// ---- participants ----
	rng := rand.New(rand.NewSource(cfg.SeedValue))
	first := []string{"Andi", "Budi", "Citra", "Dewi", "Eko", "Fajar", "Gita", "Hana", "Indra", "Joko", "Kiki", "Lina", "Maya", "Nando", "Putri", "Rizal", "Sari", "Tono", "Umar", "Vina"}
	last := []string{"Pratama", "Santoso", "Wijaya", "Hidayat", "Lestari", "Nugroho", "Saputra", "Kusuma", "Rahman", "Utami"}
	occupations := []string{"student", "teacher", "lecturer", "nurse", "doctor", "engineer", "developer", "trader"}
	postals := []string{"40257", "40264", "40132", "40135", "40375", "40378", "45363", "45361"}
	condition := func() string {
		switch n := rng.Intn(100); {
		case n < 40:
			return "none"
		case n < 60:
			return "hypertension"
		case n < 75:
			return "diabetes"
		case n < 90:
			return "asthma"
		default:
			return "anemia"
		}
	}
	insertP := func(age int, gender, postal, occ, cond string) {
		name := first[rng.Intn(len(first))] + " " + last[rng.Intn(len(last))]
		phone := fmt.Sprintf("08%010d", rng.Int63n(10_000_000_000))
		must(tx.Exec(ctx,
			`INSERT INTO participants (full_name, phone, age, gender, postal_code, occupation, health_condition)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`, name, phone, age, gender, postal, occ, cond))
	}
	for i := 0; i < 600; i++ {
		gender := "F"
		if rng.Intn(2) == 1 {
			gender = "M"
		}
		insertP(20+rng.Intn(40), gender, postals[rng.Intn(len(postals))], occupations[rng.Intn(len(occupations))], condition())
	}
	// A small, homogeneous group: k-anonymity alone would publish it, l-diversity removes it.
	for i := 0; i < 12; i++ {
		insertP(30+rng.Intn(6), "F", []string{"99001", "99002"}[i%2], "nurse", "asthma")
	}

	if err := tx.Commit(ctx); err != nil {
		log.Fatalf("commit: %v", err)
	}
	log.Printf("seed complete (SEED_VALUE=%d): 3 users, 612 participants", cfg.SeedValue)
}
