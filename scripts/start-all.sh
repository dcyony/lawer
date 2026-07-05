#!/usr/bin/env bash
# Build and start all services; verify ports inside WSL.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "==> docker compose up -d --build"
docker compose up -d --build

echo ""
echo "==> Service status"
docker compose ps

echo ""
echo "==> Port listeners"
ss -tln | grep -E ':3000|:8080|:5432' || true

echo ""
echo "==> Health checks (inside WSL)"
curl -sf "http://127.0.0.1:8080/healthz" | head -c 200 && echo ""
curl -sf -o /dev/null -w "frontend HTTP %{http_code}\n" "http://127.0.0.1:3000/login"

echo ""
echo "From Windows host open:"
echo "  http://127.0.0.1:3000"
echo "  http://127.0.0.1:8080/healthz"
