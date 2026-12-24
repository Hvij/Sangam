import { useState } from 'react'
import { useAction, useApi, useSession } from '../api.ts'
import { ago, bytes, count, duration, millis, when } from '../format.ts'
import { Choice, Confirm, CopyBox, Dialog, ErrorNote, Loaded, Panel, Section } from '../ui/index.tsx'

type Running = { query_id: string; host: string; user: string; elapsed_seconds: number; read_rows: number; total_rows: number; memory: number; query: string }
type Pattern = {
  hash: string
  query: string
  kind: string
  users: string[]
  tables: string[]
  runs: number
  failed: number
  p50_ms: number
  p95_ms: number
  total_ms: number
  read_rows: number
  read_bytes: number
  max_memory: number
  last_seen: string
  last_error: string
}
type Execution = { query_id: string; at: string; user: string; duration_ms: number; read_rows: number; memory: number; error: string }

export function Queries({ id }: { id: string }) {
  return (
    <>
      <RunningNow id={id} />
      <Patterns id={id} />
    </>
  )
}

function RunningNow({ id }: { id: string }) {
  const { can } = useSession()
  const q = useApi<Running[]>(`/clusters/${id}/queries/running`, { every: 3_000 })
  const kill = useAction<string>('POST', (qid) => `/clusters/${id}/queries/${encodeURIComponent(qid)}/kill`, () => ({}))
  const [stopping, setStopping] = useState<Running | null>(null)
  return (
    <Section title="Running now">
      <Loaded query={q} rows={2}>
        {(list) =>
          list.length === 0 ? (
            <Panel className="px-4 py-3.5 text-soft">Nothing is running. This list updates every 3 seconds.</Panel>
          ) : (
            <Panel>
              <table className="grid-table">
                <thead>
                  <tr>
                    <th className="num">Running for</th>
                    <th>Query</th>
                    <th>User</th>
                    <th className="num">Rows read</th>
                    <th className="num">Memory</th>
                    {can('editor') && <th className="w-0" aria-label="Actions" />}
                  </tr>
                </thead>
                <tbody>
                  {list.map((r) => (
                    <tr key={r.query_id + r.host}>
                      <td className="num whitespace-nowrap">{duration(r.elapsed_seconds)}</td>
                      <td className="min-w-64">
                        <code className="line-clamp-2 break-all" title={r.query}>
                          {r.query}
                        </code>
                      </td>
                      <td>{r.user}</td>
                      <td className="num whitespace-nowrap">{count(r.read_rows)}</td>
                      <td className="num whitespace-nowrap">{bytes(r.memory)}</td>
                      {can('editor') && (
                        <td>
                          <button className="btn btn-danger" onClick={() => setStopping(r)}>
                            Stop
                          </button>
                        </td>
                      )}
                    </tr>
                  ))}
                </tbody>
              </table>
            </Panel>
          )
        }
      </Loaded>
      {stopping && (
        <Confirm title="Stop this query?" verb="Stop query" run={() => kill.mutateAsync(stopping.query_id)} onClose={() => setStopping(null)}>
          <p className="mb-2">
            {stopping.user} started it {duration(stopping.elapsed_seconds)} ago. They will see an error.
          </p>
          <pre className="max-h-40 overflow-auto rounded bg-sunk p-2.5 whitespace-pre-wrap">{stopping.query}</pre>
        </Confirm>
      )}
    </Section>
  )
}

const sorts = [
  ['time', 'Total time'],
  ['p95', 'Slowest'],
  ['runs', 'Most run'],
  ['read', 'Most read'],
  ['memory', 'Most memory'],
  ['failed', 'Failed'],
] as [string, string][]

