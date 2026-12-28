#!/bin/sh
# PROVIDED: checks the on-premise hardening of this machine. Run with: make security-check
# Every FAIL line says what to fix. Put the final output in your report.
FAILS=0
pass() { echo "PASS  $1"; }
fail() { echo "FAIL  $1"; FAILS=$((FAILS + 1)); }
perm() { stat -c '%a' "$1" 2>/dev/null || stat -f '%Lp' "$1" 2>/dev/null; }

[ -f .env ] || { echo "FAIL  .env not found: run make setup"; exit 1; }
set -a; . ./.env; set +a
BACKUP_DIR="${BACKUP_DIR:-backups}"

# 1. the database is reachable only from this machine
if grep -Eq '127\.0\.0\.1:\$\{DB_PORT' docker-compose.yml; then pass "database port is bound to 127.0.0.1 only"
else fail "docker-compose.yml must bind the database port to 127.0.0.1"; fi

# 2. the API listens only on this machine (a reverse proxy would expose it on a real server)
case "${APP_ADDR:-127.0.0.1:8080}" in
  127.0.0.1:*|localhost:*) pass "API listens on ${APP_ADDR:-127.0.0.1:8080}" ;;
  *) fail "APP_ADDR must start with 127.0.0.1: (currently ${APP_ADDR:-unset})" ;;
esac

# 3. a real database password
if [ "${DB_PASSWORD:-}" = "change_me_dev_only" ] || [ "${#DB_PASSWORD}" -lt 12 ]; then
  fail "DB_PASSWORD must be changed and at least 12 characters long"
else pass "DB_PASSWORD is not the default and is long enough"; fi

# 4. secrets are readable by the owner only
[ "$(perm .env)" = "600" ] && pass ".env permission is 600" || fail ".env permission must be 600 (chmod 600 .env)"
if [ -f keys/private.pem ]; then
  [ "$(perm keys/private.pem)" = "600" ] && pass "keys/private.pem permission is 600" || fail "keys/private.pem permission must be 600"
else fail "keys/private.pem not found: run make setup"; fi

# 5. backups are readable by the owner only
if [ -d "$BACKUP_DIR" ]; then
  [ "$(perm "$BACKUP_DIR")" = "700" ] && pass "$BACKUP_DIR permission is 700" || fail "$BACKUP_DIR permission must be 700"
else fail "$BACKUP_DIR does not exist: take a backup first (make backup)"; fi

# 6. secrets and backups must never be committed
if [ -f .gitignore ] && grep -Eq '^\.env$' .gitignore && grep -Eq '^keys/?$' .gitignore && grep -Eq '^backups/?$' .gitignore; then
  pass ".gitignore lists .env, keys/ and backups/"
else fail ".gitignore must list .env, keys/ and backups/"; fi
if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  if [ -z "$(git ls-files .env keys backups 2>/dev/null)" ]; then pass "no secrets or backups are tracked by git"
  else fail "git tracks .env, keys/ or backups/: remove them from the repository history"; fi
fi

# 7. the plan was confirmed in policy.json
if grep -Eq '"confirmed"[[:space:]]*:[[:space:]]*true' policy.json; then pass "policy.json is confirmed"
else fail 'policy.json: set "confirmed": true once your plan is approved'; fi

echo
if [ "$FAILS" -eq 0 ]; then echo "All checks passed."; else echo "$FAILS check(s) failed."; exit 1; fi
