# Manage tasks

Manage tasks lets a signed-in user add a titled task, edit it, mark it done, filter the list, and delete it.

## Sub-features

- `task-create` adds a task from the `/tasks` form.
- `task-edit` changes a task title.
- `task-complete` marks a task done and can reopen it.
- `task-filter` shows `created` or `done` tasks.
- `task-delete` removes a task after the list action.
- `task-isolation` keeps another user's list free of this task.

## How to get to it (user POV)

- Choose `Start` on `/`, or open `/tasks` after sign-in.
- Type a title and choose `Add`.
- Choose the edit icon, change the title, and choose `Save`.
- Toggle the checkbox to mark done or not done.
- Choose `X` and confirm to delete.

## Driving it with control-tasks

Preconditions:

- `control-tasks doctor` reports a healthy instance.
- Client `alice` is signed in as a fresh user `alice`.
- No task titled `buy milk` exists.

- **Open list.** Run `control-tasks http --client alice --path /tasks`. Status `200` and the body contains `placeholder="Title..."` and `Add`.
- **Create.** Run `control-tasks http --client alice --method POST --path /tasks --htmx --data 'title=buy+milk&status=created'`. Status `201` and the body contains `buy milk`.
- **Confirm persistence.** Run `control-tasks http --client alice --path /tasks` and `control-tasks sqlite "SELECT id, title, status FROM tasks WHERE title = 'buy milk'"`. The list HTML and the row both show `buy milk` with status `created`. Record the task `id`.
- **Edit title.** Run `control-tasks http --client alice --method PUT --path /tasks/ID/title --htmx --data 'title=buy+oat+milk'`. Status `200` and the body contains `buy oat milk`.
- **Mark done.** Run `control-tasks http --client alice --method PUT --path /tasks/ID/status --htmx --data 'status=done'`. Status `204`. `GET /tasks?status=done` contains `buy oat milk`.
- **Delete.** Run `control-tasks http --client alice --method DELETE --path /tasks/ID --htmx`. Status `200`. A later `GET /tasks` does not contain `buy oat milk`, and the sqlite row is gone.
- **Isolation.** Sign in client `carol` as user `carol`. Create `carol secret` as carol. `GET /tasks` as alice must not contain `carol secret`.
- **Proof.** After create and before delete, save `GET /tasks` HTML to `$TASKS_VERIFY_ARTIFACTS/manage-tasks/list.html` and a screenshot to `$TASKS_VERIFY_ARTIFACTS/manage-tasks/list.png`.

## Gotchas

- Unsigned `GET /tasks` redirects to `/account/signin`.
- Empty or whitespace-only titles return 400 and write no row.
- Create, edit, status, and delete are HTMX endpoints. Without `--htmx` the status codes still matter, but the body is the partial only when the handler writes one.
- Task ids are assigned by SQLite. Read the id from the create response or from `sqlite` before edit, status, or delete.
- The list checkbox sends `status=done` when checked and `status=created` when unchecked.
