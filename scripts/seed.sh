#!/bin/sh
# Run from the assessment root, after the API has migrated its local database.
set -eu
file=backend/internal/adapter/store/postgres/seed/00001_initial_data.sql
[ -r "$file" ] || { echo "Run sh scripts/seed.sh from the project root." >&2; exit 1; }
sql=$(awk '/^-- \+goose Up$/ {up=1; next}
           /^-- \+goose Down$/ {down=1; exit}
           up {print}
           END {if (!up || !down) exit 1}' "$file") || { echo "Cannot isolate the seed Up section." >&2; exit 1; }
# Use the container's own database and local socket. Abort the transaction on any error.
printf '%s\n' "$sql" | docker compose exec -T db sh -c '
  exec psql -X -v ON_ERROR_STOP=1 -1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f -
' || { echo "Seed failed. Check docker compose ps and wait for API migrations." >&2; exit 1; }
