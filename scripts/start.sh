#!/bin/sh
set -e

# Construct DB URL from env
DB_URL="postgres://${DATABASE_USER}:${DATABASE_PASSWORD}@${DATABASE_HOST}:${DATABASE_PORT}/${DATABASE_NAME}?sslmode=disable"

echo "Running migrations against $DB_URL"
migrate -path /app/migrations -database "$DB_URL" up

echo "Starting the application..."
exec ./osto-cli