function Patterns({ id }: { id: string }) {
  const [hours, setHours] = useState(24)
  const [sort, setSort] = useState('time')
  const [open, setOpen] = useState<Pattern | null>(null)
  const q = useApi<Pattern[]>(`/clusters/${id}/queries/patterns?hours=${hours}&sort=${sort}`)
  return (
    <Section title="Query patterns" about="Queries that differ only in their values are counted together. Sangam’s own checks are left out. Select one to see its runs.">
      <div className="mb-3 flex flex-wrap justify-between gap-2">
        <Choice label="Sort by" value={sort} onChange={setSort} options={sorts} />
        <Choice
          label="Time range"
          value={hours}
          onChange={setHours}
          options={[
            [1, '1 hour'],
            [24, '1 day'],
            [168, '7 days'],
          ]}
        />
      </div>
      <Loaded query={q}>
        {(list) => {
          const total = list.reduce((n, p) => n + p.total_ms, 0) || 1
          return list.length === 0 ? (
            <Panel className="px-4 py-3.5 text-soft">{sort === 'failed' ? 'No query failed in this time.' : 'No queries in this time.'}</Panel>
          ) : (
            <Panel>
              <table className="grid-table">
                <thead>
                  <tr>
                    <th>Query</th>
                    <th className="num">Share of time</th>
                    <th className="num">Runs</th>
                    <th className="num">Median</th>
                    <th className="num">95th</th>
                    <th className="num">Read</th>
                    <th className="num">Memory</th>
                  </tr>
                </thead>
                <tbody>
                  {list.map((p) => (
                    <tr key={p.hash}>
                      <td className="min-w-64">
                        <button className="block w-full text-left hover:underline" onClick={() => setOpen(p)}>
                          <code className="line-clamp-2 break-all">{p.query}</code>
                        </button>
                        <span className="text-sm text-soft">{p.users.join(', ')}</span>
                        {sort === 'failed' && <span className="line-clamp-2 text-sm text-crit">{p.last_error}</span>}
                      </td>
                      <td className="num">
                        {((p.total_ms / total) * 100).toFixed(p.total_ms / total < 0.1 ? 1 : 0)}%
                        <span className="mt-1 block h-1 rounded-sm bg-sunk" aria-hidden>
                          <span className="ml-auto block h-1 rounded-sm bg-water" style={{ width: `${(p.total_ms / total) * 100}%` }} />
                        </span>
                      </td>
                      <td className="num whitespace-nowrap">
                        {count(p.runs)}
                        {p.failed > 0 && <span className="block text-sm font-semibold text-crit">{count(p.failed)} failed</span>}
                      </td>
                      <td className="num whitespace-nowrap">{millis(p.p50_ms)}</td>
                      <td className="num whitespace-nowrap">{millis(p.p95_ms)}</td>
                      <td className="num whitespace-nowrap">{bytes(p.read_bytes)}</td>
                      <td className="num whitespace-nowrap">{bytes(p.max_memory)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </Panel>
          )
        }}
      </Loaded>
      {open && <PatternDialog id={id} pattern={open} hours={hours} onClose={() => setOpen(null)} />}
    </Section>
  )
}

function PatternDialog({ id, pattern, hours, onClose }: { id: string; pattern: Pattern; hours: number; onClose: () => void }) {
  const q = useApi<Execution[]>(`/clusters/${id}/queries/patterns/${pattern.hash}?hours=${hours}`)
  return (
    <Dialog title="Query pattern" onClose={onClose} wide>
      <div className="max-h-60 overflow-auto">
        <CopyBox label="query" text={pattern.query} />
      </div>
      {pattern.tables.length > 0 && <p className="mt-2 text-soft">Uses {pattern.tables.join(', ')}. Last run {ago(pattern.last_seen)}.</p>}
      <div className="mt-3">
        <ErrorNote error={pattern.last_error && new Error(pattern.last_error)} />
      </div>
      <h3 className="mt-4 mb-2 font-semibold">Latest runs</h3>
      <Loaded query={q}>
        {(list) => (
          <Panel className="max-h-80 overflow-y-auto">
            <table className="grid-table">
              <thead>
                <tr>
                  <th>When</th>
                  <th>User</th>
                  <th className="num">Took</th>
                  <th className="num">Rows read</th>
                  <th className="num">Memory</th>
                  <th>Result</th>
                </tr>
              </thead>
              <tbody>
                {list.map((e) => (
                  <tr key={e.query_id + e.at}>
                    <td className="whitespace-nowrap">{when(e.at)}</td>
                    <td>{e.user}</td>
                    <td className="num whitespace-nowrap">{millis(e.duration_ms)}</td>
                    <td className="num">{count(e.read_rows)}</td>
                    <td className="num whitespace-nowrap">{bytes(e.memory)}</td>
                    <td>{e.error ? <span className="line-clamp-2 break-all text-crit" title={e.error}>{e.error}</span> : 'Finished'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </Panel>
        )}
      </Loaded>
    </Dialog>
  )
}
