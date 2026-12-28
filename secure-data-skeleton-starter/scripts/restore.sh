#!/bin/sh
# TASK B2 — restore a backup.  Run with:  make restore FILE=backups/backup_XXXX.sql.gz
#
# Steps:
#  1. check that FILE was given and exists, and that FILE.sha256 exists
#  2. REFUSE a file that is not intact: compute the SHA-256 of FILE itself and compare
#     it with the first field of FILE.sha256; also check gzip -t. Exit with an error
#     BEFORE touching the database if anything is wrong.
#  3. load the dump:   gunzip -c FILE | docker compose exec -T db sh -c 'psql ... -v ON_ERROR_STOP=1 --single-transaction'
#     --single-transaction: if one statement fails, nothing is changed (all or nothing)
set -eu
FILE="${1:-}"

echo "TODO: write scripts/restore.sh (see the steps above)" >&2
exit 1
