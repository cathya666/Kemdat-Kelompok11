#!/bin/sh
# Checks your backup scripts on YOUR database.  Run with:  make check-backup
# It takes a few minutes: it runs `make backup` and `make drill`. Every FAIL line says what to fix.
# The lecturer's own check repeats this on a different database and is stricter.
FAILS=0
pass() { echo "PASS  $1"; }
fail() { echo "FAIL  $1"; FAILS=$((FAILS + 1)); }
perm() { stat -c '%a' "$1" 2>/dev/null || stat -f '%Lp' "$1" 2>/dev/null; }
sum256() { if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1"; else shasum -a 256 "$1"; fi; }
sql() { docker compose exec -T db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -t -A -c "$1"' sh "$1"; }
counts() { sql 'SELECT (SELECT COUNT(*) FROM participants) || '"'/'"' || (SELECT COUNT(*) FROM users)'; }

[ -f .env ] || { echo "FAIL  .env not found: run make setup"; exit 1; }
set -a; . ./.env; set +a
BACKUP_DIR="${BACKUP_DIR:-backups}"
RPO_H="$(go run ./cmd/policy rpo_hours)"; RTO_M="$(go run ./cmd/policy rto_minutes)"; KEEP="$(go run ./cmd/policy retention_count)"

echo "== make backup"
if sh scripts/backup.sh; then pass "scripts/backup.sh exits successfully"; else fail "scripts/backup.sh failed"; fi
NEWEST="$(ls -1t "$BACKUP_DIR"/backup_*.sql.gz 2>/dev/null | head -n 1)"
if [ -n "$NEWEST" ] && [ -f "$NEWEST.sha256" ]; then
  pass "a backup and its .sha256 file exist"
  [ "$(cut -d' ' -f1 "$NEWEST.sha256")" = "$(sum256 "$NEWEST" | cut -d' ' -f1)" ] && pass "the checksum file matches the backup" || fail "the checksum file does not match the backup"
  [ "$(perm "$BACKUP_DIR")" = "700" ] && pass "$BACKUP_DIR permission is 700" || fail "$BACKUP_DIR permission must be 700"
  [ "$(perm "$NEWEST")" = "600" ] && [ "$(perm "$NEWEST.sha256")" = "600" ] && pass "backup files have permission 600" || fail "backup and checksum files must have permission 600"
  gunzip -c "$NEWEST" | grep -q "CREATE TABLE" && pass "the dump contains the tables" || fail "the dump does not contain CREATE TABLE"
  gunzip -c "$NEWEST" | grep -q "OWNER TO" && fail "the dump contains OWNER TO: add --no-owner --no-privileges to pg_dump" || pass "the dump has no owner statements (it can be restored elsewhere)"
else
  fail "no backup_*.sql.gz with a .sha256 file in $BACKUP_DIR"
fi
COUNT="$(ls -1 "$BACKUP_DIR"/backup_*.sql.gz 2>/dev/null | wc -l | tr -d ' ')"
[ "${COUNT:-0}" -le "$KEEP" ] && pass "at most $KEEP backups are kept ($COUNT now)" || fail "$COUNT backups kept; retention_count is $KEEP"
if [ -n "$NEWEST" ] && [ -n "$(find "$NEWEST" -mmin -"$((RPO_H * 60))")" ]; then pass "the newest backup is within the RPO ($RPO_H h)"; else fail "the newest backup is older than the RPO ($RPO_H h)"; fi

echo "== make drill"
BEFORE="$(counts)"
START="$(date +%s)"
if sh scripts/drill.sh >/tmp/drill_output.txt 2>&1; then pass "scripts/drill.sh exits successfully"; else fail "scripts/drill.sh failed (see the end of its output below)"; tail -n 8 /tmp/drill_output.txt; fi
ELAPSED=$(( $(date +%s) - START ))
AFTER="$(counts)"
[ -n "$BEFORE" ] && [ "$BEFORE" = "$AFTER" ] && pass "all rows are back after the drill (participants/users: $AFTER)" || fail "rows differ after the drill: before $BEFORE, after $AFTER"
[ "$ELAPSED" -le "$((RTO_M * 60))" ] && pass "the whole drill took ${ELAPSED}s, within the RTO of $((RTO_M * 60))s" || fail "the drill took ${ELAPSED}s, longer than the RTO of $((RTO_M * 60))s"

echo "== corrupted backup"
NEWEST="$(ls -1t "$BACKUP_DIR"/backup_*.sql.gz 2>/dev/null | head -n 1)"
if [ -n "$NEWEST" ]; then
  BAD="$BACKUP_DIR/backup_corrupt_check.sql.gz"
  head -c "$(( $(wc -c < "$NEWEST") / 2 ))" "$NEWEST" > "$BAD"; cp "$NEWEST.sha256" "$BAD.sha256"
  if sh scripts/restore.sh "$BAD" >/dev/null 2>&1; then fail "a corrupted backup was accepted by scripts/restore.sh"; else pass "a corrupted backup is refused"; fi
  [ "$(counts)" = "$AFTER" ] && pass "the data is intact after the refused restore" || fail "the refused restore changed the data"
  rm -f "$BAD" "$BAD.sha256"
fi

echo
if [ "$FAILS" -eq 0 ]; then echo "All backup checks passed."; else echo "$FAILS check(s) failed."; exit 1; fi
