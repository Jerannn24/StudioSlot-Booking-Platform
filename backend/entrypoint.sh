
#!/bin/sh
set -e

echo "DATABASE_URL is configured: ${DATABASE_URL:+yes}"

echo "Checking PostgreSQL connection..."

until pg_isready -h postgres -p 5432 -U "$DB_USER" -d "$DB_NAME"; do
    echo "PostgreSQL is not ready. Retrying..."
    sleep 2
done

echo "Postgres is ready!"

echo "Running migrations..."
goose -dir migrations postgres "$DATABASE_URL" up

echo "Running seeds..."
psql "$DATABASE_URL" \
    -v ON_ERROR_STOP=1 \
    -f ./seeds/seed.sql

echo "Starting application..."
exec "$@"
