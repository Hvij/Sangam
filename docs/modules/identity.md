# identity (`internal/identity`)

People, workspaces, roles, invitations, sessions, API tokens. Implements `httpx.Authenticator`.

- **Tables:** `users`, `sessions`, `workspaces`, `members`, `invites`, `api_tokens`.
- **Routes:** `/setup`, `/login`, `/logout`, `/invites/{token}`, `/me`, `/me/password`, `/workspaces`; per workspace `/settings`, `/members`, `/invites/{id}`, `/tokens`.
- **MCP:** `list_members` (viewer).

## Rules

- Roles (`platform/httpx`): viewer < editor < admin < owner. Nobody can grant, change or remove a role above their own. A workspace keeps at least one owner.
- `/setup` works only while there are no users.
- Invites are links: single use, 7 days, no email is sent. Re-inviting an address replaces the link. An existing account must enter its password to join. Admins cannot replace or cancel an owner's invitation.
- Open by design: the address is unverified, so whoever makes an invitation could accept it themselves.
- Joining is audited as `member.join`.
- Sessions last 14 days. Changing the password ends the others.
- Login is limited to 10 failures per IP and email in 15 minutes. Attempts are counted before they are judged; success clears them. The count is per process, and behind a proxy all clients share one IP.
- At most 8 password hashes run at once.
- `sangam reset-password <email>` prints a new password and ends the sessions ([operations](../operations.md#lost-password)).
- Tokens: viewer, editor or admin, never owner. A token cannot manage people or tokens (`person()`), so it cannot widen its own access.
- Removing or demoting someone deletes the tokens and invitations they made that now outrank them. Someone below admin keeps none.
- Workspace settings hold the check interval (15 to 3600 s) and history retention (1 to 365 days).
