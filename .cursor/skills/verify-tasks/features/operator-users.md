# Operator users

Operator users lets the operator account open the user list and a user detail page. A non-operator is sent back to `/`.

## Sub-features

- `operator-list` shows registered user names on `/users`.
- `operator-detail` shows one user's counts and activity.
- `operator-deny` redirects a non-operator away from `/users`.

## How to get to it (user POV)

- Sign in as the operator user, open `Account`, then `Users`.
- Open `/users` or `/users/{id}` directly while signed in as operator.

## Driving it with control-tasks

Preconditions:

- `control-tasks doctor` reports a healthy instance.
- `control-tasks seed-operator` has created the operator user from the credential environment variables required by `mise.toml`.
- A normal user `member` has signed in at least once so an activity row exists.

- **Create member.** Sign up and sign in client `member` as `member` / `password`.
- **Non-operator deny.** Run `control-tasks http --client member --path /users`. Final URL ends with `/`.
- **Operator sign-in.** Sign in client `operator` with the operator credential environment variables from `mise.toml`. Final URL ends with `/tasks`.
- **Open list.** Run `control-tasks http --client operator --path /users`. Status `200` and the body contains `member` and `Users`.
- **Open detail.** Read the member id with `control-tasks sqlite "SELECT id FROM users WHERE name = 'member'"`. Run `control-tasks http --client operator --path /users/ID`. Status `200` and the body contains `member` and `signin`.
- **Proof.** Save the operator `/users` HTML and a screenshot under `$TASKS_VERIFY_ARTIFACTS/operator-users/`.

## Gotchas

- `mise run serve` does not create the operator user. Verification must run `seed-operator`.
- Seeding operator again resets that operator password to the password environment variable required by `mise.toml` and deletes other operator users.
- `/users` requires both a session and the operator role. A missing session redirects to `/account/signin`; a non-operator session redirects to `/`.
