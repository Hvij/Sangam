import { useMemo } from 'react'
import { Link } from 'react-router'
import { useApi, useSession, type Item, type Overview } from '../api.ts'
import { Empty, Level, Loaded, Page, Panel, Section, StatusLabel } from '../ui/index.tsx'
import { IssueList } from './Issues.tsx'

export function OverviewPage() {
  const { ws, can } = useSession()
  const q = useApi<Overview>('/overview', { every: 10_000 })
  return (
    <Page title={ws.name} about={q.data && <Summary data={q.data} />}>
      <Loaded query={q} rows={6}>
        {(o) =>
          o.clusters.length === 0 && o.sources.length === 0 ? (
            <Empty
              title="Add your first ClickHouse cluster"
              action={
                can('admin') && (
                  <Link className="btn btn-main" to="/clusters?add">
                    Add cluster
                  </Link>
                )
              }
            >
              Sangam connects to it, checks its health, and finds every table that loads data by itself. {!can('admin') && 'Only admins can add clusters.'}
            </Empty>
          ) : (
            <>
              {o.open_issues.length > 0 && (
                <Section title="Needs attention" actions={o.open_issues.length > 4 && <Link className="link" to="/issues">{`See all ${o.open_issues.length}`}</Link>}>
                  <IssueList issues={o.open_issues.slice(0, 4)} />
                </Section>
              )}
              {o.clusters.length > 0 && (
                <Section title="What flows into ClickHouse" about="Tables that load data by themselves, and the cluster each one feeds. Sangam finds them for you.">
                  <Confluence clusters={o.clusters} pipelines={o.pipelines} />
                </Section>
              )}
              <Section
                title="Outside sources"
                about="Systems that Sangam checks from outside ClickHouse."
                actions={
                  can('editor') && (
                    <Link className="btn" to="/sources?add">
                      Add source
                    </Link>
                  )
                }
              >
                {o.sources.length ? (
                  <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    {o.sources.map((s) => (
                      <Tile key={s.id} item={s} to={`/sources/${s.id}`} />
                    ))}
                  </div>
                ) : (
                  <Panel className="px-4 py-4 text-soft">None yet. Add a Kafka cluster, bucket or database to see lag and freshness here.</Panel>
                )}
              </Section>
            </>
          )
        }
      </Loaded>
    </Page>
  )
}

function Summary({ data }: { data: Overview }) {
  const all = [...data.clusters, ...data.sources, ...data.pipelines]
  const bad = all.filter((i) => i.status === 'critical').length
  const warn = all.filter((i) => i.status === 'warning').length
  if (all.length === 0) return null
  const unknown = all.filter((i) => i.status === 'unknown').length
  if (bad + warn + unknown === 0) return <>All {all.length} things Sangam watches are healthy.</>
  const parts = [bad && `${bad} critical`, warn && `${warn} with warnings`, unknown && `${unknown} not known`].filter(Boolean)
  return (
    <>
      {parts.join(', ')}, out of {all.length} watched.
    </>
  )
}

export const kindName: Record<string, string> = { clickhouse: 'ClickHouse', kafka: 'Kafka', s3: 'S3 bucket', postgres: 'PostgreSQL' }

function Tile({ item, to }: { item: Item; to: string }) {
  return (
    <Link to={to} className="flex items-center gap-3 rounded-md border border-line bg-panel px-3.5 py-3 hover:border-soft">
      <Level score={item.score} status={item.status} />
      <span className="min-w-0 flex-1">
        <span className="block truncate font-semibold">{item.name}</span>
        <span className="flex justify-between gap-2">
          <span className="text-soft">{kindName[item.kind] ?? item.kind}</span>
          <StatusLabel status={item.status} checked={item.checked} />
        </span>
      </span>
    </Link>
  )
}

const ROW = 46
const strokes = { healthy: 'var(--water)', warning: 'var(--warn)', critical: 'var(--crit)', unknown: 'var(--soft)' }

/** Pipelines on the left run together into the cluster they feed. */
function Confluence({ clusters, pipelines }: { clusters: Item[]; pipelines: Item[] }) {
  const layout = useMemo(() => {
    let y = 0
    return clusters.map((c) => {
      const feeds = pipelines.filter((p) => p.cluster_id === c.id)
      const rows = Math.max(feeds.length, 2)
      const top = y
      y += rows * ROW + 20
      return { cluster: c, feeds, top, height: rows * ROW }
    })
  }, [clusters, pipelines])
  return (
    <Panel className="px-4 py-4">
      {layout.map(({ cluster, feeds, height }) => (
        <div key={cluster.id} className="grid min-w-[640px] grid-cols-[minmax(230px,1fr)_minmax(140px,1.1fr)_minmax(230px,1fr)] items-center not-last:mb-5">
          <ul>
            {feeds.map((p) => (
              <li key={p.id} style={{ height: ROW }} className="flex items-center">
                <Link to={`/sources/${p.id}`} className="flex min-w-0 items-center gap-2.5 rounded px-1 hover:underline">
                  <Level score={p.score} status={p.status} />
                  <span className="min-w-0">
                    <span className="block truncate font-medium">{p.name}</span>
                    <span className="block text-sm text-soft">{p.kind}</span>
                  </span>
                </Link>
              </li>
            ))}
            {feeds.length === 0 && (
              <li className="pr-4 text-soft">{cluster.checked ? 'No table here loads data by itself. Kafka, S3Queue, RabbitMQ and NATS tables show up when they exist.' : 'Looking for tables that load data…'}</li>
            )}
          </ul>
          <svg viewBox={`0 0 200 ${height}`} preserveAspectRatio="none" style={{ height }} className="w-full" fill="none" aria-hidden>
            {feeds.map((p, i) => {
              const from = i * ROW + ROW / 2
              const to = height / 2 + (i - (feeds.length - 1) / 2) * 7
              const d = `M0 ${from} C 90 ${from}, 100 ${to}, 200 ${to}`
              return (
                <g key={p.id} stroke={strokes[p.status]} vectorEffect="non-scaling-stroke">
                  <path d={d} strokeWidth="6" opacity="0.28" vectorEffect="non-scaling-stroke" />
                  <path d={d} strokeWidth="2" vectorEffect="non-scaling-stroke" strokeDasharray={p.status === 'critical' ? '2 7' : '18 10'} className={p.status === 'healthy' ? 'stream-flow' : ''} />
                </g>
              )
            })}
          </svg>
          <Link to={`/clusters/${cluster.id}`} className="flex items-center gap-3 rounded-md border-2 bg-page px-3.5 py-3 hover:brightness-105" style={{ borderColor: strokes[cluster.status] }}>
            <Level score={cluster.score} status={cluster.status} />
            <span className="min-w-0">
              <span className="block truncate text-lg leading-tight font-semibold">{cluster.name}</span>
              <StatusLabel status={cluster.status} checked={cluster.checked} />
            </span>
          </Link>
        </div>
      ))}
    </Panel>
  )
}
