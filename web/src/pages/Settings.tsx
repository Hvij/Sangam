import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { NavLink, Navigate, Route, Routes } from 'react-router'
import { api, queryClient, useAction, useApi, useSession, type Role } from '../api.ts'
import { ago, when } from '../format.ts'
import { CheckField, Confirm, CopyBox, Dialog, Empty, ErrorNote, Field, Loaded, Page, Panel, Section } from '../ui/index.tsx'

export function Tabs({ tabs }: { tabs: [string, string][] }) {
  return (
    <nav className="mb-7 flex gap-5 overflow-x-auto border-b border-line" aria-label="Sections">
      {tabs.map(([to, label], i) => (
        <NavLink key={to} to={to} end={i === 0} className={({ isActive }) => `-mb-px border-b-2 px-0.5 pb-2 whitespace-nowrap ${isActive ? 'border-water font-semibold text-water' : 'border-transparent text-soft hover:text-ink'}`}>
          {label}
        </NavLink>
      ))}
    </nav>
  )
}

export function SettingsPage() {
  const { can } = useSession()
  const admin = can('admin')
  return (
    <Page title="Settings">
      <Tabs tabs={[...(admin ? ([['/settings', 'Workspace'], ['/settings/alerts', 'Alerts'], ['/settings/tokens', 'API and MCP'], ['/settings/audit', 'Audit log']] as [string, string][]) : []), ['/settings/account', 'Your account']]} />
      <Routes>
        {admin && <Route index element={<General />} />}
        {admin && <Route path="alerts" element={<Alerts />} />}
        {admin && <Route path="tokens" element={<Tokens />} />}
        {admin && <Route path="audit" element={<Audit />} />}
        <Route path="account" element={<Account />} />
        <Route path="*" element={<Navigate to="/settings/account" replace />} />
      </Routes>
    </Page>
  )
}

type Settings = { name: string; check_interval_seconds: number; history_days: number }

function General() {
  const { can, switchTo } = useSession()
  const q = useApi<Settings>('/settings')
  const save = useAction<object>('PUT', '/settings')
  const [adding, setAdding] = useState(false)
  const create = useMutation({ mutationFn: (name: string) => api<{ id: string }>('POST', '/workspaces', { name }) })
  return (
    <>
      <Loaded query={q}>
        {(s) => (
          <form
            className="max-w-md space-y-4"
            onSubmit={async (e) => {
              e.preventDefault()
              const f = new FormData(e.currentTarget)
              await save.mutateAsync({ name: f.get('name'), check_interval_seconds: Number(f.get('interval')), history_days: Number(f.get('days')) })
              queryClient.invalidateQueries({ queryKey: ['me'] })
            }}
          >
            <Field label="Workspace name">
              <input className="input" name="name" required maxLength={100} defaultValue={s.name} />
            </Field>
            <Field label="Check every (seconds)" help="How often Sangam checks each cluster and source. 15 to 3600.">
              <input className="input" name="interval" type="number" min={15} max={3600} required defaultValue={s.check_interval_seconds} />
            </Field>
            <Field label="Keep health history for (days)" help="1 to 365.">
              <input className="input" name="days" type="number" min={1} max={365} required defaultValue={s.history_days} />
            </Field>
            <ErrorNote error={save.error} />
            <button className="btn btn-main" disabled={save.isPending}>
              {save.isSuccess ? 'Saved' : 'Save changes'}
            </button>
          </form>
        )}
      </Loaded>
      {can('owner') && (
        <div className="mt-10">
          <Section title="More workspaces" about="A workspace has its own clusters, sources, people and tokens. Use one per team or environment.">
            <button className="btn" onClick={() => setAdding(true)}>
              New workspace
            </button>
          </Section>
        </div>
      )}
      {adding && (
        <Dialog title="New workspace" onClose={() => setAdding(false)}>
          <form
            className="space-y-4"
            onSubmit={async (e) => {
              e.preventDefault()
              const w = await create.mutateAsync(String(new FormData(e.currentTarget).get('name')))
              await queryClient.invalidateQueries({ queryKey: ['me'] })
              switchTo(w.id)
            }}
          >
            <Field label="Name">
              <input className="input" name="name" required maxLength={100} autoFocus />
            </Field>
            <ErrorNote error={create.error} />
            <div className="flex justify-end">
              <button className="btn btn-main" disabled={create.isPending}>
                Create workspace
              </button>
            </div>
          </form>
        </Dialog>
      )}
    </>
  )
}

