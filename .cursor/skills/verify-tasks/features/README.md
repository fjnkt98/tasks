# Tasks verification map

This directory is the maintained source for verifying the user-facing behavior of Tasks. Read this index before driving the app, then use the matching feature file as the recipe.

## Baseline preconditions

- Launch a disposable instance with `control-tasks launch` and a unique `TASKS_VERIFY_DIR`.
- Run `control-tasks doctor` and require the printed `base`, pid, and disposable db path.
- Keep proof files in `$TASKS_VERIFY_ARTIFACTS`.
- Never drive `file:app.db` or port 8000 unless this run started that instance.
- Sign in through `/account/signin` before any `/tasks` or `/account/me` journey.
- Run `control-tasks seed-operator` before any `/users` journey.

## Driving conventions

- Start every recipe from a fresh signed-in user unless its preconditions say otherwise.
- Prefer route paths, form `name` attributes, and visible text over CSS position.
- Use a separate `--client` jar for each signed-in user.
- Send `--htmx` for task mutations.
- Restore nothing by editing SQLite during a proof. Create state through the same HTTP paths a user uses.
- Do not remove proof artifacts during cleanup.

## Proof and skip reporting

- Capture the user action and the resulting state, not only the final status code.
- HTML proof is the saved response body. UI proof also includes a screenshot when Chrome is available.
- Mutation proof includes a second `GET /tasks` or `GET /account/me` plus a `sqlite` read.
- Record the feature ID and entry point with every artifact.
- Report an unreachable path with the attempted command and the unmet precondition.
- Do not report a skipped entry point as verified through a different path.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the user-visible behavior. It then uses exactly four H2 sections in this order.

1. `Sub-features` lists short IDs with one line for each behavior.
2. `How to get to it (user POV)` lists every user entry point.
3. `Driving it with control-tasks` starts with `Preconditions:` and uses labeled bullets that pair each user action with an exact command and observable result.
4. `Gotchas` lists traps that can waste or invalidate a verification run.

## Features

- [Sign up and sign in](./sign-in.md) covers registration, sign-in, failed credentials, and sign-out.
- [Manage tasks](./manage-tasks.md) covers create, edit, complete, filter, and delete.
- [Change password](./change-password.md) covers a successful password change and the forced sign-in afterward.
- [Operator users](./operator-users.md) covers the operator user list and the non-operator redirect.
