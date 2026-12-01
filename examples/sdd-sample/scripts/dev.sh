#!/usr/bin/env bash
# Runs the backend and the frontend dev server together; Ctrl-C stops both.
set -euo pipefail
cd "$(dirname "$0")/.."

trap 'kill 0' EXIT INT TERM
(cd backend && go run ./cmd/server) &
(cd frontend && pnpm run --silent dev) &
wait
