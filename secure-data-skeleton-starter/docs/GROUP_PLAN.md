# Group plan: who does what

This is a suggestion. You may split the work differently, but write the real split in the report and on slide 1 and 11.
In the Q&A the lecturer asks **every** member about **every** part, so each task also has to be *reviewed*:
the reviewer reads the code, runs its check, and must be able to explain it.

## Tasks, files and checks
| Task | File | Check | Needs first |
|---|---|---|---|
| A2 password hashing | `internal/auth/password.go` | `go test ./internal/auth -run Password -v` | – |
| A3 JWT RS256 | `internal/auth/jwt.go` | `go test ./internal/auth -run 'Token\|Validate' -v` | – |
| S1, S2 find a user | `internal/store/queries.go` | `make test` (after `make seed`) | A2 (for `make seed`) |
| A1 login and lockout | `internal/handler/auth.go` | `make check-api` | A2, A3, S1 |
| A4 AuthN | `internal/middleware/authn.go` | `go test ./internal/middleware -v`, `make check-api` | A3, S2 |
| A5 RequireRole | `internal/middleware/authz.go` | `go test ./internal/middleware -v` | – |
| A6 Audit, S4 insert log | `internal/middleware/audit.go`, `queries.go` | `make check-api` | – |
| R1 to R4 anonymization | `internal/anonymize/anonymize.go` | `go test ./internal/anonymize -v` | – |
| S3, S5, R5 release endpoint | `queries.go`, `internal/handler/release.go` | `make check-api` | R1 to R4, A4, A5 |
| B1 to B3 backup, restore, drill | `scripts/*.sh` | `make check-backup` | – |
| S hardening | `.env`, file permissions, `policy.json` | `make security-check` | B1 (the backup folder) |

## Using AI
AI is allowed as a learning aid. Save the prompts you used and note what you changed: they go
into the report appendix.