type Channel = { id: string; name: string; kind: 'slack' | 'webhook'; min_severity: 'warn' | 'crit'; enabled: boolean; last_sent_at: string | null; last_error: string }

function Alerts() {
  const q = useApi<Channel[]>('/channels')
  const [editing, setEditing] = useState<Channel | 'new' | null>(null)
  const [removing, setRemoving] = useState<Channel | null>(null)
  const remove = useAction<string>('DELETE', (id) => `/channels/${id}`)
  const test = useAction<string>('POST', (id) => `/channels/${id}/test`, () => ({}))
  const add = (
    <button className="btn btn-main" onClick={() => setEditing('new')}>
      Add channel
    </button>
  )
  return (
    <Section title="Alert channels" about="Sangam posts here when a check fails twice in a row, when a warning becomes critical, and when the issue is resolved." actions={q.data?.length ? add : undefined}>
      <Loaded query={q}>
        {(list) =>
          list.length === 0 ? (
            <Empty title="No one is told about issues yet" action={add}>
              Send alerts to a Slack channel, or to any address that accepts JSON.
            </Empty>
          ) : (
            <Panel>
              <table className="grid-table">
                <thead>
                  <tr>
                    <th>Channel</th>
                    <th>Sends</th>
                    <th>Last alert</th>
                    <th className="w-0" aria-label="Actions" />
                  </tr>
                </thead>
                <tbody>
                  {list.map((c) => (
                    <tr key={c.id}>
                      <td>
                        <span className="font-medium">{c.name}</span>
                        <span className="block text-soft">
                          {c.kind === 'slack' ? 'Slack' : 'Webhook'}
                          {!c.enabled && ', paused'}
                        </span>
                      </td>
                      <td>{c.min_severity === 'crit' ? 'Critical only' : 'Warnings and critical'}</td>
                      <td>
                        {c.last_error ? <span className="text-crit">Failed: {c.last_error}</span> : ago(c.last_sent_at)}
                        {test.variables === c.id && test.isSuccess && <span className="block text-water">Test delivered</span>}
                      </td>
                      <td>
                        <div className="flex gap-2">
                          <button className="btn" disabled={test.isPending} onClick={() => test.mutate(c.id)}>
                            Send test
                          </button>
                          <button className="btn" onClick={() => setEditing(c)}>
                            Edit
                          </button>
                          <button className="btn btn-danger" onClick={() => setRemoving(c)}>
                            Remove
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </Panel>
          )
        }
      </Loaded>
      <div className="mt-3">
        <ErrorNote error={test.error} />
      </div>
      {editing && <ChannelDialog channel={editing === 'new' ? undefined : editing} onClose={() => setEditing(null)} />}
      {removing && (
        <Confirm title={`Remove ${removing.name}?`} verb="Remove channel" run={() => remove.mutateAsync(removing.id)} onClose={() => setRemoving(null)}>
          Alerts are no longer sent there.
        </Confirm>
      )}
    </Section>
  )
}

function ChannelDialog({ channel, onClose }: { channel?: Channel; onClose: () => void }) {
  const save = useAction<object>(channel ? 'PUT' : 'POST', channel ? `/channels/${channel.id}` : '/channels')
  const [kind, setKind] = useState(channel?.kind ?? 'slack')
  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    const url = String(f.get('url'))
    const ok = await save
      .mutateAsync({ name: f.get('name'), kind, min_severity: f.get('min_severity'), enabled: f.has('enabled'), ...(url ? { url } : {}) })
      .then(() => true)
      .catch(() => false)
    if (ok) onClose()
  }
  return (
    <Dialog title={channel ? `Edit ${channel.name}` : 'Add channel'} onClose={onClose}>
      <form onSubmit={submit} className="space-y-4">
        <Field label="Name">
          <input className="input" name="name" required maxLength={100} defaultValue={channel?.name} autoFocus />
        </Field>
        <Field label="Type">
          <select className="input" value={kind} onChange={(e) => setKind(e.target.value as Channel['kind'])}>
            <option value="slack">Slack</option>
            <option value="webhook">Webhook</option>
          </select>
        </Field>
        <Field label="Webhook address" help={kind === 'slack' ? 'In Slack, create an app with an incoming webhook and paste its address.' : 'Sangam sends a POST with the issue as JSON.'}>
          <input className="input" name="url" type="url" required={!channel} placeholder={channel ? 'Unchanged' : 'https://'} autoComplete="off" />
        </Field>
        <Field label="Send">
          <select className="input" name="min_severity" defaultValue={channel?.min_severity ?? 'warn'}>
            <option value="warn">Warnings and critical issues</option>
            <option value="crit">Critical issues only</option>
          </select>
        </Field>
        <CheckField label="Send alerts" name="enabled" defaultChecked={channel?.enabled ?? true} help="Clear this to pause the channel." />
        <ErrorNote error={save.error} />
        <div className="flex justify-end">
          <button className="btn btn-main" disabled={save.isPending}>
            {channel ? 'Save changes' : 'Add channel'}
          </button>
        </div>
      </form>
    </Dialog>
  )
}

type Token = { id: string; name: string; role: Role; allow_sql: boolean; hint: string; created_by: string; expires_at: string | null; last_used_at: string | null }

function Tokens() {
  const q = useApi<Token[]>('/tokens')
  const [adding, setAdding] = useState(false)
  const [removing, setRemoving] = useState<Token | null>(null)
  const remove = useAction<string>('DELETE', (id) => `/tokens/${id}`)
  return (
    <>
      <Section title="Connect an AI agent" about="Sangam is an MCP server. An agent can read health, issues, queries, tables and users here without opening this page. It cannot change anything.">
        <CopyBox label="MCP address" text={`${window.location.origin}/mcp`} />
        <p className="mt-2 max-w-[70ch] text-soft">Create a token below and send it as a Bearer token. The token's role decides which tools the agent sees. For Claude Code:</p>
        <div className="mt-2">
          <CopyBox label="command" text={`claude mcp add --transport http sangam ${window.location.origin}/mcp --header "Authorization: Bearer YOUR_TOKEN"`} />
        </div>
      </Section>
      <Section
        title="API tokens"
        about="For agents and scripts. The same token works for MCP and the REST API."
        actions={
          <button className="btn btn-main" onClick={() => setAdding(true)}>
            Create token
          </button>
        }
      >
        <Loaded query={q}>
          {(list) =>
            list.length === 0 ? (
              <Panel className="px-4 py-4 text-soft">No tokens yet.</Panel>
            ) : (
              <Panel>
                <table className="grid-table">
                  <thead>
                    <tr>
                      <th>Token</th>
                      <th>Role</th>
                      <th>SQL</th>
                      <th>Last used</th>
                      <th>Expires</th>
                      <th className="w-0" aria-label="Actions" />
                    </tr>
                  </thead>
                  <tbody>
                    {list.map((t) => (
                      <tr key={t.id}>
                        <td>
                          <span className="font-medium">{t.name}</span>
                          <span className="block text-soft">
                            Ends in {t.hint}, created by {t.created_by}
                          </span>
                        </td>
                        <td className="capitalize">{t.role}</td>
                        <td>{t.allow_sql ? 'Read-only' : 'No'}</td>
                        <td>{ago(t.last_used_at)}</td>
                        <td>{t.expires_at ? ago(t.expires_at) : 'Never'}</td>
                        <td>
                          <button className="btn btn-danger" onClick={() => setRemoving(t)}>
                            Delete
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </Panel>
            )
          }
        </Loaded>
      </Section>
      {adding && <TokenDialog onClose={() => setAdding(false)} />}
      {removing && (
        <Confirm title={`Delete ${removing.name}?`} verb="Delete token" run={() => remove.mutateAsync(removing.id)} onClose={() => setRemoving(null)}>
          Anything that uses this token stops working at once.
        </Confirm>
      )}
    </>
  )
}

function TokenDialog({ onClose }: { onClose: () => void }) {
  const create = useAction<object, { token: string }>('POST', '/tokens')
  const [role, setRole] = useState('viewer')
  if (create.data) {
    return (
      <Dialog title="Copy your token" onClose={onClose}>
        <p className="mb-3">Store it now. It is not shown again.</p>
        <CopyBox label="token" text={create.data.token} />
        <div className="mt-4 flex justify-end">
          <button className="btn btn-main" onClick={onClose}>
            Done
          </button>
        </div>
      </Dialog>
    )
  }
  return (
    <Dialog title="Create token" onClose={onClose}>
      <form
        className="space-y-4"
        onSubmit={(e) => {
          e.preventDefault()
          const f = new FormData(e.currentTarget)
          create.mutate({ name: f.get('name'), role, allow_sql: f.has('sql') && role !== 'viewer', expires_in_days: Number(f.get('days')) })
        }}
      >
        <Field label="Name" help="What will use it, for example “On-call agent”.">
          <input className="input" name="name" required maxLength={100} autoFocus />
        </Field>
        <Field label="Role">
          <select className="input" value={role} onChange={(e) => setRole(e.target.value)}>
            <option value="viewer">Viewer: health, issues, queries, tables</option>
            <option value="editor">Editor: also sources, stopping queries</option>
            <option value="admin">Admin: also clusters, database users, audit log</option>
          </select>
        </Field>
        <CheckField label="Allow read-only SQL" name="sql" disabled={role === 'viewer'} help={role === 'viewer' ? 'Needs the editor or admin role.' : 'The holder can read any data that the cluster’s ClickHouse user can read. An admin token can then also create database users.'} />
        <Field label="Expires">
          <select className="input" name="days" defaultValue="90">
            <option value="30">In 30 days</option>
            <option value="90">In 90 days</option>
            <option value="365">In a year</option>
            <option value="0">Never</option>
          </select>
        </Field>
        <ErrorNote error={create.error} />
        <div className="flex justify-end">
          <button className="btn btn-main" disabled={create.isPending}>
            Create token
          </button>
        </div>
      </form>
    </Dialog>
  )
}

type Entry = { id: number; at: string; actor: string; via: string; action: string; target: string; ip: string }

function Audit() {
  const [before, setBefore] = useState<number[]>([])
  const q = useApi<Entry[]>(`/audit?before=${before.at(-1) ?? 0}`)
  return (
    <Section title="Audit log" about="Every change made in this workspace, newest first, by people and API tokens.">
      <Loaded query={q}>
        {(list) => (
          <>
            <Panel>
              <table className="grid-table">
                <thead>
                  <tr>
                    <th>When</th>
                    <th>Who</th>
                    <th>Action</th>
                    <th>Target</th>
                  </tr>
                </thead>
                <tbody>
                  {list.map((e) => (
                    <tr key={e.id}>
                      <td className="whitespace-nowrap">{when(e.at)}</td>
                      <td>
                        {e.actor}
                        {e.via === 'token' && <span className="text-soft"> (token)</span>}
                      </td>
                      <td className="whitespace-nowrap">{e.action}</td>
                      <td className="break-all">{e.target}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
              {list.length === 0 && <p className="px-4 py-4 text-soft">Nothing more.</p>}
            </Panel>
            <div className="mt-3 flex gap-2">
              <button className="btn" disabled={!before.length} onClick={() => setBefore(before.slice(0, -1))}>
                Newer
              </button>
              <button className="btn" disabled={list.length < 100} onClick={() => setBefore([...before, list.at(-1)!.id])}>
                Older
              </button>
            </div>
          </>
        )}
      </Loaded>
    </Section>
  )
}

function Account() {
  const { me } = useSession()
  const change = useMutation({ mutationFn: (body: object) => api('POST', '/me/password', body) })
  return (
    <Section title="Change password" about={`You are signed in as ${me.email}. Changing the password signs you out on every other device.`}>
      <form
        className="mt-3 max-w-sm space-y-4"
        onSubmit={(e) => {
          e.preventDefault()
          const form = e.currentTarget
          change.mutate(Object.fromEntries(new FormData(form)), { onSuccess: () => form.reset() })
        }}
      >
        <input type="hidden" autoComplete="username" value={me.email} readOnly />
        <Field label="Current password">
          <input className="input" type="password" name="current" required autoComplete="current-password" />
        </Field>
        <Field label="New password" help="At least 10 characters.">
          <input className="input" type="password" name="new" required minLength={10} maxLength={200} autoComplete="new-password" />
        </Field>
        <ErrorNote error={change.error} />
        <button className="btn btn-main" disabled={change.isPending}>
          {change.isSuccess ? 'Password changed' : 'Change password'}
        </button>
      </form>
    </Section>
  )
}
