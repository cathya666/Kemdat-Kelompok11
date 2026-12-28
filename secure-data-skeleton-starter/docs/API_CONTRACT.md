# API Contract

Base path `/api/v1` (except `/healthz`). JSON bodies. Errors: `{"error": "<message>"}`.
Authentication: `Authorization: Bearer <JWT>` (RS256). Roles: `admin`, `analyst`.
The grader uses exactly these endpoints and field names.

| Method and path | Who | Request | Success | Errors |
|---|---|---|---|---|
| `GET /healthz` (no prefix) | public | – | 200 `{"status":"ok"}` | 503 |
| `POST /login` | public | `{username, password}` | 200 `{"token": "..."}` | 400, 401 `invalid credentials`, 429 locked |
| `POST /release` | admin | optional `{k, l}` | 201 `{"release_id", "report"}` | 400, 401, 403, 422 |
| `GET /public/release` | public | – | 200 (see below) | 404 no release yet |
| `GET /audit-logs?limit=` | admin | – | 200 array, newest first (default 100, max 500) | 400, 401, 403 |

## Accounts
After `make seed`: `admin` (role admin), `analyst` (role analyst) and `lockout_test` (role analyst, used by the grader
to test the lockout). All use the password in `SEED_PASSWORD`.

## Authentication (login)
- The token is a JWT signed with RS256 and contains `user_id`, `username`, `role`, `iat`, `exp`.
- Passwords are stored hashed (bcrypt or Argon2id).
- A wrong password and an unknown user give the **same** 401 answer.
- **Lockout:** after 5 failed attempts in a row for one username, further logins for that username answer **429** for
  15 minutes, even with the correct password. A successful login resets the counter.
- A request is **401** when the token is missing, malformed, badly signed, expired, uses another algorithm (including
  `none`), or belongs to a user that no longer exists. It is **403** when the token is valid but the role is not allowed.

## Release
- `k` defaults to `policy.release.k` and `l` to `policy.release.l` (project rules: k at least 5, l at least 2). In the body,
  `k` must be 2 to 100 and `l` must be 1 to `k`, otherwise **400**.
- Quasi-identifier columns: `age_range`, `gender`, `postal_prefix`, `occupation_group`. Sensitive column: `health_condition`.
- Groups with fewer than `k` rows or fewer than `l` distinct sensitive values are removed. If nothing is left, or the
  suppressed percentage is above `release.max_suppression_pct` (at most 40: at least 60% of the rows must be
  published), answer **422** with `{"error": "...", "report": {...}}` and save nothing.
- A released row has only the quasi-identifier and sensitive columns. **Never** `full_name`, `phone` or `id`.

`GET /public/release` returns for the newest release:
```json
{"release_id": 1, "created_at": "...", "k": 5, "l": 2,
 "quasi_identifiers": ["age_range", "gender", "postal_prefix", "occupation_group"],
 "sensitive": "health_condition", "report": {...}, "rows": [{"age_range": "30-39", ...}]}
```
The grader computes k and l from `rows`, grouping by `quasi_identifiers`.

## Accounting (audit log)
Every request to `/login`, `/release`, `/public/release` and `/audit-logs` is recorded, **including denied requests
(401, 403) and lockouts (429)**. Each entry has: `timestamp`, `username` (only a verified name; for a login attempt the
attempted name), `method`, `path`, `status_code`, `ip_address` (the TCP peer, never `X-Forwarded-For`). Passwords and
tokens are never recorded.

## Backup and restore
`make backup`, `make restore FILE=...`, `make drill` as described in the README. A backup is `backup_YYYYmmdd_HHMMSS.sql.gz`
with a `.sha256` file next to it. `restore` refuses a file whose checksum does not match.
