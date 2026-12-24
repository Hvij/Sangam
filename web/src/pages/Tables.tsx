import { useMemo, useState } from 'react'
import { Link, useParams } from 'react-router'
import { useApi } from '../api.ts'
import { ago, bytes, count } from '../format.ts'
import { CopyBox, Empty, Loaded, Panel, Section } from '../ui/index.tsx'
import { Fact } from './Clusters.tsx'

type Table = { database: string; name: string; engine: string; comment: string; rows: number; compressed_bytes: number; uncompressed_bytes: number; parts: number; partitions: number; modified_at: string }

const ratio = (t: { compressed_bytes: number; uncompressed_bytes: number }) => (t.compressed_bytes ? `${(t.uncompressed_bytes / t.compressed_bytes).toFixed(1)}×` : '–')

export function Tables({ id }: { id: string }) {
  const [search, setSearch] = useState('')
  const [system, setSystem] = useState(false)
  const q = useApi<Table[]>(`/clusters/${id}/tables?system=${system}`)
  const shown = useMemo(() => q.data?.filter((t) => `${t.database}.${t.name} ${t.engine}`.toLowerCase().includes(search.toLowerCase())) ?? [], [q.data, search])
  return (
    <>
      <div className="mb-3 flex flex-wrap items-center gap-4">
        <input className="input max-w-xs" type="search" placeholder="Find a table" aria-label="Find a table" value={search} onChange={(e) => setSearch(e.target.value)} />
        <label className="flex items-center gap-2">
          <input type="checkbox" className="size-4 accent-[var(--water)]" checked={system} onChange={(e) => setSystem(e.target.checked)} />
          Show system tables
        </label>
        {q.data && <span className="ml-auto text-soft">{shown.length === 1 ? '1 table' : `${shown.length} tables`}</span>}
      </div>
      <Loaded query={q} rows={8}>
        {() =>
          shown.length === 0 ? (
            <Empty title="No tables">{search ? `Nothing matches “${search}”.` : 'This server has no tables outside the system database, or Sangam’s user may not see them.'}</Empty>
          ) : (
            <Panel>
              <table className="grid-table">
                <thead>
                  <tr>
                    <th>Table</th>
                    <th>Engine</th>
                    <th className="num">Rows</th>
                    <th className="num">Size</th>
                    <th className="num">Compression</th>
                    <th className="num">Parts</th>
                    <th>Changed</th>
                  </tr>
                </thead>
                <tbody>
                  {shown.slice(0, 500).map((t) => (
                    <tr key={t.database + '.' + t.name}>
                      <td className="min-w-56">
                        <Link className="link font-medium wrap-anywhere" to={`/clusters/${id}/tables/${encodeURIComponent(t.database)}/${encodeURIComponent(t.name)}`}>
                          {t.database}.{t.name}
                        </Link>
                        {t.comment && <span className="line-clamp-1 text-soft">{t.comment}</span>}
                      </td>
                      <td>{t.engine}</td>
                      <td className="num">{t.parts ? count(t.rows) : '–'}</td>
                      <td className="num whitespace-nowrap">{t.parts ? bytes(t.compressed_bytes) : '–'}</td>
                      <td className="num">{ratio(t)}</td>
                      <td className="num">{t.parts ? count(t.parts) : '–'}</td>
                      <td className="whitespace-nowrap">{ago(t.modified_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
              {shown.length > 500 && <p className="px-3 py-2 text-soft">Showing the 500 largest. Search to find others.</p>}
            </Panel>
          )
        }
      </Loaded>
    </>
  )
}

type Detail = {
  engine: string
  ddl: string
  comment: string
  sorting_key: string
  partition_key: string
  feeds: string[]
  columns: { name: string; type: string; comment: string; codec: string; compressed_bytes: number; uncompressed_bytes: number; in_sorting_key: boolean; in_partition_key: boolean }[]
  partitions: { name: string; parts: number; rows: number; compressed_bytes: number; modified_at: string }[]
}

export function TablePage({ id }: { id: string }) {
  const { database, table } = useParams() as { database: string; table: string }
  const q = useApi<Detail>(`/clusters/${id}/tables/${encodeURIComponent(database)}/${encodeURIComponent(table)}`)
  return (
    <>
      <p className="mb-1">
        <Link className="link" to={`/clusters/${id}/tables`}>
          All tables
        </Link>
      </p>
      <h2 className="mb-4 text-2xl font-semibold break-all">
        {database}.{table}
      </h2>
      <Loaded query={q} rows={8}>
        {(d) => {
          const size = d.columns.reduce((n, c) => n + c.compressed_bytes, 0)
          return (
            <>
              {d.comment && <p className="mb-4 max-w-[70ch]">{d.comment}</p>}
              <Panel className="mb-9">
                <dl className="grid gap-x-6 gap-y-3 px-4 py-3.5 sm:grid-cols-3">
                  <Fact label="Sorting key" value={d.sorting_key || 'None'} />
                  <Fact label="Partition key" value={d.partition_key || 'None'} />
                  <Fact label="Feeds" value={d.feeds.join(', ') || 'No views'} />
                </dl>
              </Panel>
              <Section title="Columns">
                <Panel>
                  <table className="grid-table">
                    <thead>
                      <tr>
                        <th>Column</th>
                        <th>Type</th>
                        <th>Codec</th>
                        <th className="num">Size</th>
                        <th className="num">Share</th>
                        <th className="num">Compression</th>
                      </tr>
                    </thead>
                    <tbody>
                      {d.columns.map((c) => (
                        <tr key={c.name}>
                          <td>
                            <span className="font-medium">{c.name}</span>
                            {(c.in_sorting_key || c.in_partition_key) && <span className="text-soft"> ({[c.in_sorting_key && 'sorting key', c.in_partition_key && 'partition key'].filter(Boolean).join(', ')})</span>}
                            {c.comment && <span className="block text-soft">{c.comment}</span>}
                          </td>
                          <td>
                            <code className="break-all">{c.type}</code>
                          </td>
                          <td>
                            <code>{c.codec || '–'}</code>
                          </td>
                          <td className="num whitespace-nowrap">{size ? bytes(c.compressed_bytes) : '–'}</td>
                          <td className="num">{size ? `${((c.compressed_bytes / size) * 100).toFixed(1)}%` : '–'}</td>
                          <td className="num">{ratio(c)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </Panel>
              </Section>
              {d.partitions.length > 0 && (
                <Section title="Partitions" about={d.partitions.length === 100 ? 'The 100 that changed last.' : undefined}>
                  <Panel>
                    <table className="grid-table">
                      <thead>
                        <tr>
                          <th>Partition</th>
                          <th className="num">Parts</th>
                          <th className="num">Rows</th>
                          <th className="num">Size</th>
                          <th>Changed</th>
                        </tr>
                      </thead>
                      <tbody>
                        {d.partitions.map((p) => (
                          <tr key={p.name}>
                            <td className="font-medium">{p.name === 'tuple()' ? 'Whole table' : p.name}</td>
                            <td className="num">{count(p.parts)}</td>
                            <td className="num">{count(p.rows)}</td>
                            <td className="num whitespace-nowrap">{bytes(p.compressed_bytes)}</td>
                            <td>{ago(p.modified_at)}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </Panel>
                </Section>
              )}
              <Section title="Definition">
                <CopyBox label="definition" text={d.ddl} />
              </Section>
            </>
          )
        }}
      </Loaded>
    </>
  )
}
