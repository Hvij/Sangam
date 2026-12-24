import { useState, type FormEvent } from 'react'
import { useAction, useApi } from '../api.ts'
import { Confirm, CopyBox, Dialog, ErrorNote, Field, Loaded, Panel, Section } from '../ui/index.tsx'

type User = { name: string; storage: string; auth: string[]; roles: string[]; grants: string[]; read_only: boolean }
type RoleInfo = { name: string; grants: string[]; members: string[]; read_only: boolean }
type AccessInfo = { users: User[]; roles: RoleInfo[] }

export function Access({ id }: { id: string }) {
  const q = useApi<AccessInfo>(`/clusters/${id}/access`)
  const [dialog, setDialog] = useState<{ kind: 'user' | 'role' } | { kind: 'edit' | 'drop' | 'password'; user: User } | null>(null)
  const drop = useAction<string>('DELETE', (n) => `/clusters/${id}/access/users/${encodeURIComponent(n)}`)
  const close = () => setDialog(null)
  return (
    <Loaded query={q}>
      {({ users, roles }) => (
        <>
          <Section
            title="Database users"
            about="Users inside ClickHouse, used by applications and tools. They are separate from the people who sign in to Sangam."
            actions={
              <button className="btn btn-main" onClick={() => setDialog({ kind: 'user' })}>
                Add user
              </button>
            }
          >
            <Panel>
              <table className="grid-table">
                <thead>
                  <tr>
                    <th>User</th>
                    <th>Roles</th>
                    <th>Granted directly</th>
                    <th className="w-0" aria-label="Actions" />
                  </tr>
                </thead>
                <tbody>
                  {users.map((u) => (
                    <tr key={u.name}>
                      <td>
                        <span className="font-medium">{u.name}</span>
                        <span className="block text-soft">{u.auth.join(', ').replaceAll('_', ' ')}</span>
                      </td>
                      <td>{u.roles.join(', ') || <span className="text-soft">None</span>}</td>
                      <td>
                        <Grants list={u.grants} />
                      </td>
                      <td>
                        {u.read_only ? (
                          <span className="whitespace-nowrap text-soft" title="Defined in a server config file, or the user Sangam connects with">
                            Not editable here
                          </span>
                        ) : (
                          <div className="flex gap-2">
                            <button className="btn" onClick={() => setDialog({ kind: 'edit', user: u })}>
                              Roles
                            </button>
                            <button className="btn" onClick={() => setDialog({ kind: 'password', user: u })}>
                              New password
                            </button>
                            <button className="btn btn-danger" onClick={() => setDialog({ kind: 'drop', user: u })}>
                              Delete
                            </button>
                          </div>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </Panel>
          </Section>
          <Section
            title="Database roles"
            about="Named sets of rights that you give to users."
            actions={
              <button className="btn" onClick={() => setDialog({ kind: 'role' })}>
                Add role
              </button>
            }
          >
            {roles.length === 0 ? (
              <Panel className="px-4 py-4 text-soft">No roles yet. Add one, then give it to users.</Panel>
            ) : (
              <Panel>
                <table className="grid-table">
                  <thead>
                    <tr>
                      <th>Role</th>
                      <th>Rights</th>
                      <th>Held by</th>
                    </tr>
                  </thead>
                  <tbody>
                    {roles.map((r) => (
                      <tr key={r.name}>
                        <td className="font-medium">{r.name}</td>
                        <td>
                          <Grants list={r.grants} />
                        </td>
                        <td>{r.members.join(', ') || <span className="text-soft">No one</span>}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </Panel>
            )}
          </Section>
          {dialog?.kind === 'user' && <UserDialog id={id} roles={roles} onClose={close} />}
          {dialog?.kind === 'edit' && <UserDialog id={id} roles={roles} user={dialog.user} onClose={close} />}
          {dialog?.kind === 'password' && <PasswordDialog id={id} user={dialog.user} onClose={close} />}
          {dialog?.kind === 'role' && <RoleDialog id={id} onClose={close} />}
          {dialog?.kind === 'drop' && (
            <Confirm title={`Delete ${dialog.user.name}?`} verb="Delete user" run={() => drop.mutateAsync(dialog.user.name)} onClose={close}>
              This removes the user from ClickHouse. Anything that connects as {dialog.user.name} stops working, and it cannot be undone.
            </Confirm>
          )}
        </>
      )}
    </Loaded>
  )
}

function Grants({ list }: { list: string[] }) {
  if (list.length === 0) return <span className="text-soft">None</span>
  if (list.length <= 3) return <>{list.join(', ')}</>
  return (
    <details>
      <summary>
        {list.slice(0, 2).join(', ')} <span className="link">and {list.length - 2} more</span>
      </summary>
      <ul className="mt-1 max-h-48 overflow-y-auto">
        {list.slice(2).map((g) => (
          <li key={g}>{g}</li>
        ))}
      </ul>
    </details>
  )
}

function Password({ name, password, onClose }: { name: string; password: string; onClose: () => void }) {
  return (
    <>
      <p className="mb-3">This is the password for {name}. Store it now. It is not shown again.</p>
      <CopyBox label="password" text={password} />
      <div className="mt-4 flex justify-end">
        <button className="btn btn-main" onClick={onClose}>
          Done
        </button>
      </div>
    </>
  )
}

function UserDialog({ id, roles, user, onClose }: { id: string; roles: RoleInfo[]; user?: User; onClose: () => void }) {
  const save = useAction<object, { password: string } | null>(user ? 'PUT' : 'POST', `/clusters/${id}/access/users${user ? '/' + encodeURIComponent(user.name) : ''}`)
  const [name, setName] = useState(user?.name ?? '')
  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const chosen = new FormData(e.currentTarget).getAll('role')
    const ok = await save.mutateAsync(user ? { roles: chosen } : { name, roles: chosen }).then(() => true, () => false)
    if (ok && user) onClose()
  }
  return (
    <Dialog title={user ? `Roles of ${user.name}` : 'Add database user'} onClose={onClose}>
      {save.data ? (
        <Password name={name} password={save.data.password} onClose={onClose} />
      ) : (
        <form onSubmit={submit} className="space-y-4">
          {!user && (
            <Field label="Name" help="Sangam makes a strong password and shows it once.">
              <input className="input" required maxLength={100} value={name} onChange={(e) => setName(e.target.value)} autoFocus autoComplete="off" />
            </Field>
          )}
          <fieldset>
            <legend className="mb-1 font-medium">Roles</legend>
            {roles.length === 0 && <p className="text-soft">There are no roles yet. Without one, the user can sign in but cannot read anything.</p>}
            <div className="space-y-1.5">
              {roles.map((r) => (
                <label key={r.name} className="flex gap-2 rounded border border-line px-3 py-2 has-checked:border-water">
                  <input type="checkbox" name="role" value={r.name} defaultChecked={user?.roles.includes(r.name)} className="mt-1 accent-[var(--water)]" />
                  <span className="min-w-0">
                    <span className="font-medium">{r.name}</span>
                    <span className="line-clamp-2 text-soft">{r.grants.join(', ') || 'No rights'}</span>
                  </span>
                </label>
              ))}
            </div>
          </fieldset>
          <ErrorNote error={save.error} />
          <div className="flex justify-end">
            <button className="btn btn-main" disabled={save.isPending}>
              {user ? 'Save roles' : 'Add user'}
            </button>
          </div>
        </form>
      )}
    </Dialog>
  )
}

function PasswordDialog({ id, user, onClose }: { id: string; user: User; onClose: () => void }) {
  const reset = useAction<void, { password: string }>('POST', `/clusters/${id}/access/users/${encodeURIComponent(user.name)}/password`, () => ({}))
  return (
    <Dialog title={`New password for ${user.name}`} onClose={onClose}>
      {reset.data ? (
        <Password name={user.name} password={reset.data.password} onClose={onClose} />
      ) : (
        <>
          <p className="mb-4">The current password stops working at once. Update everything that connects as {user.name}.</p>
          <ErrorNote error={reset.error} />
          <div className="mt-4 flex justify-end">
            <button className="btn btn-main" disabled={reset.isPending} onClick={() => reset.mutate()}>
              Create new password
            </button>
          </div>
        </>
      )}
    </Dialog>
  )
}

function RoleDialog({ id, onClose }: { id: string; onClose: () => void }) {
  const create = useAction<object>('POST', `/clusters/${id}/access/roles`)
  const tables = useApi<{ database: string }[]>(`/clusters/${id}/tables`)
  const databases = [...new Set(tables.data?.map((t) => t.database))].sort()
  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    const ok = await create.mutateAsync({ name: f.get('name'), preset: f.get('preset'), databases: f.getAll('database') }).then(() => true, () => false)
    if (ok) onClose()
  }
  return (
    <Dialog title="Add database role" onClose={onClose}>
      <form onSubmit={submit} className="space-y-4">
        <Field label="Name">
          <input className="input" name="name" required maxLength={100} placeholder="reporting" autoFocus autoComplete="off" />
        </Field>
        <Field label="Can">
          <select className="input" name="preset">
            <option value="read">Read: SELECT</option>
            <option value="write">Read and write: SELECT, INSERT</option>
            <option value="manage">Manage tables: also CREATE, ALTER, DROP, TRUNCATE</option>
          </select>
        </Field>
        <fieldset>
          <legend className="mb-1 font-medium">In databases</legend>
          <Loaded query={tables} rows={2}>
            {() => (
              <div className="grid max-h-48 grid-cols-2 gap-1.5 overflow-y-auto">
                {databases.map((d) => (
                  <label key={d} className="flex items-center gap-2">
                    <input type="checkbox" name="database" value={d} className="accent-[var(--water)]" /> {d}
                  </label>
                ))}
                {databases.length === 0 && <p className="text-soft">This server has no databases with tables.</p>}
              </div>
            )}
          </Loaded>
        </fieldset>
        <ErrorNote error={create.error} />
        <div className="flex justify-end">
          <button className="btn btn-main" disabled={create.isPending}>
            Add role
          </button>
        </div>
      </form>
    </Dialog>
  )
}
