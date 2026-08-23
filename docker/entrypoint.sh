#!/bin/sh
set -eu

migrate -path /app/migrations -database "$DATABASE_URL" up
exec marsgrid-api
