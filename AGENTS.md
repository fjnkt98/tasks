# Agent guide

Learning project: a small Go ToDo web app (SQLite + HTMX). Prefer small, reviewable changes. Architecture and security still need deliberate improvement; do not "enterprise-rewrite" in one pass.

## Principles

Build with the Go standard library as far as practical. Prefer `net/http`, `database/sql`, `html/template`, `log/slog`, and other stdlib packages over application frameworks or heavy middleware stacks. Keep third-party dependencies minimal and intentional (drivers, OTel, test helpers, etc.). Feature work and rearchitecture must keep this goal; do not introduce a web framework or similar abstraction layer unless explicitly asked.

Prefer self-explanatory code over narrative comments. Documentation comments (including GoDoc) are forbidden; `mise run lint:go` runs `tools/nodoccomments` to enforce this. Allowed exceptions: `//nolint` / `//go:` / `//line` / build constraints / `//#nosec`, and `// Code generated ... DO NOT EDIT.` markers.

## Layout (clean architecture)

Dependency direction is inward: `controllers → usecases → domain`, and `repositories` implements ports defined in `usecases` (so `repositories → usecases` is intentional). Controllers render through `views`. `domain` has no I/O. Package directories are plural except `domain` and `schema`.

```
cmd/tasks/                 # process entrypoint (calls apps)
internal/
  domain/                  # pure domain objects (no I/O)
  usecases/                # orchestration + repository ports (New/Save domain objects)
  repositories/            # SQLite implementations of usecase ports
  apps/                    # composition root (wires repositories + usecases + controllers)
  controllers/             # HTTP controllers (request/response only)
  views/                   # HTML templates and static assets
  schema/                  # SQL schema for sqlite3def
  testutils/               # shared test helpers
e2e/                       # HTTP+DB end-to-end tests
tools/                     # repo tooling (e.g. nodoccomments)
```

Domain object fields stay unexported. Mutating behavior uses pointer-receiver methods that update the object in place and append domain events when applicable (for example `ChangeTitle`, `GrantRole`, `Session.RecordSignIn`). Do not add silent setters such as `WithTitle` that change state without recording activities. Repository ports use `New` (insert; returns the persisted object when DB assigns identity) and `Save` (update existing; error only), plus `Find*` readers. Do not import `controllers`, `views`, or `repositories` from `domain` or `usecases` (except that `repositories` implements `usecases` ports). Only `apps` composes them.

Import direction is enforced by `depguard` in `.golangci.yml` (run via `mise run lint:go` / CI). Reverse or sideways dependencies between these packages fail lint. `domain` is also forbidden from importing I/O packages (`database/sql`, `net/*`, `os/*`, `log/*`, drivers, etc.).

Domain logic and domain events live in `domain`. Aggregates keep an unexported `activities` slice; mutating methods append to it. Usecases only load domain objects, call domain methods, persist those objects, then save `obj.Activities()` via `saveEvents` — they do not decide business outcomes or construct events.

Do not use bare `fmt.Errorf("…")` with nothing to wrap. When there is a cause, wrap it with `%w` (for example `fmt.Errorf("execute: %w", err)`). When there is no cause, return or wrap a project sentinel (`domain.ErrValidation`, `usecases.ErrNotFound`, `usecases.ErrInvalidArgument`, …).

Usecases run transactional work through `withTx` / `withTxErr`. The callback is the transaction boundary: success commits, error rolls back, and results come from the callback return value. Do not write `BeginTx` / `defer Rollback` / `Commit` in usecase methods. `withTx` itself uses `defer tx.Rollback()` so a failed callback, a failed `Commit`, or a panic still releases the transaction.

## Testing

Before and during clean-architecture work, prefer **E2E tests** that exercise real HTTP endpoints (request/response shape, status, redirects, cookies) against a real SQLite DB and assert durable writes. Layer unit tests (repositories / usecases / middleware in isolation) are not the source of truth for refactor safety; do not rely on them to prove endpoint or persistence compatibility.

E2E tests live under `e2e/`. They should fail if routes, form fields, response codes/locations, or DB side effects change unintentionally.

Always write table-driven tests (`[]struct{...}` + `t.Run`), even when there is only one case. There is no golangci-lint rule that enforces TDT yet; treat this as a project convention.

Subtest names (`t.Run` の第1引数) must be Japanese descriptions of the expected state or behavior, prefixed as follows:

- Success / happy path: start with `ok: `
- Failure / error path: start with `ng: `

Prefer forms such as「◯◯は◯◯である」or「◯◯すると、◯◯になる」(例: `ok: 正しいパスワードを入力すると、サインインに成功する`, `ng: パスワードを空にすると、登録に失敗する`).

## Tooling

Use [mise](https://mise.jdx.dev/). Required env (also used by CI):

```bash
export ADMIN_USERNAME=admin ADMIN_PASSWORD=admin
```

Install pinned tools:

```bash
mise install
```

## Verify before finishing work

```bash
mise run 'lint:*'
mise run vuln
mise run test
```

Go lint config lives in `.golangci.yml` (golangci-lint v2). Format with:

```bash
mise run fmt:go
```

Dependency updates: Dependabot (`.github/dependabot.yml`). Vulnerability scan: `govulncheck` via `mise run vuln`.

### Workflow / Action versions

| What | How it stays current |
| --- | --- |
| `uses: owner/action@sha` | Dependabot `github-actions` (weekly) + `pinact run --check` in CI |
| mise CLI `with.version` in workflows | **Not** updated by Dependabot; bump when raising mise (or omit `version` to let mise-action pick the newest release older than `minimum_release_age`, default 24h) |

Prefer SHA-pinned actions with a `# vX.Y.Z` comment (pinact). Do not switch to floating `@v5` tags.

DB schema changes:

```bash
mise run db:migrate
mise run db:check
```

## Local app

```bash
mise run db:migrate
mise run serve   # http://127.0.0.1:8000
```

Optional tracing stack: `docker compose up -d` (OTel collector + Jaeger).

## Conventions for agents

- Keep CGO enabled (`CGO_ENABLED=1`); tests need `sqlite3def` on PATH via mise.
- Do not weaken lint rules to hide new issues; fix code or add a specific `//nolint:linter // reason`.
- Prefer extending the existing clean-architecture packages under `internal/` (`domain`, `usecases`, `repositories`, `apps`, `controllers`, `views`) over inventing parallel layouts.
- Secrets and production deploys belong in env / GCP, not in commits.
