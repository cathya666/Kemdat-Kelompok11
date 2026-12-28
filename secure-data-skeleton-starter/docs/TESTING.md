# Testing and checks

You have three kinds of feedback. Use them while you write your solution, not only at the end.

| Kind | Command | Needs | What it tells you |
|---|---|---|---|
| Unit tests (Go) | `make test` | Go; the store tests also need `make up` and `make seed` | one function at a time: `ok` or `FAIL` with `got` and `want` |
| API check | `make check-api` | the server running (`make run` in another terminal) | your endpoints against `docs/API_CONTRACT.md`: PASS or FAIL lines |
| Backup check | `make check-backup` | `make up`; takes a few minutes | backup, restore, drill, RTO, RPO, corrupted backup |
| Security check | `make security-check` | `.env` and `keys/` | on-premise hardening: PASS or FAIL lines |

## Which command for which task

| Task | Command |
|---|---|
| R1 to R4 (anonymization functions) | `go test ./internal/anonymize -v` |
| A2 (password hashing) | `go test ./internal/auth -run Password -v` |
| A3 (JWT) | `go test ./internal/auth -run 'Token|Validate' -v` |
| A5 (RequireRole) and the AuthN checks that need no database | `go test ./internal/middleware -v` |
| S1 to S5 (SQL queries) | `make up`, then `make seed` (needs A2), then `make test` |
| A1, A4, A6, R5 (login, AuthN, audit, release) | `make run`, then in another terminal `make check-api` |
| B1 to B3 (backup scripts) | `make check-backup` |
| Hardening | `make security-check` |

Suggested order: A2, A3, S1, S2 (so login can work), then A1, A4, A5, A6, then S3 to S5 and R1 to R5, then B1 to B3.

## Running and reading Go tests
```
make test                                  # every test (loads .env, so the store tests can reach the database)
go test ./internal/anonymize -v            # one package, one line per test
go test ./internal/anonymize -run TestAgeRange -v     # one test only (the name after -run is a pattern)
go test ./... -count=1                     # run again without the cache
```
A failing test looks like this. Read the test file: its comments say what the rule is.
```
--- FAIL: TestAgeRange (0.00s)
    anonymize_test.go:25: AgeRange(34, 10) = "", want "30-39"
```
- `go test` directly does not load `.env`; the store tests then skip themselves ("run with make test"). Use `make test`.
- A skipped test is not a pass: if you see `SKIP` for the store tests, start the database and seed it.
- Unfinished code fails on purpose (`not implemented yet`), so the first run is red.

## Trying the API by hand (curl)
You already know APIs; trying a request yourself is the fastest way to understand a FAIL line.
Start the server (`make run`) and use a second terminal:
```
# log in and keep the token in a shell variable
TOKEN=$(curl -s -X POST http://127.0.0.1:8080/api/v1/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"password123"}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["token"])')

curl -i -X POST http://127.0.0.1:8080/api/v1/release -H "Authorization: Bearer $TOKEN"            # 201 (admin)
curl -i -X POST http://127.0.0.1:8080/api/v1/release -H "Authorization: Bearer $TOKEN" -d '{"k":10}'   # what happens to the data?
curl -s http://127.0.0.1:8080/api/v1/public/release | python3 -m json.tool | head -40                  # public, no token
curl -s "http://127.0.0.1:8080/api/v1/audit-logs?limit=5" -H "Authorization: Bearer $TOKEN" | python3 -m json.tool
curl -i http://127.0.0.1:8080/api/v1/audit-logs                                                         # 401: no token
```
Please use the existing `SEED_PASSWORD`. Postman or the VS Code REST client work just as well.
Paste the outputs you use in the report into its appendix.

## Reading the check scripts
`PASS` and `FAIL` lines, one per rule. A `FAIL` line ends with `->` and a hint. Fix the first failure first:
later ones often follow from it (for example, if login does not work, most API checks fail).
`make check-api` locks the account `lockout_test` on purpose; restart the server (`make run`) to unlock it.

