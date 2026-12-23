import { useState, type FormEvent } from 'react'
import { useAction, useApi, useSession, type Role } from '../api.ts'
import { ago } from '../format.ts'
import { Confirm, CopyBox, Dialog, ErrorNote, Field, Loaded, Page, Panel, Section } from '../ui/index.tsx'

type Member = { id: string; email: string; name: string; role: Role; pending: boolean; last_login_at: string | null; expires_at: string | null }

const roles: [Role, string, string][] = [
  ['viewer', 'Viewer', 'Sees health, issues, queries and tables.'],
  ['editor', 'Editor', 'Also runs SQL, stops queries and manages sources.'],
  ['admin', 'Admin', 'Also manages clusters, database users, people, alerts and API tokens.'],
  ['owner', 'Owner', 'Also manages other owners and creates workspaces.'],
]

export function People() {
  const { me, can } = useSession()
  const q = useApi<Member[]>('/members')
  const [inviting, setInviting] = useState(false)
  const [removing, setRemoving] = useState<Member | null>(null)
  const setRole = useAction<{ id: string; role: Role }>('PUT', (m) => `/members/${m.id}`, (m) => ({ role: m.role }))
  const remove = useAction<Member>('DELETE', (m) => (m.pending ? `/invites/${m.id}` : `/members/${m.id}`))
  const grantable = roles.filter(([r]) => r !== 'owner' || can('owner'))
  return (
    <Page
      title="People"
      about="Who can sign in to this workspace. For users inside ClickHouse, open a cluster and choose Users and roles."
      actions={
        can('admin') && (
          <button className="btn btn-main" onClick={() => setInviting(true)}>
            Invite someone
          </button>
        )
      }
    >
      <ErrorNote error={setRole.error} />
      <Loaded query={q}>
        {(members) => (
          <Panel className="mb-9">
            <table className="grid-table">
              <thead>
                <tr>
                  <th>Person</th>
                  <th>Role</th>
                  <th>Last sign-in</th>
                  {can('admin') && <th className="w-0" aria-label="Actions" />}
                </tr>
              </thead>
              <tbody>
                {members.map((m) => {
                  const editable = can('admin') && !m.pending && (m.role !== 'owner' || can('owner'))
                  return (
                    <tr key={m.id}>
                      <td>
                        <span className="font-medium">{m.name || m.email}</span>
                        {m.id === me.id && <span className="text-soft"> (you)</span>}
                        {m.name && <span className="block text-soft">{m.email}</span>}
                      </td>
                      <td>
                        {editable ? (
                          <select className="input w-32" aria-label={`Role of ${m.email}`} value={m.role} onChange={(e) => setRole.mutate({ id: m.id, role: e.target.value as Role })}>
                            {grantable.map(([r, label]) => (
                              <option key={r} value={r}>
                                {label}
                              </option>
                            ))}
                          </select>
                        ) : (
                          roles.find(([r]) => r === m.role)![1]
                        )}
                      </td>
                      <td>{m.pending ? `Invited, link expires ${ago(m.expires_at)}` : ago(m.last_login_at)}</td>
                      {can('admin') && (
                        <td>
                          {(m.pending || editable) && (
                            <button className="btn btn-danger" onClick={() => setRemoving(m)}>
                              {m.pending ? 'Cancel invitation' : 'Remove'}
                            </button>
                          )}
                        </td>
                      )}
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </Panel>
        )}
      </Loaded>
      <Section title="What each role can do">
        <dl className="grid max-w-[70ch] grid-cols-[90px_1fr] gap-y-1.5">
          {roles.map(([r, label, text]) => (
            <div key={r} className="contents">
              <dt className="font-semibold">{label}</dt>
              <dd>{text}</dd>
            </div>
          ))}
        </dl>
      </Section>
      {inviting && <Invite roles={grantable} onClose={() => setInviting(false)} />}
      {removing && (
        <Confirm title={removing.pending ? 'Cancel this invitation?' : `Remove ${removing.email}?`} verb={removing.pending ? 'Cancel invitation' : 'Remove'} run={() => remove.mutateAsync(removing)} onClose={() => setRemoving(null)}>
          {removing.pending ? `The link sent to ${removing.email} stops working.` : 'They lose access to this workspace at once, and API tokens they created stop working.'}
        </Confirm>
      )}
    </Page>
  )
}

function Invite({ roles, onClose }: { roles: [Role, string, string][]; onClose: () => void }) {
  const invite = useAction<object, { token: string }>('POST', '/members')
  const [email, setEmail] = useState('')
  if (invite.data) {
    return (
      <Dialog title="Send this link" onClose={onClose}>
        <p className="mb-3">
          Give this link to {email}. It works once, for 7 days, and is not shown again.
        </p>
        <CopyBox label="invitation link" text={`${window.location.origin}/invite/${invite.data.token}`} />
        <div className="mt-4 flex justify-end">
          <button className="btn btn-main" onClick={onClose}>
            Done
          </button>
        </div>
      </Dialog>
    )
  }
  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    invite.mutate({ email, role: new FormData(e.currentTarget).get('role') })
  }
  return (
    <Dialog title="Invite someone" onClose={onClose}>
      <form onSubmit={submit} className="space-y-4">
        <Field label="Email">
          <input className="input" type="email" required autoFocus value={email} onChange={(e) => setEmail(e.target.value)} />
        </Field>
        <fieldset>
          <legend className="mb-1 font-medium">Role</legend>
          <div className="space-y-1.5">
            {roles.map(([r, label, text]) => (
              <label key={r} className="flex gap-2 rounded border border-line px-3 py-2 has-checked:border-water">
                <input type="radio" name="role" value={r} defaultChecked={r === 'viewer'} className="mt-1 accent-[var(--water)]" />
                <span>
                  <span className="font-medium">{label}</span>
                  <span className="block text-soft">{text}</span>
                </span>
              </label>
            ))}
          </div>
        </fieldset>
        <ErrorNote error={invite.error} />
        <div className="flex justify-end gap-2">
          <button type="button" className="btn" onClick={onClose}>
            Cancel
          </button>
          <button className="btn btn-main" disabled={invite.isPending}>
            Create invitation
          </button>
        </div>
      </form>
    </Dialog>
  )
}
