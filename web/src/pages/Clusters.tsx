import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Link, Route, Routes, useNavigate, useParams, useSearchParams } from 'react-router'
import { api, useAction, useApi, useSession, type Cluster, type Overview } from '../api.ts'
import { bytes, count, duration } from '../format.ts'
import { Chart } from '../ui/Chart.tsx'
import { HealthView } from '../ui/Health.tsx'
import { CheckField, Choice, Confirm, CopyBox, Dialog, Empty, ErrorNote, Field, Level, Loaded, Page, Panel, StatusLabel } from '../ui/index.tsx'
import { Access } from './Access.tsx'
import { Queries } from './Queries.tsx'
import { Tabs } from './Settings.tsx'
import { Sql } from './Sql.tsx'
import { TablePage, Tables } from './Tables.tsx'

export function ClustersPage() {
  const { can } = useSession()
  const [params, setParams] = useSearchParams()
  const clusters = useApi<Cluster[]>('/clusters')
  const overview = useApi<Overview>('/overview', { every: 10_000 })
  const add = can('admin') && (
    <button className="btn btn-main" onClick={() => setParams({ add: '' })}>
      Add cluster
    </button>
  )
  return (
    <Page title="Clusters" about="The ClickHouse servers this workspace manages." actions={clusters.data?.length ? add : null}>
      <Loaded query={clusters}>
        {(list) =>
          list.length === 0 ? (
            <Empty title="No clusters yet" action={add}>
              Connect any ClickHouse server that this machine can reach. {!can('admin') && 'Only admins can add clusters.'}
            </Empty>
          ) : (
            <Panel>
              <table className="grid-table middle">
                <thead>
                  <tr>
                    <th className="w-24">Health</th>
                    <th>Name</th>
                    <th>Address</th>
                    <th>Status</th>
                  </tr>
                </thead>
                <tbody>
                  {list.map((c) => {
                    const item = overview.data?.clusters.find((i) => i.id === c.id)
                    return (
                      <tr key={c.id}>
                        <td>{item && <Level score={item.score} status={item.status} />}</td>
                        <td>
                          <Link className="link font-medium" to={`/clusters/${c.id}`}>
                            {c.name}
                          </Link>
                          {c.cluster_name && <span className="block text-soft">Cluster {c.cluster_name}</span>}
                        </td>
                        <td>
                          {c.host}:{c.port}
                          {c.tls && <span className="text-soft"> with TLS</span>}
                        </td>
                        <td>{item && <StatusLabel status={item.status} checked={item.checked} />}</td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </Panel>
          )
        }
      </Loaded>
      {params.has('add') && <ClusterDialog onClose={() => setParams({})} />}
    </Page>
  )
}

export function ClusterPage() {
  const id = useParams().id!
  const { can } = useSession()
  const navigate = useNavigate()
  const clusters = useApi<Cluster[]>('/clusters')
  const [dialog, setDialog] = useState<'edit' | 'remove' | null>(null)
  const remove = useAction('DELETE', `/clusters/${id}`)
  const cluster = clusters.data?.find((c) => c.id === id)
  if (clusters.data && !cluster) {
    return (
      <Page title="Cluster not found">
        <Link className="link" to="/clusters">
          See all clusters
        </Link>
      </Page>
    )
  }
  const base = `/clusters/${id}`
  const tabs: [string, string][] = [
    [base, 'Health'],
    [`${base}/activity`, 'Activity'],
    [`${base}/queries`, 'Queries'],
    [`${base}/tables`, 'Tables'],
  ]
  if (can('editor')) tabs.push([`${base}/sql`, 'SQL'])
  if (can('admin')) tabs.push([`${base}/access`, 'Users and roles'])
  return (
    <Page
      title={cluster?.name ?? '…'}
      actions={
        can('admin') &&
        cluster && (
          <>
            <button className="btn" onClick={() => setDialog('edit')}>
              Edit
            </button>
            <button className="btn btn-danger" onClick={() => setDialog('remove')}>
              Remove
            </button>
          </>
        )
      }
    >
      <Tabs tabs={tabs} />
      <Routes>
        <Route index element={<HealthView id={id} />} />
        <Route path="activity" element={<Activity id={id} />} />
        <Route path="queries" element={<Queries id={id} />} />
        <Route path="tables" element={<Tables id={id} />} />
        <Route path="tables/:database/:table" element={<TablePage id={id} />} />
        <Route path="sql" element={<Sql id={id} />} />
        <Route path="access" element={<Access id={id} />} />
      </Routes>
      {dialog === 'edit' && cluster && <ClusterDialog cluster={cluster} onClose={() => setDialog(null)} />}
      {dialog === 'remove' && cluster && (
        <Confirm
          title={`Remove ${cluster.name}?`}
          verb="Remove cluster"
          onClose={() => setDialog(null)}
          run={async () => {
            await remove.mutateAsync()
            navigate('/clusters')
          }}
        >
          Sangam forgets the connection, its pipelines, and their health history and issues. Nothing in ClickHouse changes.
        </Confirm>
      )}
    </Page>
  )
}

type Sample = { at: string; queries: number; failed: number; inserted_rows: number; selected_rows: number; cpu_cores: number; memory: number; merges: number }
type Metrics = {
  now: {
    version: string
    uptime_seconds: number
    servers: number
    memory_used: number
    memory_total: number
    running_queries: number
    running_merges: number
    parts: number
    rows: number
    compressed_bytes: number
    uncompressed_bytes: number
    disk_free: number
    disk_total: number
  }
  series: Sample[]
}

function Activity({ id }: { id: string }) {
  const [hours, setHours] = useState(1)
  const q = useApi<Metrics>(`/clusters/${id}/metrics?hours=${hours}`, { every: hours <= 6 ? 15_000 : 60_000 })
  const each = (k: keyof Omit<Sample, 'at'>) => q.data?.series.map((s) => s[k]) ?? []
  return (
    <Loaded query={q} rows={8}>
      {({ now, series }) => {
        const at = series.map((s) => s.at)
        return (
          <>
            <Panel className="mb-6">
              <dl className="grid grid-cols-2 gap-x-6 gap-y-3 px-4 py-3.5 sm:grid-cols-3 lg:grid-cols-6">
                <Fact label="Version" value={now.version} />
                <Fact label="Up for" value={duration(now.uptime_seconds)} />
                <Fact label="Rows stored" value={count(now.rows)} />
                <Fact label="Size on disk" value={bytes(now.compressed_bytes)} note={now.compressed_bytes ? `${(now.uncompressed_bytes / now.compressed_bytes).toFixed(1)}× compressed` : undefined} />
                <Fact label="Active parts" value={count(now.parts)} note={`${now.running_merges} merging`} />
                <Fact label="Disk free" value={bytes(now.disk_free)} note={`of ${bytes(now.disk_total)}`} />
              </dl>
            </Panel>
            <div className="mb-3 flex justify-end">
              <Choice
                label="Time range"
                value={hours}
                onChange={setHours}
                options={[
                  [1, '1 hour'],
                  [6, '6 hours'],
                  [24, '1 day'],
                  [168, '7 days'],
                ]}
              />
            </div>
            {series.length < 2 ? (
              <Empty title="No history yet">ClickHouse keeps these numbers in system.metric_log. If they do not appear within a few minutes, turn on metric_log in the server config.</Empty>
            ) : (
              <div className="grid gap-4 lg:grid-cols-2">
                <Chart
                  sync={id}
                  title="Queries per second"
                  at={at}
                  format={count}
                  series={[
                    { label: 'All', values: each('queries') },
                    { label: 'Failed', values: each('failed'), color: '--crit' },
                  ]}
                />
                <Chart sync={id} title="Memory" at={at} format={bytes} inBytes series={[{ label: 'Memory', values: each('memory') }]} />
                <Chart sync={id} title="Rows inserted per second" at={at} format={count} series={[{ label: 'Rows', values: each('inserted_rows') }]} />
                <Chart sync={id} title="Rows read per second" at={at} format={count} series={[{ label: 'Rows', values: each('selected_rows') }]} />
                <Chart sync={id} title="CPU cores in use" at={at} format={count} series={[{ label: 'Cores', values: each('cpu_cores') }]} />
                <Chart sync={id} title="Merges running" at={at} format={count} series={[{ label: 'Merges', values: each('merges') }]} />
              </div>
            )}
          </>
        )
      }}
    </Loaded>
  )
}

export function Fact({ label, value, note }: { label: string; value: string; note?: string }) {
  return (
    <div className="min-w-0">
      <dt className="text-soft">{label}</dt>
      <dd className="text-xl font-semibold wrap-anywhere tabular-nums">
        {value}
      </dd>
      {note && <dd className="text-sm text-soft">{note}</dd>}
    </div>
  )
}

type Probe = { version: string; hostname: string; uptime_seconds: number; clusters: string[]; missing: string[] }

const grants = `CREATE USER sangam IDENTIFIED BY 'choose-a-password';
GRANT SELECT ON system.* TO sangam;
GRANT SHOW DATABASES, SHOW TABLES, SHOW COLUMNS, SHOW DICTIONARIES ON *.* TO sangam;
-- Only with a cluster name: read from every replica
GRANT REMOTE ON *.* TO sangam;
-- Optional: let editors query your data (repeat per database)
GRANT SELECT ON my_database.* TO sangam;
-- Optional: let editors stop queries
GRANT KILL QUERY ON *.* TO sangam;
-- Optional: see and manage database users and roles
GRANT SHOW ACCESS, CREATE USER, ALTER USER, DROP USER, CREATE ROLE, DROP ROLE, ROLE ADMIN ON *.* TO sangam;
-- Optional: create roles from presets (repeat per database)
GRANT SELECT, INSERT, ALTER, CREATE TABLE, CREATE VIEW, CREATE DICTIONARY, DROP TABLE, DROP VIEW,
  DROP DICTIONARY, TRUNCATE, OPTIMIZE ON my_database.* TO sangam WITH GRANT OPTION;`

function ClusterDialog({ cluster, onClose }: { cluster?: Cluster; onClose: () => void }) {
  const { ws } = useSession()
  const navigate = useNavigate()
  const [protocol, setProtocol] = useState(cluster?.protocol ?? 'native')
  const [tls, setTls] = useState(cluster?.tls ?? false)
  const usual = protocol === 'native' ? (tls ? 9440 : 9000) : tls ? 8443 : 8123
  const [port, setPort] = useState<number | null>(cluster?.port ?? null)
  const save = useAction<object, { id: string }>(cluster ? 'PUT' : 'POST', cluster ? `/clusters/${cluster.id}` : '/clusters')
  const test = useMutation({ mutationFn: (body: object) => api<Probe>('POST', `/workspaces/${ws.id}/clusters/test`, { ...body, id: cluster?.id ?? '' }) })
  const read = (form: HTMLFormElement) => {
    const f = new FormData(form)
    const password = String(f.get('password'))
    return {
      name: f.get('name'),
      host: f.get('host'),
      port: port ?? usual,
      protocol,
      tls,
      tls_skip_verify: tls && f.has('skip'),
      username: f.get('username'),
      cluster_name: f.get('cluster_name'),
      ...(cluster && password === '' ? {} : { password }),
    }
  }
  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const out = await save.mutateAsync(read(e.currentTarget)).catch(() => null)
    if (!out) return
    onClose()
    if (!cluster) navigate(`/clusters/${out.id}`)
  }
  return (
    <Dialog title={cluster ? `Edit ${cluster.name}` : 'Add cluster'} onClose={onClose}>
      <form onSubmit={submit} className="space-y-3.5" autoComplete="off">
        <Field label="Name">
          <input className="input" name="name" required maxLength={100} defaultValue={cluster?.name} placeholder="Production" autoFocus />
        </Field>
        <div className="grid grid-cols-[1fr_110px] gap-3">
          <Field label="Host">
            <input className="input" name="host" required defaultValue={cluster?.host} placeholder="clickhouse.example.com" />
          </Field>
          <Field label="Port">
            <input className="input" type="number" min={1} max={65535} value={port ?? usual} onChange={(e) => setPort(e.target.value ? Number(e.target.value) : null)} />
          </Field>
        </div>
        <Field label="Protocol">
          <select className="input" value={protocol} onChange={(e) => setProtocol(e.target.value as Cluster['protocol'])}>
            <option value="native">Native</option>
            <option value="http">HTTP</option>
          </select>
        </Field>
        <CheckField label="Use TLS" checked={tls} onChange={(e) => setTls(e.target.checked)} />
        {tls && <CheckField label="Accept any certificate" name="skip" defaultChecked={cluster?.tls_skip_verify} help="Only for a self-signed certificate on a network you trust." />}
        <div className="grid grid-cols-2 gap-3">
          <Field label="Username">
            <input className="input" name="username" required defaultValue={cluster?.username ?? 'sangam'} autoComplete="off" />
          </Field>
          <Field label="Password">
            <input className="input" type="password" name="password" placeholder={cluster ? 'Unchanged' : ''} autoComplete="new-password" />
          </Field>
        </div>
        <Field label="Cluster name (optional)" help="Only for several servers: the name in system.clusters. Sangam then reads from every replica.">
          <input className="input" name="cluster_name" defaultValue={cluster?.cluster_name} list="known-clusters" />
          <datalist id="known-clusters">{test.data?.clusters.map((c) => <option key={c} value={c} />)}</datalist>
        </Field>
        <details>
          <summary className="link w-fit">Create a ClickHouse user for Sangam</summary>
          <div className="mt-2">
            <CopyBox label="SQL" text={grants} />
          </div>
        </details>
        <ErrorNote error={save.error ?? test.error} />
        {test.data && !save.error && (
          <div className="rounded-md bg-sunk px-3 py-2.5">
            <p className="font-medium text-water">Connected to ClickHouse {test.data.version}</p>
            {test.data.missing.length > 0 && (
              <>
                <p className="mt-1">This user lacks grants for:</p>
                <ul className="list-disc pl-5">
                  {test.data.missing.map((m) => (
                    <li key={m}>{m}</li>
                  ))}
                </ul>
              </>
            )}
          </div>
        )}
        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className="btn" disabled={test.isPending} onClick={(e) => e.currentTarget.form!.reportValidity() && test.mutate(read(e.currentTarget.form!))}>
            {test.isPending ? 'Testing…' : 'Test connection'}
          </button>
          <button className="btn btn-main" disabled={save.isPending}>
            {save.isPending ? 'Connecting…' : cluster ? 'Save changes' : 'Add cluster'}
          </button>
        </div>
      </form>
    </Dialog>
  )
}

