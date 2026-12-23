import 'uplot/dist/uPlot.min.css'
import { useEffect, useRef, useState } from 'react'
import uPlot from 'uplot'

const clock = (ms: number, long: boolean) =>
  new Date(ms).toLocaleString(undefined, long ? { weekday: 'short', hour: '2-digit', minute: '2-digit', hour12: false } : { hour: '2-digit', minute: '2-digit', hour12: false })

// Round steps in units of 1024, so that byte axes read 256 MB and not 238 MB.
const byteSteps = Array.from({ length: 50 }, (_, i) => 2 ** i)

type Series = { label: string; values: number[]; color?: string }

const css = (name: string) => {
  // Resolve light-dark() through a real element: canvas cannot read variables.
  const probe = document.createElement('span')
  probe.style.color = `var(${name})`
  document.body.append(probe)
  const color = getComputedStyle(probe).color
  probe.remove()
  return color
}

/** One measure over time. The first series is filled; charts that share `sync` move their crosshairs together. */
export function Chart({ title, at, series, format, sync, inBytes }: { title: string; at: string[]; series: Series[]; format: (n: number) => string; sync: string; inBytes?: boolean }) {
  const box = useRef<HTMLDivElement>(null)
  const [hover, setHover] = useState<number | null>(null)
  const [theme, setTheme] = useState(0)
  useEffect(() => {
    const bump = () => setTheme((n) => n + 1)
    const media = matchMedia('(prefers-color-scheme: dark)')
    window.addEventListener('themechange', bump)
    media.addEventListener('change', bump)
    return () => {
      window.removeEventListener('themechange', bump)
      media.removeEventListener('change', bump)
    }
  }, [])

  useEffect(() => {
    const el = box.current
    if (!el) return
    const soft = css('--soft')
    const long = Date.parse(at.at(-1)!) - Date.parse(at[0]!) > 86_400_000 * 1.5
    const line = css('--line')
    const font = '12px "Anek Latin Variable"'
    const plot = new uPlot(
      {
        width: el.clientWidth,
        height: 150,
        legend: { show: false },
        cursor: { sync: { key: sync }, y: false, points: { size: 8 } },
        scales: { y: { range: (_, __, max) => [0, max > 0 ? max * 1.12 : 1] } },
        axes: [
          { stroke: soft, font, grid: { show: false }, ticks: { show: false }, size: 26, space: long ? 90 : 60, values: (_, ticks) => ticks.map((t) => clock(t * 1000, long)) },
          { stroke: soft, font, grid: { stroke: line, width: 1 }, ticks: { show: false }, size: 62, space: 38, ...(inBytes && { incrs: byteSteps }), values: (_, ticks) => ticks.map(format) },
        ],
        series: [
          {},
          ...series.map((s, i) => {
            const stroke = css(s.color ?? '--water')
            return { label: s.label, stroke, width: 2, fill: i === 0 ? stroke.replace('rgb(', 'rgba(').replace(')', ', 0.14)') : undefined, points: { show: false } }
          }),
        ],
        hooks: { setCursor: [(u) => setHover(u.cursor.idx ?? null)] },
      },
      [at.map((t) => Date.parse(t) / 1000), ...series.map((s) => s.values)],
      el,
    )
    const resize = new ResizeObserver(() => plot.setSize({ width: el.clientWidth, height: 150 }))
    resize.observe(el)
    return () => {
      resize.disconnect()
      plot.destroy()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [at, theme])

  const i = hover ?? at.length - 1
  return (
    <figure className="min-w-0 rounded-md border border-line bg-panel px-3 pt-2.5 pb-1.5">
      <figcaption className="mb-1 flex flex-wrap items-baseline justify-between gap-x-3">
        <span className="font-semibold">{title}</span>
        <span className="flex gap-3 text-sm tabular-nums">
          {series.map((s) => (
            <span key={s.label} className="inline-flex items-center gap-1.5">
              {series.length > 1 && <span className="h-0.5 w-3" style={{ background: `var(${s.color ?? '--water'})` }} aria-hidden />}
              {series.length > 1 && <span className="text-soft">{s.label}</span>}
              <span className="font-medium">{format(s.values[i] ?? 0)}</span>
            </span>
          ))}
          <span className="text-soft">{hover === null ? 'latest' : clock(Date.parse(at[i]!), false)}</span>
        </span>
      </figcaption>
      <div ref={box} />
    </figure>
  )
}
