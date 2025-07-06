#!/bin/bash
set -e

echo "⏳ Waiting for Postgres to finish initializing..."

until psql "$DATABASE_URL" -c "SELECT 1 FROM posts LIMIT 1;" > /dev/null 2>&1; do
  echo "⚠️  Table 'posts' not ready yet..."
  sleep 2
done

echo "✅ Postgres is ready. Launching Go app..."
exec ./main
