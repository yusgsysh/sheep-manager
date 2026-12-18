#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
src="$root/frontend/dist"
dst="$root/backend/internal/webui/dist"

if [[ ! -f "$src/index.html" ]]; then
  echo "frontend/dist/index.html not found; build the frontend first (cd frontend && bun run build)" >&2
  exit 1
fi

mkdir -p "$dst"
find "$dst" -mindepth 1 -maxdepth 1 ! -name .gitkeep -exec rm -rf {} +
cp -R "$src"/. "$dst"/
