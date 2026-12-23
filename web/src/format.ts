const compact = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 })
const plain = new Intl.NumberFormat('en', { maximumFractionDigits: 2 })

export function count(n: number) {
  return Math.abs(n) >= 10_000 ? compact.format(n) : plain.format(n)
}

export function bytes(n: number) {
  const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  let i = 0
  while (Math.abs(n) >= 1024 && i < units.length - 1) {
    n /= 1024
    i++
  }
  return `${n >= 100 || i === 0 ? Math.round(n) : n.toFixed(1)} ${units[i]}`
}

export function millis(ms: number) {
  if (ms < 1) return '<1 ms'
  if (ms < 1000) return `${Math.round(ms)} ms`
  return duration(ms / 1000)
}

export function duration(s: number) {
  if (s < 60) return `${s < 10 ? s.toFixed(1) : Math.floor(s)} s`
  if (s < 3600) return s < 600 && s % 60 >= 1 ? `${Math.floor(s / 60)} min ${Math.floor(s % 60)} s` : `${Math.floor(s / 60)} min`
  if (s < 86400) return `${Math.floor(s / 3600)} h ${Math.floor((s % 3600) / 60)} min`
  return s < 172800 ? '1 day' : `${Math.floor(s / 86400)} days`
}

/** "5 minutes ago". Dates before 2000 are how ClickHouse says "never". */
export function ago(iso: string | null, now = Date.now()) {
  if (!iso) return 'never'
  const at = Date.parse(iso)
  if (at < 946_684_800_000) return 'never'
  const s = Math.round((now - at) / 1000)
  if (Math.abs(s) < 45) return 'just now'
  const [value, unit] = Math.abs(s) < 3600 ? ([s / 60, 'minute'] as const) : Math.abs(s) < 86400 ? ([s / 3600, 'hour'] as const) : ([s / 86400, 'day'] as const)
  return new Intl.RelativeTimeFormat('en').format(-Math.round(value), unit)
}

export function when(iso: string) {
  return new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
}
