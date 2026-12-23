import { AlertTriangle, Check, OctagonAlert } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { useApi, type Issue } from '../api.ts'
import { ago, duration, when } from '../format.ts'
import { Choice, Empty, Loaded, Page, Panel } from '../ui/index.tsx'

export function subjectPath(i: { subject_kind: string; subject_id: string }) {
  return i.subject_kind === 'cluster' ? `/clusters/${i.subject_id}` : `/sources/${i.subject_id}`
}

export function IssueList({ issues, hideSubject }: { issues: Issue[]; hideSubject?: boolean }) {
  return (
    <Panel>
      <ul>
        {issues.map((i) => {
          const Icon = i.resolved_at ? Check : i.severity === 'crit' ? OctagonAlert : AlertTriangle
          const color = i.resolved_at ? 'text-soft' : i.severity === 'crit' ? 'text-crit' : 'text-warn'
          return (
            <li key={i.id} className="flex flex-wrap gap-x-3 border-b border-line/60 px-4 py-3 last:border-b-0">
              <Icon size={18} className={`mt-0.5 shrink-0 ${color}`} aria-label={i.resolved_at ? 'Resolved' : i.severity === 'crit' ? 'Critical' : 'Warning'} />
              <div className="min-w-0 flex-1 wrap-anywhere">
                <p className="font-semibold">
                  {i.title}
                  {!hideSubject && (
                    <span className="font-normal">
                      {' on '}
                      <Link className="link" to={subjectPath(i)}>
                        {i.subject_name}
                      </Link>
                    </span>
                  )}
                </p>
                <p className="line-clamp-3 break-words" title={i.detail}>
                  {i.detail}
                </p>
                {i.hint && !i.resolved_at && <p className="mt-1 max-w-[80ch] text-soft">{i.hint}</p>}
              </div>
              <p className="w-full shrink-0 pl-[30px] text-sm text-soft sm:w-auto sm:pl-0" title={when(i.opened_at)}>
                {i.resolved_at ? `Lasted ${duration((Date.parse(i.resolved_at) - Date.parse(i.opened_at)) / 1000)}` : `Started ${ago(i.opened_at)}`}
              </p>
            </li>
          )
        })}
      </ul>
    </Panel>
  )
}

export function Issues() {
  const [state, setState] = useState<'open' | 'resolved'>('open')
  const q = useApi<Issue[]>(`/issues?state=${state}`, { every: 15_000 })
  return (
    <Page
      title="Issues"
      about="Checks that are failing on your clusters and sources. An issue closes by itself when its check passes."
      actions={
        <Choice
          label="Which issues"
          value={state}
          onChange={setState}
          options={[
            ['open', 'Open'],
            ['resolved', 'Resolved in 7 days'],
          ]}
        />
      }
    >
      <Loaded query={q}>
        {(issues) =>
          issues.length ? (
            <IssueList issues={issues} />
          ) : (
            <Empty title={state === 'open' ? 'No open issues' : 'Nothing was resolved in the last 7 days'}>{state === 'open' && 'Every check that ran is passing.'}</Empty>
          )
        }
      </Loaded>
    </Page>
  )
}
