# identity (`internal/identity`)

People, workspaces, roles, invitations, sessions, API tokens. Implements `httpx.Authenticator`.

- **Tables:** `users`, `sessions`, `workspaces`, `members`, `invites`, `api_tokens`.
- **Routes:** `/setup`, `/login`, `/logout`, `/invites/{token}`, `/me`, `/me/password`, `/workspaces`; per workspace `/settings`, `/members`, `/invites/{id}`, `/tokens`.
- **MCP:** `list_members` (admin).

## Rules

- Roles (`platform/httpx`): viewer < editor < admin < owner. Nobody can grant, change or remove a role above their own. A workspace keeps at least one owner.
- `/setup` works only while there are no users.
- Invites are links: single use, 7 days, no email is sent. Re-inviting an address replaces the link. An existing account must enter its password to join.
- Sessions last 14 days. Changing the password ends the others.
- Login is limited to 10 failures per IP and email in 15 minutes. The count is per process.
- Tokens: viewer, editor or admin, never owner. A token without SQL cannot create one with it. Tokens belong to the workspace, so removing their creator does not revoke them.
- Workspace settings hold the check interval (15 to 3600 s) and history retention (1 to 365 days).
