# Sheep Manager — agent notes

Single-admin, single-instance, mobile-first flock manager. Go 1.27 + Gin + ent + SQLite (pure Go) backend; React 19 + TypeScript + Vite + Tailwind frontend. Chinese UI. Deploy as one container or one binary.

## Scope (do not add without an explicit request)

No multi-tenant/RBAC, PostgreSQL, S3, Redis/queues, microservices, Atlas, OpenAPI generation, AI recognition, offline writes, or a second admin role. `config.Load` rejects non-SQLite/non-local drivers; `internal/architecture` rejects the matching dependencies.

## Change rules

- Business dates are calendar dates (`YYYY-MM-DD`) in `APP_TIMEZONE`, never UTC instants. Reuse `internal/domain`.
- `backend/ent/schema` is the model source of truth. For a schema change: add a new `backend/migrations/sqlite/YYYYMMDDHHMMSS_snake_case.sql`, run `cd backend && go generate ./ent`, and commit both. CI fails if generated ent code is stale.
- Keep layers clean: handlers parse/validate and write responses; business rules live in services; ent queries live in services. Do not import `gin`/`net/http` in services or `ent` in handlers. `internal/architecture` enforces this.
- Preserve history. Never hard-delete sheep, breeding, birth, photo, status-history, or audit rows. Use status, cancel, or correction flows. Production writes that touch several tables must share one transaction.
- Photos: random storage keys, authenticated access, WebP thumbnails. Never store binaries in SQLite and never trust a client filename or MIME type.
- Secrets: never log passwords, tokens, or request credentials. Access tokens stay in memory; refresh tokens are HttpOnly cookies. Do not commit real `.env` values.
- API changes: update `internal/app/routes_contract_test.go` deliberately. Every non-public route must return 401 without a token. Error bodies use `internal/httpx`.
- If a rule matters, add a test, type, or lint. Do not add prose specs; CI caps the root docs with `backend/cmd/doccheck`.

## UX judgment

- Mobile first. Status must be readable as text or an icon, never colour alone.
- Confirm irreversible actions. Never render an unsaved change as saved; keep form data on failure.
- Reuse the Chinese labels in `frontend/src/lib/format.ts`.
- Keep UI copy terse. Show status or available actions; omit obvious, repeated, or marketing-style explanations. Necessary rules and constraints get one short hint or confirmation line. For empty states, prefer a concise factual title plus an action, e.g. 「暂无逾期或临近预产」+「查看日历」. Keep layouts comfortable: do not truncate core labels or squeeze rows to fit more copy.

## Commands

```bash
cd backend && go test ./...
cd frontend && bun install && bun test && bun run build
docker compose up -d --build   # Docker; see compose.yaml
./deploy/install.sh             # Podman/Quadlet
```
