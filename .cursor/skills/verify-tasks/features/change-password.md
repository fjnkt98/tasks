# Change password

Change password lets a signed-in non-operator user replace the password, ends the current session, and requires the new password to sign in again.

## Sub-features

- `password-open` opens the change form from the account page.
- `password-save` accepts the current password and a matching new password.
- `password-reauth` rejects the old password and accepts the new one.
- `password-session` clears the session after a successful change.

## How to get to it (user POV)

- Choose `Account`, then the account name, then `Change password`.
- Open `/account/password_change` while signed in.

## Driving it with control-tasks

Preconditions:

- `control-tasks doctor` reports a healthy instance.
- Client `alice` is signed in as non-operator user `alice` with password `password`.

- **Open account.** Run `control-tasks http --client alice --path /account/me`. Status `200` and the body contains `Change password`.
- **Open form.** Run `control-tasks http --client alice --path /account/password_change`. Status `200` and the body contains `name="current-password"` and `name="new-password"`.
- **Save.** Run `control-tasks http --client alice --method POST --path /account/password_change --data 'current-password=password&new-password=new-password&confirm-new-password=new-password'`. Final URL ends with `/account/password_change/success`.
- **Session ended.** Run `control-tasks http --client alice --path /tasks`. Final URL ends with `/account/signin`. `control-tasks sqlite "SELECT COUNT(*) AS n FROM sessions"` reports `0` if no other user is signed in.
- **Old password fails.** Run `control-tasks http --client alice --method POST --path /account/signin --data 'username=alice&password=password'`. Status `400` and the body contains `invalid credentials`.
- **New password works.** Run `control-tasks http --client alice --method POST --path /account/signin --data 'username=alice&password=new-password'`. Final URL ends with `/tasks`.
- **Proof.** Save the success page HTML and the later signed-in `/tasks` page under `$TASKS_VERIFY_ARTIFACTS/change-password/`.

## Gotchas

- Operator accounts do not see the `Change password` link on `/account/me`. Use a normal signed-up user.
- A mismatched confirmation returns 400 and leaves the old password in place.
- Success clears the cookie. Reuse the same client jar only after signing in again.
