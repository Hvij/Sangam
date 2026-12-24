import { AlertTriangle, Check as Tick, CircleDashed, Copy, OctagonAlert, X } from 'lucide-react'
import { useEffect, useId, useRef, useState, type ComponentProps, type ReactNode } from 'react'
import type { UseQueryResult } from '@tanstack/react-query'
import type { Status } from '../api.ts'

const statusLook = {
  healthy: { icon: Tick, text: 'Healthy', color: 'text-water' },
  warning: { icon: AlertTriangle, text: 'Warning', color: 'text-warn' },
  critical: { icon: OctagonAlert, text: 'Critical', color: 'text-crit' },
  unknown: { icon: CircleDashed, text: 'Unknown', color: 'text-soft' },
}

export function StatusLabel({ status, checked = true }: { status: Status; checked?: boolean }) {
  const { icon: Icon, text, color } = statusLook[status]
  return (
    <span className={`inline-flex items-center gap-1.5 font-medium whitespace-nowrap ${color}`}>
      <Icon size={16} aria-hidden />
      {checked ? text : 'Checking…'}
    </span>
  )
}

/** A river gauge: the staff fills to the health score. */
export function Level({ score, status, size = 'sm' }: { score: number; status: Status; size?: 'sm' | 'lg' }) {
  const h = size === 'lg' ? 64 : 30
  const w = size === 'lg' ? 20 : 11
  const color = { healthy: 'var(--water)', warning: 'var(--warn)', critical: 'var(--crit)', unknown: 'var(--soft)' }[status]
  const fill = ((h - 2) * score) / 100
  return (
    <span className="inline-flex items-center gap-2" role="img" aria-label={status === 'unknown' ? 'No score yet' : `Health score ${score} of 100`}>
      <svg width={w} height={h} aria-hidden className="shrink-0">
        <rect x="0.5" y="0.5" width={w - 1} height={h - 1} rx="2" fill="var(--sunk)" stroke="var(--line)" />
        <rect x="1" y={h - 1 - fill} width={w - 2} height={fill} rx="1.5" fill={color} />
        {[0.25, 0.5, 0.75].map((t) => (
          <line key={t} x1={w / 2} x2={w - 1} y1={h * t} y2={h * t} stroke="var(--panel)" strokeWidth="1" />
        ))}
      </svg>
      <span className={`font-semibold tabular-nums ${size === 'lg' ? 'text-5xl leading-none' : 'w-7 text-lg leading-none'}`}>{status === 'unknown' ? '–' : score}</span>
    </span>
  )
}

export function Page({ title, about, actions, children }: { title: ReactNode; about?: ReactNode; actions?: ReactNode; children: ReactNode }) {
  return (
    <div className="mx-auto max-w-[1280px] px-4 pt-6 pb-16 sm:px-8">
      <header className="mb-6 flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
        <div>
          <h1 className="text-[28px] leading-tight font-semibold">{title}</h1>
          {about && <p className="mt-1 max-w-[65ch] text-soft">{about}</p>}
        </div>
        {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
      </header>
      {children}
    </div>
  )
}

export function Section({ title, about, actions, children }: { title: string; about?: ReactNode; actions?: ReactNode; children: ReactNode }) {
  return (
    <section className="mb-9">
      <div className="mb-2.5 flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 className="text-lg font-semibold">{title}</h2>
          {about && <p className="max-w-[70ch] text-soft">{about}</p>}
        </div>
        {actions && <div className="flex gap-2">{actions}</div>}
      </div>
      {children}
    </section>
  )
}

export function Panel({ className = '', ...rest }: ComponentProps<'div'>) {
  return <div className={`overflow-x-auto rounded-md border border-line bg-panel ${className}`} {...rest} />
}

export function Empty({ title, children, action }: { title: string; children?: ReactNode; action?: ReactNode }) {
  return (
    <Panel className="px-6 py-10">
      <p className="text-lg font-semibold">{title}</p>
      {children && <div className="mt-1 max-w-[60ch] text-soft">{children}</div>}
      {action && <div className="mt-4">{action}</div>}
    </Panel>
  )
}

export function ErrorNote({ error, retry }: { error: unknown; retry?: () => void }) {
  if (!error) return null
  return (
    <div role="alert" className="flex items-start gap-2 rounded-md bg-crit-wash px-3 py-2.5">
      <OctagonAlert size={18} className="mt-px shrink-0 text-crit" aria-hidden />
      <p className="min-w-0 flex-1 break-words">{error instanceof Error ? error.message : String(error)}</p>
      {retry && (
        <button className="link" onClick={retry}>
          Try again
        </button>
      )}
    </div>
  )
}

/** Shows loading and error states, then the data. */
export function Loaded<T>({ query, children, rows = 4 }: { query: UseQueryResult<T>; children: (data: T) => ReactNode; rows?: number }) {
  if (query.data !== undefined) {
    return (
      <>
        {query.error && (
          <div className="mb-3">
            <ErrorNote error={new Error('This may be out of date. ' + query.error.message)} retry={() => query.refetch()} />
          </div>
        )}
        {children(query.data)}
      </>
    )
  }
  if (query.error) return <ErrorNote error={query.error} retry={() => query.refetch()} />
  return (
    <Panel className="space-y-3 p-4" aria-busy="true" aria-label="Loading">
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className="h-4 rounded bg-sunk" style={{ width: `${90 - i * 13}%` }} />
      ))}
    </Panel>
  )
}

