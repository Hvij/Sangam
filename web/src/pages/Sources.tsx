import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router'
import { api, useAction, useApi, useSession, type Check, type Item, type Overview, type Status } from '../api.ts'
import { CheckList, HealthView } from '../ui/Health.tsx'
import { CheckField, Confirm, Dialog, Empty, ErrorNote, Field, Level, Loaded, Page, Panel, Section, StatusLabel } from '../ui/index.tsx'
import { kindName } from './Overview.tsx'

type FieldSpec = { key: string; label: string; type: 'text' | 'number' | 'select' | 'checkbox'; options?: string[]; default?: string; placeholder?: string; help?: string; required?: boolean; secret?: boolean }
type SourceType = { kind: string; label: string; description: string; fields: FieldSpec[] }
type Source = { id: string; name: string; kind: string; config: Record<string, string> }

export function SourcesPage() {
  const { can } = useSession()
  const [params, setParams] = useSearchParams()
  const q = useApi<Overview>('/overview', { every: 10_000 })
  const add = () => setParams({ add: '' })
  return (
    <Page
      title="Sources"
      about="Everything that feeds ClickHouse, and how healthy it is."
      actions={
        can('editor') && (
          <button className="btn btn-main" onClick={add}>
            Add source
          </button>
        )
      }
    >
      <Loaded query={q}>
        {(o) => (
          <>
            <Section title="Outside sources" about="Kafka clusters, buckets and databases that Sangam checks directly.">
              {o.sources.length ? (
                <ItemTable items={o.sources} />
              ) : (
                <Empty title="No sources yet" action={can('editor') && <button className="btn" onClick={add}>Add source</button>}>
                  Add the systems your data comes from. Sangam watches consumer lag, missing files, stalled replication and more, and opens an issue when something is wrong.
                </Empty>
              )}
            </Section>
            <Section title="Pipelines inside ClickHouse" about="Tables with an engine that loads data by itself. Sangam finds them on every cluster.">
              {o.pipelines.length ? <ItemTable items={o.pipelines} cluster /> : <Panel className="px-4 py-4 text-soft">None found. Kafka, S3Queue, AzureQueue, RabbitMQ, NATS and FileLog tables appear here within a minute.</Panel>}
            </Section>
          </>
        )}
      </Loaded>
      {params.has('add') && <SourceDialog onClose={() => setParams({})} />}
    </Page>
  )
}

const rank: Record<Status, number> = { critical: 0, warning: 1, unknown: 2, healthy: 3 }

function ItemTable({ items, cluster }: { items: Item[]; cluster?: boolean }) {
  return (
    <Panel>
      <table className="grid-table middle">
        <thead>
          <tr>
            <th className="w-24">Health</th>
            <th>Name</th>
            <th>Type</th>
            {cluster && <th>Cluster</th>}
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {[...items]
            .sort((a, b) => rank[a.status] - rank[b.status] || a.name.localeCompare(b.name))
            .map((i) => (
              <tr key={i.id}>
                <td>
                  <Level score={i.score} status={i.status} />
                </td>
                <td>
                  <Link className="link font-medium" to={`/sources/${i.id}`}>
                    {i.name}
                  </Link>
                </td>
                <td>{kindName[i.kind] ?? i.kind}</td>
                {cluster && <td>{i.cluster}</td>}
                <td>
                  <StatusLabel status={i.status} checked={i.checked} />
                  {i.failing_checks > 0 && <span className="ml-2 text-soft">{i.failing_checks === 1 ? '1 check failing' : `${i.failing_checks} checks failing`}</span>}
                </td>
              </tr>
            ))}
        </tbody>
      </table>
    </Panel>
  )
}

