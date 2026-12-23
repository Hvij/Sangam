import { useMutation } from '@tanstack/react-query'
import { Play } from 'lucide-react'
import { useState } from 'react'
import { api, useSession } from '../api.ts'
import { count, millis } from '../format.ts'
import { ErrorNote, Panel } from '../ui/index.tsx'

type Result = { columns: { name: string; type: string }[]; rows: unknown[][]; truncated: boolean; elapsed_ms: number }

const numeric = /^(LowCardinality\(|Nullable\()*(U?Int|Float|Decimal)/

export function Sql({ id }: { id: string }) {
  const { ws } = useSession()
  const key = `sql:${id}`
  const [sql, setSql] = useState(() => sessionStorage.getItem(key) ?? 'SELECT database, name, engine, total_rows\nFROM system.tables\nWHERE total_rows > 0\nORDER BY total_rows DESC\nLIMIT 20')
  const run = useMutation({ mutationFn: () => api<Result>('POST', `/workspaces/${ws.id}/clusters/${id}/sql`, { sql }) })
  return (
    <>
      <label htmlFor="sql" className="mb-1 block font-medium">
        Query
      </label>
      <textarea
        id="sql"
        className="input code min-h-40"
        spellCheck={false}
        value={sql}
        onChange={(e) => {
          setSql(e.target.value)
          sessionStorage.setItem(key, e.target.value)
        }}
        onKeyDown={(e) => {
          if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
            e.preventDefault()
            if (!run.isPending) run.mutate()
          }
        }}
      />
      <div className="mt-2 mb-5 flex flex-wrap items-center gap-3">
        <button className="btn btn-main" disabled={run.isPending || !sql.trim()} onClick={() => run.mutate()}>
          <Play size={15} aria-hidden />
          {run.isPending ? 'Running…' : 'Run'}
        </button>
        <span className="text-soft">Read-only. Stops after 30 seconds or 1,000 rows. Ctrl or ⌘ and Enter also runs it.</span>
        {run.data && (
          <span className="ml-auto text-soft" role="status">
            {run.data.truncated ? `First ${count(run.data.rows.length)} rows` : run.data.rows.length === 1 ? '1 row' : `${count(run.data.rows.length)} rows`} in {millis(run.data.elapsed_ms)}
          </span>
        )}
      </div>
      <ErrorNote error={run.error} />
      {run.data && !run.error && (
        <Panel className="max-h-[70vh] overflow-y-auto">
          <table className="grid-table">
            <thead className="sticky top-0 bg-panel">
              <tr>
                {run.data.columns.map((c, i) => (
                  <th key={i} className={numeric.test(c.type) ? 'num' : ''} title={c.type}>
                    {c.name}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {run.data.rows.map((r, i) => (
                <tr key={i}>
                  {r.map((v, j) => (
                    <td key={j} className={numeric.test(run.data.columns[j]!.type) ? 'num' : 'max-w-[40rem] break-words whitespace-pre-wrap'}>
                      {v === null ? <span className="text-soft">NULL</span> : String(v)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
          {run.data.rows.length === 0 && <p className="px-4 py-3 text-soft">The query returned no rows.</p>}
        </Panel>
      )}
    </>
  )
}
