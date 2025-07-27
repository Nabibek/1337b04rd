#!/bin/bash
set -e

echo "⏳ Waiting for PostgreSQL..."

export PGPASSWORD="$DB_PASSWORD"

until pg_isready -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER";  do
  echo "📡 Waiting for DB connection..."
  sleep 2
done

echo "🗂 Waiting for 'posts' table to be ready..."

until psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1 FROM posts LIMIT 1;" ; do
  echo "⚠️  Table 'posts' not ready yet..."
  sleep 2
done

echo "✅ DB and 'posts' table are ready. Launching Go app..."
exec ./main

