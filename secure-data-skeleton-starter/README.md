# Secure Data System — starter skeleton

Final project, Keamanan Data. You finish a backend that holds synthetic personal data on an **on-premise** server
controls who may do what (**AAA**), publishes an **anonymized release**
(k-anonymity, l-diversity) and can be **backed up and restored**. You also write the Data Security Management Plan
(`docs/REPORT_TEMPLATE.docx`) and justify every decision in it.

## Requirements
Go (version in `go.mod`), Docker with Compose, `make`, `openssl`, Python 3 (for `make check-api`).
On Windows use WSL or Git Bash: the scripts are POSIX `sh`.

## Quick start
```
make setup     # creates .env and the RSA keys; then edit .env (DB_PASSWORD!) BEFORE the first make up
make tidy      # downloads Go dependencies
make up        # PostgreSQL in Docker, reachable from this machine only
make seed      # synthetic data (needs your auth.HashPassword )
make run       # API on http://127.0.0.1:8080
make test      # Go tests (red until you write the code)
```
`make reset` wipes the database and seeds again. Seeded accounts and the exact API are in `docs/API_CONTRACT.md`.
How to run the tests and checks: **`docs/TESTING.md`**. How to split the work in your group: **`docs/GROUP_PLAN.md`**.

> **DB_PASSWORD tip.** PostgreSQL takes the password only when its data volume is created (the first `make up`).
> If you change `DB_PASSWORD` later, run `make reset` once so the database and `.env` agree again.

## The plan drives the code
`policy.json` holds the numbers your plan decides: `k`, `l`, how coarsely to generalize, how much suppression
is acceptable, and the backup RPO, RTO and retention. Project rules: k at least 5, l at least 2, at most 40%
suppression. Set `"confirmed": true` when your group has approved the plan.

## What is provided and what you write
| Provided | You write |
|---|---|
| Docker Compose, schema, seed generator, config, routes, `policy.json` loader | **A1** login with lockout (`internal/handler/auth.go`) |
| `ListAuditLogs`, `LatestRelease` (worked examples), `GET /public/release` | **A2** password hashing (`internal/auth/password.go`) |
| Unit tests: anonymization, password, JWT, RequireRole, store | **A3** JWT RS256 issue and verify (`internal/auth/jwt.go`) |
| `make check-api`, `make check-backup`, `make security-check` | **A4–A6** AuthN, RequireRole and Audit middleware (`internal/middleware/`) |
| | **S1–S5** five SQL queries (`internal/store/queries.go`) |
| | **R1–R4** generalization and k/l grouping (`internal/anonymize/anonymize.go`) |
| | **R5** the release endpoint (`internal/handler/release.go`) |
| | **B1–B3** `scripts/backup.sh`, `restore.sh`, `drill.sh` |
| | **S** harden your setup until `make security-check` passes |

An unfinished endpoint or middleware answers `501`, and an unfinished script exits with an error, so nothing
half-done ever looks like it works.

The lecturer also runs a stricter acceptance check on your submitted working folder, with data you have never seen
and attacks that are not in the checks you can run. Understand the rules instead of tuning to your own data.

## What you hand in (KAK section 10)
| Deliverable | Notes |
|---|---|
| Working folder (zip, LMS only) | the whole project **including** `.env`, `keys/` and `backups/`; run `make backup` right before you zip it |
| Git repository link | **without** `.env`, `keys/` and `backups/` |
| Presentation slides | PPTX or PDF, at least 12 slides (content: KAK section 8) |
| Report (Rencana Manajemen Data dan Keamanan) | PDF made from `docs/REPORT_TEMPLATE.docx`, with the appendix outputs |

## Rules
- Go standard library for HTTP (`net/http`), `pgx`, `golang-jwt/jwt/v5`, `golang.org/x/crypto`. No web framework.
- SQL values go through placeholders (`$1`, `$2`); never build SQL with string joins.
- JWT is the only authentication mechanism. Never log or commit a password, token or key.
- Never commit `.env`, `keys/` or `backups/` (they are in `.gitignore`); a backup contains personal data.
- Do not edit `schema.sql` or `scripts/security-check.sh`.