export function SubjectPage() {
  const id = useParams().id!
  const { can } = useSession()
  const navigate = useNavigate()
  const overview = useApi<Overview>('/overview')
  const sources = useApi<Source[]>('/sources')
  const [dialog, setDialog] = useState<'edit' | 'remove' | null>(null)
  const remove = useAction('DELETE', `/sources/${id}`)
  const source = sources.data?.find((s) => s.id === id)
  const pipeline = overview.data?.pipelines.find((p) => p.id === id)
  return (
    <Page
      title={source?.name ?? pipeline?.name ?? 'Source'}
      about={
        source ? (
          (kindName[source.kind] ?? source.kind)
        ) : (
          pipeline && (
            <>
              {pipeline.kind} table on{' '}
              <Link className="link" to={`/clusters/${pipeline.cluster_id}`}>
                {pipeline.cluster}
              </Link>
            </>
          )
        )
      }
      actions={
        source &&
        can('editor') && (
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
      <HealthView id={id} />
      {dialog === 'edit' && source && <SourceDialog source={source} onClose={() => setDialog(null)} />}
      {dialog === 'remove' && source && (
        <Confirm
          title={`Remove ${source.name}?`}
          verb="Remove source"
          onClose={() => setDialog(null)}
          run={async () => {
            await remove.mutateAsync()
            navigate('/sources')
          }}
        >
          Sangam stops watching it and deletes its health history and issues. The system itself is not touched.
        </Confirm>
      )}
    </Page>
  )
}

function SourceDialog({ source, onClose }: { source?: Source; onClose: () => void }) {
  const types = useApi<SourceType[]>('/source-types')
  const [kind, setKind] = useState(source?.kind ?? '')
  const type = types.data?.find((t) => t.kind === kind)
  return (
    <Dialog title={source ? `Edit ${source.name}` : type ? `Add ${type.label}` : 'Add source'} onClose={onClose}>
      {!type ? (
        <Loaded query={types}>
          {(list) => (
            <ul className="space-y-2">
              {list.map((t) => (
                <li key={t.kind}>
                  <button className="w-full rounded-md border border-line px-4 py-3 text-left hover:border-water" onClick={() => setKind(t.kind)}>
                    <span className="block text-lg font-semibold">{t.label}</span>
                    <span className="text-soft">{t.description}</span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </Loaded>
      ) : (
        <SourceForm type={type} source={source} onDone={onClose} />
      )}
    </Dialog>
  )
}

function SourceForm({ type, source, onDone }: { type: SourceType; source?: Source; onDone: () => void }) {
  const { ws } = useSession()
  const navigate = useNavigate()
  const save = useAction<object, { id: string }>(source ? 'PUT' : 'POST', source ? `/sources/${source.id}` : '/sources')
  const test = useMutation({
    mutationFn: (body: object) => api<{ status: Status; score: number; checks: Check[] }>('POST', `/workspaces/${ws.id}/sources/test`, { ...body, id: source?.id ?? '' }),
  })
  const read = (form: HTMLFormElement) => {
    const data = new FormData(form)
    const config: Record<string, string> = {}
    for (const f of type.fields) {
      const v = f.type === 'checkbox' ? String(data.has(f.key)) : String(data.get(f.key) ?? '')
      if (f.secret && source && v === '') continue // keep the stored secret
      config[f.key] = v
    }
    return { name: String(data.get('source-name')), kind: type.kind, config }
  }
  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const out = await save.mutateAsync(read(e.currentTarget)).catch(() => null)
    if (!out) return
    onDone()
    if (!source) navigate(`/sources/${out.id}`)
  }
  return (
    <form onSubmit={submit} className="space-y-3.5" autoComplete="off">
      <Field label="Name">
        <input className="input" name="source-name" required maxLength={100} defaultValue={source?.name} autoFocus />
      </Field>
      {type.fields.map((f) => {
        const value = source ? (source.config[f.key] ?? '') : (f.default ?? '')
        if (f.type === 'checkbox') return <CheckField key={f.key} label={f.label} help={f.help} name={f.key} defaultChecked={value === 'true'} />
        return (
          <Field key={f.key} label={f.label} help={f.help}>
            {f.type === 'select' ? (
              <select className="input" name={f.key} defaultValue={value}>
                {f.options!.map((o) => (
                  <option key={o}>{o}</option>
                ))}
              </select>
            ) : (
              <input
                className="input"
                name={f.key}
                type={f.secret ? 'password' : f.type}
                min={f.type === 'number' ? 0 : undefined}
                required={f.required}
                defaultValue={f.secret ? '' : value}
                placeholder={f.secret && source ? 'Unchanged' : f.placeholder}
                autoComplete={f.secret ? 'new-password' : 'off'}
              />
            )}
          </Field>
        )
      })}
      <ErrorNote error={save.error ?? test.error} />
      {test.data && (
        <Panel>
          <CheckList checks={test.data.checks} />
        </Panel>
      )}
      <div className="flex justify-end gap-2 pt-1">
        <button type="button" className="btn" disabled={test.isPending} onClick={(e) => e.currentTarget.form!.reportValidity() && test.mutate(read(e.currentTarget.form!))}>
          {test.isPending ? 'Testing…' : 'Test connection'}
        </button>
        <button className="btn btn-main" disabled={save.isPending}>
          {save.isPending ? 'Saving…' : source ? 'Save changes' : 'Add source'}
        </button>
      </div>
    </form>
  )
}
