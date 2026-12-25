---
name: verify-task-isolation
description: Prove that a signed-in Tasks user cannot read or change another user's task, by checking the real HTTP handlers, SQLite rows, and user-scoped task queries.
---

# Verify task isolation

Use this skill when a change touches task reads or writes, session user identity, or the `/tasks` routes. Tests cover one user's happy path. This check covers the cross-user case those tests do not try.

## Property

A signed-in user never sees or changes another user's task.

Harm: one account can read, edit, complete, or delete another account's tasks.

## Why this tool

The question is whether the real handlers and SQL keep every task access inside the signed-in `user_id`. A model checker would restate that rule. The cheaper check runs the real `apps.NewHandler` against SQLite and inspects the task queries in `internal/repositories/task.go`. TLA+ is the wrong default here: the failure is a missing owner check, not a bad event order.

## Scope

In scope:

- Two distinct signed-in users, `alice` and `bob`
- One task owned by `alice`, titled `alice-secret`
- Bob's `GET /tasks`, `GET /tasks/{id}`, `GET /tasks/{id}/edit`, `PUT /tasks/{id}/title`, `PUT /tasks/{id}/status`, and `DELETE /tasks/{id}`
- The task SQL in `internal/repositories/task.go` that selects, updates, or deletes by id or lists a user's tasks

Out of scope:

- Operator `/users` pages
- Password change and session expiry
- Concurrent requests
- Tasks that do not go through these HTTP routes

A pass covers this finite route set and the listed queries. It does not prove every future endpoint.

## Coverage record

Last confirmed against product code at commit `527cbdb51b32a866f3c9976b9929e7e536d58236`.

Covered files and functions:

- `internal/repositories/task.go`: `FindByID`, `Save`, `Delete`, `List`, `ListByStatus`
- `internal/usecases/task.go`: `Get`, `List`, `UpdateTitle`, `UpdateStatus`, `Delete`
- `internal/controllers/task.go`: `Show`, `Edit`, `UpdateTitle`, `UpdateStatus`, `Destroy`, `Index`
- `internal/controllers/server.go`: `/tasks` route registration and sign-in requirement

If any of those files changed after the sync commit, rerun the check and move the sync commit forward only after the check still describes the code.

## Run

From the repo root, with `sqlite3def` on `PATH` and `CGO_ENABLED=1`:

```bash
go run ./.cursor/skills/verify-task-isolation/check
```

Exit 0 and the line `ok: a signed-in user cannot read or change another user's task` means the property held. Any other exit is a failure. Read stderr.

The checker:

1. Fails if a covered task query no longer contains its `user_id` predicate.
2. Creates a temporary SQLite DB, starts the real handler, signs up `alice` and `bob`, and has `alice` create `alice-secret`.
3. Sends each covered route as `bob` using `alice`'s task id.
4. Fails if bob's response body contains `alice-secret`, or if alice's row title or status changed, or if alice can no longer see her task.

## Reading a failure

- `bob saw alice-secret`: a read path returned another user's task. Start at `FindByID`, `List`, or the controller that rendered the body.
- `alice task changed` or `alice task missing`: a write path mutated another user's row. Start at `Save` or `Delete`.
- `task query is no longer scoped by user_id`: the SQL text changed. Confirm the new query still binds the signed-in user before treating the HTTP pass as enough.
- `alice lost her own task`: the checker setup broke, or a write ran as the wrong user.

A modeling error is a checker bug, such as signup failing before the cross-user requests. A real bug is a cross-user read or write on the current product code.

## Updating the check

When a covered query or route changes on purpose, update the needles and cases in `check/main.go` so they still describe the code, rerun, then move the sync commit. Do not weaken the property to make a leak pass.

## Maintenance

After a change that touched the covered files and did not rerun this skill, use `/maintain-formal-verification-skill`.
