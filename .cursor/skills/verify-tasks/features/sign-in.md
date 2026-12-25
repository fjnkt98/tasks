# Sign up and sign in

Sign up and sign in lets a visitor create an account, start a session, see a failed sign-in, and sign out.

## Sub-features

- `signup-save` creates a user from `/account/signup`.
- `signin-success` starts a session and lands on `/tasks`.
- `signin-failure` rejects a wrong password and stays signed out.
- `signout` ends the session and returns to `/`.

## How to get to it (user POV)

- Choose `Sign in` in the top bar, then `Sign up`.
- Open `/account/signup` or `/account/signin` directly.
- Choose `Account` then `Sign out` after signing in.

## Driving it with control-tasks

Preconditions:

- `control-tasks doctor` reports a healthy disposable instance.
- No user named `alice` exists.

- **Open signup.** Run `control-tasks http --client alice --path /account/signup`. Status `200` and the body contains `name="username"` and `name="confirm-password"`.
- **Create account.** Run `control-tasks http --client alice --method POST --path /account/signup --data 'username=alice&password=password&confirm-password=password'`. Final URL ends with `/account/signup/success` and the body contains `You have signed up Successfully!`.
- **Confirm user row.** Run `control-tasks sqlite "SELECT name FROM users WHERE name = 'alice'"`. The result has one row.
- **Sign in.** Run `control-tasks http --client alice --method POST --path /account/signin --data 'username=alice&password=password'`. Final URL ends with `/tasks` and `session_token` is non-empty.
- **Wrong password.** Use a second client. Run `control-tasks http --client bob --method POST --path /account/signin --data 'username=alice&password=wrong-password'`. Status `400` and the body contains `invalid credentials`.
- **Sign out.** Run `control-tasks http --client alice --method POST --path /account/signout`. Final URL ends with `/`. A later `GET /tasks` on the same client ends at `/account/signin`.
- **Proof.** Save the signed-in tasks page and the users row. Run `control-tasks screenshot --client alice --path /tasks --out "$TASKS_VERIFY_ARTIFACTS/sign-in/tasks.png"` after a successful sign-in and before sign-out.

## Gotchas

- Signup does not sign the user in. A session starts only after `POST /account/signin`.
- Password comparison is exact. `" password "` and `"password"` are different.
- `http` follows redirects, so a successful sign-in reports the `/tasks` body, not the 303.
- Failed sign-in returns 400 with the sign-in form, not a redirect.
