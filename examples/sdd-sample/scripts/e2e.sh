#!/usr/bin/env bash
# Runs Cypress against the real stack: a fresh backend on a throwaway SQLite
# database, and the Vite dev server in front of it. Working files go in .e2e/
# (git-ignored) and are replaced on every run.
set -euo pipefail
cd "$(dirname "$0")/.."

mkdir -p .e2e
rm -f .e2e/server .e2e/e2e.db .e2e/e2e.db-journal .e2e/backend.log .e2e/frontend.log

pids=()
stop() {
  for pid in "${pids[@]}"; do kill "$pid" 2>/dev/null || true; done
  wait 2>/dev/null || true
}
trap stop EXIT

(cd backend && go build -o ../.e2e/server ./cmd/server)
DB_PATH=.e2e/e2e.db PORT=8080 .e2e/server >.e2e/backend.log 2>&1 &
pids+=($!)
(cd frontend && exec pnpm exec vite --port 5173 --strictPort) >.e2e/frontend.log 2>&1 &
pids+=($!)

wait_for() {
  for _ in $(seq 1 60); do
    if curl -fsS "$1" >/dev/null 2>&1; then return 0; fi
    sleep 0.5
  done
  echo "Timed out waiting for $1"
  cat .e2e/backend.log .e2e/frontend.log
  exit 1
}
wait_for http://localhost:8080/api/v1/health
wait_for http://localhost:5173/

(cd frontend && pnpm exec cypress run)
