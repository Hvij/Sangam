import { AlertTriangle, Check as Tick, CircleDashed, OctagonAlert, RefreshCw } from 'lucide-react'
import { useAction, useApi, useSession, type Check, type DataTable, type HealthDetail } from '../api.ts'
import { ago, bytes, count, when } from '../format.ts'
import { ErrorNote, Level, Loaded, Panel, Section, StatusLabel } from './index.tsx'

const look = {
  ok: { icon: Tick, color: 'text-water', label: 'Passing' },
  warn: { icon: AlertTriangle, color: 'text-warn', label: 'Warning' },
  crit: { icon: OctagonAlert, color: 'text-crit', label: 'Critical' },
  skip: { icon: CircleDashed, color: 'text-soft', label: 'Not checked' },
}
const order = { crit: 0, warn: 1, ok: 2, skip: 3 }

export function CheckList({ checks }: { checks: Check[] }) {
  return (
    <ul>
      {[...checks]
        .sort((a, b) => order[a.state] - order[b.state])
        .map((c) => {
          const { icon: Icon, color, label } = look[c.state]
          return (
            <li key={c.key} className="grid grid-cols-[20px_minmax(0,1fr)] gap-x-3 border-b border-line/60 px-4 py-2.5 last:border-b-0 sm:grid-cols-[20px_190px_minmax(0,1fr)]">
              <Icon size={17} className={`mt-0.5 ${color}`} aria-label={label} />
              <span className="font-medium">{c.title}</span>
              <div className="col-start-2 min-w-0 sm:col-start-3">
                <p className={`break-words ${c.state === 'ok' || c.state === 'skip' ? 'text-soft' : ''}`}>{c.detail}</p>
                {c.hint && <p className="mt-1 max-w-[80ch] text-soft">{c.hint}</p>}
              </div>
            </li>
          )
        })}
    </ul>
  )
}

function cell(column: string, v: unknown) {
  if (v === null || v === undefined) return 'Never'
  if (typeof v === 'boolean') return v ? 'Yes' : 'No'
  if (typeof v === 'number') return /bytes/i.test(column) ? bytes(v) : count(v)
  if (/^\d{4}-\d\d-\d\dT/.test(String(v))) return <span title={when(String(v))}>{ago(String(v))}</span>
  return String(v)
}

export function InfoTable({ table }: { table: DataTable }) {
  return (
    <Section title={table.title}>
      <Panel>
        <table className="grid-table">
          <thead>
            <tr>
              {table.columns.map((c, i) => (
                <th key={c} className={typeof table.rows[0]?.[i] === 'number' ? 'num' : ''}>
                  {c}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {table.rows.map((r, i) => (
              <tr key={i}>
                {r.map((v, j) => (
                  <td key={j} className={typeof v === 'number' ? 'num' : 'break-all'}>
                    {cell(table.columns[j]!, v)}
                  </td>
                ))}
              </tr>
            ))}
            {table.rows.length === 0 && (
              <tr>
                <td colSpan={table.columns.length} className="text-soft">
                  None
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </Panel>
    </Section>
  )
}

/** The worst score in each quarter hour of the last day, as water level. */
function History({ points }: { points: { at: string; score: number }[] }) {
  const now = Date.now()
  const slot = 15 * 60_000
  const bars = new Map(points.map((p) => [Math.floor(Date.parse(p.at) / slot), p.score]))
  const last = Math.floor(now / slot)
  const lowest = points.length ? Math.min(...points.map((p) => p.score)) : null
  return (
    <figure>
      <svg viewBox="0 0 384 56" preserveAspectRatio="none" className="h-14 w-full rounded bg-sunk" role="img" aria-label={lowest === null ? 'No history yet' : `Health score over 24 hours, lowest ${lowest}`}>
        {Array.from({ length: 96 }, (_, i) => {
          const s = bars.get(last - 95 + i)
          if (s === undefined) return null
          const h = Math.max((s / 100) * 56, 2)
          const color = s >= 100 ? 'var(--water)' : s > 60 ? 'var(--warn)' : 'var(--crit)'
          return (
            <rect key={i} x={i * 4} y={56 - h} width={3.4} height={h} fill={color}>
              <title>{`${when(new Date((last - 95 + i) * slot).toISOString())}: ${s}`}</title>
            </rect>
          )
        })}
      </svg>
      <figcaption className="mt-1 flex justify-between text-sm text-soft">
        <span>24 hours ago</span>
        <span>Now</span>
      </figcaption>
    </figure>
  )
}

/** Score, history, checks and supporting tables of one subject. */
export function HealthView({ id }: { id: string }) {
  const { can } = useSession()
  const q = useApi<HealthDetail>(`/health/${id}`, { every: 10_000 })
  const run = useAction('POST', `/health/${id}/check`)
  return (
    <Loaded query={q} rows={6}>
      {(d) =>
        d.health ? (
          <>
            <Panel className="mb-9 grid items-center gap-6 px-5 py-5 md:grid-cols-[auto_minmax(0,1fr)]">
              <div className="flex items-center gap-5">
                <Level size="lg" score={d.health.score} status={d.health.status} />
                <div>
                  <StatusLabel status={d.health.status} />
                  <p className="text-soft">Checked {ago(d.health.at)}</p>
                  {can('editor') && (
                    <button className="link inline-flex items-center gap-1" disabled={run.isPending} onClick={() => run.mutate()}>
                      <RefreshCw size={13} aria-hidden />
                      {run.isPending ? 'Checking…' : 'Check now'}
                    </button>
                  )}
                </div>
              </div>
              <History points={d.history} />
            </Panel>
            <ErrorNote error={run.error} />
            <Section title="Checks">
              <Panel>
                <CheckList checks={d.health.checks} />
              </Panel>
            </Section>
            {d.health.tables.map((t) => (
              <InfoTable key={t.title} table={t} />
            ))}
          </>
        ) : (
          <Panel className="px-5 py-5 text-soft">The first check is running. Results appear here in a few seconds.</Panel>
        )
      }
    </Loaded>
  )
}
