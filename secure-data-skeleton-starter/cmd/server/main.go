// PROVIDED: starts the API server.
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"onprem_release/internal/auth"
	"onprem_release/internal/config"
	"onprem_release/internal/db"
	"onprem_release/internal/handler"
	"onprem_release/internal/policy"
	"onprem_release/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	pol, err := policy.Load(cfg.PolicyPath)
	if err != nil {
		log.Fatalf("policy: %v", err)
	}
	pool, err := db.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v (did you run `make up`?)", err)
	}
	defer pool.Close()
	if err := auth.LoadKeys(cfg.JWTPrivateKeyPath, cfg.JWTPublicKeyPath); err != nil {
		log.Fatalf("RSA keys: %v (did you run `make setup`?)", err)
	}

	h := handler.New(store.New(pool), cfg, pol)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           h.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	log.Printf("listening on http://%s", cfg.Addr)
	log.Fatal(srv.ListenAndServe())
}
