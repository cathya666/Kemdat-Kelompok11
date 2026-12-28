.PHONY: help setup keys tidy up down reset seed run test psql backup restore drill security-check check-api check-backup fmt

COMPOSE := docker compose
LOADENV := set -a; . ./.env; set +a;

help:
	@echo "make setup           create .env and RSA keys"
	@echo "make tidy            download Go dependencies"
	@echo "make up              start PostgreSQL (the on-premise database)"
	@echo "make seed            fill the database with synthetic data and users"
	@echo "make run             run the API"
	@echo "make test            run go test ./..."
	@echo "make backup          take a backup (scripts/backup.sh)"
	@echo "make restore FILE=.. restore a backup (scripts/restore.sh)"
	@echo "make drill           disaster drill: back up, break, restore, measure RTO"
	@echo "make security-check  check the on-premise hardening"
	@echo "make check-api       check the running API against the contract (start make run first)"
	@echo "make check-backup    check your backup scripts (takes a few minutes)"
	@echo "make reset           wipe the database and seed again"
	@echo "make psql            open a psql shell"

setup: .env keys

.env:
	@cp .env.example .env
	@echo "created .env"

keys:
	@mkdir -p keys
	@[ -f keys/private.pem ] || openssl genrsa -out keys/private.pem 2048
	@[ -f keys/public.pem ] || openssl rsa -in keys/private.pem -pubout -out keys/public.pem

tidy:
	go mod tidy

up: .env
	$(COMPOSE) up -d --wait

down:
	$(COMPOSE) down

seed: up
	@$(LOADENV) go run ./cmd/seed

reset: .env
	$(COMPOSE) down -v
	$(MAKE) seed

run: setup
	@$(LOADENV) go run ./cmd/server

test:
	@$(LOADENV) go test ./...

backup: up
	@$(LOADENV) sh scripts/backup.sh

restore: up
	@$(LOADENV) sh scripts/restore.sh $(FILE)

drill: up
	@$(LOADENV) sh scripts/drill.sh

security-check:
	@sh scripts/security-check.sh

psql: up
	$(COMPOSE) exec db sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

check-api:
	@$(LOADENV) python3 scripts/check_api.py

check-backup: up
	@$(LOADENV) sh scripts/check-backup.sh

fmt:
	gofmt -l -w .
	go vet ./...