export function Dialog({ title, onClose, children, wide }: { title: string; onClose: () => void; children: ReactNode; wide?: boolean }) {
  const ref = useRef<HTMLDialogElement>(null)
  const id = useId()
  useEffect(() => {
    const d = ref.current
    if (d && !d.open) d.showModal()
    return () => d?.close()
  }, [])
  return (
    <dialog ref={ref} aria-labelledby={id} onClose={(e) => e.target === ref.current && onClose()} className={wide ? '!w-[min(60rem,calc(100vw-2rem))]' : ''}>
      <div className="flex items-start justify-between gap-4 px-5 pt-4">
        <h2 id={id} className="text-xl font-semibold">
          {title}
        </h2>
        <button className="-mr-1 rounded p-1 text-soft hover:text-ink" onClick={() => ref.current?.close()} aria-label="Close">
          <X size={20} />
        </button>
      </div>
      <div className="px-5 pt-3 pb-5">{children}</div>
    </dialog>
  )
}

/** Asks before doing something that cannot be undone. */
export function Confirm({ title, children, verb, run, onClose }: { title: string; children: ReactNode; verb: string; run: () => Promise<unknown>; onClose: () => void }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<unknown>(null)
  return (
    <Dialog title={title} onClose={onClose}>
      <div className="mb-4">{children}</div>
      <ErrorNote error={error} />
      <div className="mt-4 flex justify-end gap-2">
        <button className="btn" onClick={onClose}>
          Cancel
        </button>
        <button
          className="btn btn-danger"
          disabled={busy}
          onClick={async () => {
            setBusy(true)
            try {
              await run()
              onClose()
            } catch (e) {
              setError(e)
              setBusy(false)
            }
          }}
        >
          {busy ? 'Working…' : verb}
        </button>
      </div>
    </Dialog>
  )
}

export function Field({ label, help, children }: { label: string; help?: ReactNode; children: ReactNode }) {
  return (
    <label className="block">
      <span className="mb-1 block font-medium">{label}</span>
      {children}
      {help && <span className="mt-1 block text-sm text-soft">{help}</span>}
    </label>
  )
}

export function CheckField({ label, help, ...rest }: { label: string; help?: ReactNode } & ComponentProps<'input'>) {
  return (
    <label className="flex items-start gap-2">
      <input type="checkbox" className="mt-1 size-4 accent-[var(--water)]" {...rest} />
      <span>
        <span className="font-medium">{label}</span>
        {help && <span className="block text-sm text-soft">{help}</span>}
      </span>
    </label>
  )
}

export function CopyBox({ text, label }: { text: string; label: string }) {
  const [copied, setCopied] = useState(false)
  return (
    <div className="flex items-start gap-2 rounded bg-sunk p-2.5">
      <pre className="min-w-0 flex-1 overflow-x-auto whitespace-pre-wrap break-all">{text}</pre>
      <button
        className="btn px-2 py-1"
        aria-label={`Copy ${label}`}
        onClick={async () => {
          await navigator.clipboard.writeText(text)
          setCopied(true)
          setTimeout(() => setCopied(false), 1500)
        }}
      >
        {copied ? <Tick size={15} /> : <Copy size={15} />}
        {copied ? 'Copied' : 'Copy'}
      </button>
    </div>
  )
}

export function Choice<T extends string | number>({ label, value, options, onChange }: { label: string; value: T; options: [T, string][]; onChange: (v: T) => void }) {
  return (
    <div role="radiogroup" aria-label={label} className="inline-flex rounded border border-line bg-panel p-0.5">
      {options.map(([v, text]) => (
        <button key={v} role="radio" aria-checked={v === value} onClick={() => onChange(v)} className={`rounded-sm px-2.5 py-1 ${v === value ? 'bg-sunk font-medium' : 'text-soft hover:text-ink'}`}>
          {text}
        </button>
      ))}
    </div>
  )
}
