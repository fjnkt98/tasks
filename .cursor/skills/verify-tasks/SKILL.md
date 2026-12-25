---
name: verify-tasks
description: Drive the Tasks web app (Go + HTMX + SQLite) the way a user does and prove UI, auth, and task behavior against a disposable local instance.
---

# Verify Tasks

Use this skill when a change needs proof against the real Tasks app: launch a disposable instance, drive the browser-facing HTTP/HTMX paths, and keep evidence after cleanup.

Primary surface: the HTML UI at `/`, `/account/*`, `/tasks`, and operator `/users`. There is no separate public JSON API. Existing Go E2E tests under `e2e/` hit the same routes through `httptest`; this skill drives a real `cmd/tasks` process.

Repo root is the Tasks checkout. Put `control-tasks` on PATH from this skill:

```bash
export PATH="$PWD/.cursor/skills/verify-tasks/scripts:$PATH"
```

`control-tasks` is the harness. Every subcommand except `launch` requires a launched instance recorded in `$TASKS_VERIFY_DIR/state.json`.

## Launch

Use a disposable directory and a free port. Do not drive the developer's `app.db` or a process already bound to `127.0.0.1:8000`.

```bash
export TASKS_VERIFY_RUN_ID="${TASKS_VERIFY_RUN_ID:-$(date +%s)}"
export TASKS_VERIFY_DIR="/tmp/tasks-verify-$TASKS_VERIFY_RUN_ID"
export TASKS_VERIFY_ARTIFACTS="/tmp/tasks-verify-artifacts/$TASKS_VERIFY_RUN_ID"
mkdir -p "$TASKS_VERIFY_ARTIFACTS"
control-tasks launch
```

`launch` does all of the following:

1. Creates `$TASKS_VERIFY_DIR`.
2. Applies `internal/schema/schema.sql` to `$TASKS_VERIFY_DIR/app.db` with `sqlite3def`.
3. Builds `./cmd/tasks` to `$TASKS_VERIFY_DIR/tasks` with `CGO_ENABLED=1`.
4. Starts that binary with `PORT` set to a free port (or `$TASKS_VERIFY_PORT`), `DATABASE_URL=file:$TASKS_VERIFY_DIR/app.db`, and `USE_SECURE_COOKIE=false`.
5. Waits until `GET /` returns 200 and the body contains `Tasks`.
6. Checks that `users`, `sessions`, `tasks`, `roles`, `user_role_relations`, and `activities` exist.
7. Writes `$TASKS_VERIFY_DIR/state.json` with `base`, `pid`, `db`, and `artifacts`.

Ready means the home page and schema are usable, not merely that a TCP port is open. The process logs JSON to `$TASKS_VERIFY_DIR/server.log`. A line containing `"msg":"start server"` appears at listen time; still wait for the HTTP ready check.

`mise run serve` is the developer command and uses `file:app.db` on port 8000. Verification must not use that default.

Operator pages need an operator user. The running server does not create one. After launch:

```bash
control-tasks seed-operator
```

That runs `helpers/setup-operator` against the disposable DSN. Read the two required operator credential variable names from `mise.toml` and keep their values in the environment.

Two instances can run side by side when each has its own `TASKS_VERIFY_DIR`, artifacts directory, and port. Never attach to an instance this run did not start.

Teardown is `control-tasks cleanup` (see Cleanup).

## Doctor

```bash
control-tasks doctor
```

Read-only. It fails unless:

- `$TASKS_VERIFY_DIR/state.json` exists
- the recorded pid is alive and is the verification binary
- `GET /` returns 200 with `Tasks`
- `GET /account/signin` returns 200 with a `username` field

Doctor prints `base`, `pid`, `db`, and `artifacts`. Run it first whenever a drive step looks wrong.

## Drive

Read [features/README.md](features/README.md) and the matching feature file before driving.

Each `--client` name is a separate cookie jar stored under `$TASKS_VERIFY_DIR`. Use two clients to prove isolation.

```bash
control-tasks http --client alice --method GET --path /account/signup
control-tasks http --client alice --method POST --path /account/signup \
  --data 'username=alice&password=password&confirm-password=password'
control-tasks http --client alice --method POST --path /account/signin \
  --data 'username=alice&password=password'
control-tasks http --client alice --method POST --path /tasks --htmx \
  --data 'title=buy+milk&status=created'
control-tasks sqlite "SELECT id, title, status FROM tasks"
control-tasks screenshot --client alice --path /tasks --out "$TASKS_VERIFY_ARTIFACTS/tasks.png"
```

`http` follows redirects and prints JSON with `status`, final `url`, `session_token`, and `body`. Pass `--out FILE` to save the full HTML.

Form field names come from the templates:

- signup: `username`, `password`, `confirm-password`
- signin: `username`, `password`
- create task: `title`, hidden `status=created` (HTMX `POST /tasks`)
- edit title: `PUT /tasks/{id}/title` with `title`
- toggle status: `PUT /tasks/{id}/status` with `status=done` or `created`
- delete task: `DELETE /tasks/{id}`
- change password: `current-password`, `new-password`, `confirm-new-password`
- delete account: `password`, `confirmation=delete account`
- sign out: `POST /account/signout`

Send `--htmx` for task create/edit/status/delete so the response is the partial the UI swaps in. Full-page GETs do not need it.

Stable handles: route paths, form `name` attributes, heading text (`Sign in`, `Tasks`), task title text, and `#task-{id}` ids in the list HTML.

`sqlite` runs a read-only query against the disposable DB and prints JSON rows. Use it for side effects after the user-visible action.

## Evidence

Write every proof under `$TASKS_VERIFY_ARTIFACTS`. That directory is outside the instance dir so cleanup cannot delete it.

A proof includes:

- the user action (`control-tasks http` command and JSON result)
- the resulting page HTML or screenshot
- a second read of durable state (`GET /tasks` and/or `control-tasks sqlite`)

Do not treat a 201 or a redirect as sufficient. Re-open the list or account page and confirm the stored value.

Screenshots need `google-chrome` and Node. Pass `--client` so the screenshot request carries that client's `session_token`.

## Cleanup

```bash
control-tasks cleanup
```

Sends `SIGTERM` to the recorded pid only. Never `pkill` by process name. The pid comes from `state.json` after a successful launch, or from `launch.pid` if launch started the process and then failed. Then cleanup deletes instance files under `$TASKS_VERIFY_DIR` and leaves `$TASKS_VERIFY_ARTIFACTS` in place. After cleanup, confirm the artifact files still exist.

If launch or drive fails, still run cleanup so the port and process do not leak. A failed readiness wait stops the process before `launch` exits.

## Helpers

| Command | What it does |
| --- | --- |
| `control-tasks launch` | Migrate a disposable DB, build, start, wait until usable |
| `control-tasks doctor` | Read-only health check of this run's instance |
| `control-tasks http` | Drive one HTTP request with a named cookie jar |
| `control-tasks sqlite` | Read rows from the disposable DB |
| `control-tasks seed-operator` | Create or refresh the operator user on the disposable DB |
| `control-tasks screenshot` | Capture a Chrome PNG of a path, optionally signed in |
| `control-tasks cleanup` | Stop this run's pid and keep artifacts |

`helpers/setup-operator` is invoked only through `seed-operator`. `scripts/screenshot.mjs` is invoked only through `screenshot`.
