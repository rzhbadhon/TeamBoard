import type { BadgeTone } from './Badge'

/** Rounded progress bar drawn with divs so it inherits the token colours. */
export function MiniProgress({
  value,
  max,
  tone = 'green',
  label,
}: {
  value: number
  max: number
  tone?: BadgeTone
  label: string
}) {
  const pct = max > 0 ? Math.round((value / max) * 100) : 0
  return (
    <div
      className={`mini-progress mini-progress-${tone}`}
      role="img"
      aria-label={`${label}: ${pct}%`}
    >
      <span className="mini-progress-fill" style={{ width: `${pct}%` }} />
    </div>
  )
}

/** Small bar chart in plain SVG: no chart library. */
export function MiniBars({
  values,
  tone = 'blue',
  label,
}: {
  values: number[]
  tone?: BadgeTone
  label: string
}) {
  const max = Math.max(1, ...values)
  const width = 12
  const gap = 6
  const height = 36
  return (
    <svg
      className={`mini-bars mini-bars-${tone}`}
      width={values.length * (width + gap) - gap}
      height={height}
      viewBox={`0 0 ${values.length * (width + gap) - gap} ${height}`}
      role="img"
      aria-label={label}
    >
      {values.map((value, index) => {
        const h = Math.max(3, Math.round((value / max) * height))
        return (
          <rect
            key={index}
            x={index * (width + gap)}
            y={height - h}
            width={width}
            height={h}
            rx={4}
            className={value > 0 ? 'mini-bars-bar' : 'mini-bars-bar mini-bars-empty'}
          />
        )
      })}
    </svg>
  )
}

export interface StackedRow {
  key: string
  label: string
  done: number
  inProgress: number
  blocked: number
}

/**
 * Weekly progress: one row per team with a light grey full-width track and a
 * stacked green / blue / amber bar. Drawn in SVG to keep the bundle small.
 */
export function StackedBarChart({ rows, label }: { rows: StackedRow[]; label: string }) {
  const total = Math.max(
    1,
    ...rows.map((row) => row.done + row.inProgress + row.blocked),
  )
  const rowHeight = 48
  const barHeight = 18
  const height = rows.length * rowHeight
  return (
    <div className="stacked-chart" role="img" aria-label={label}>
      {rows.map((row) => {
        const sum = row.done + row.inProgress + row.blocked
        const donePct = (row.done / total) * 100
        const doingPct = (row.inProgress / total) * 100
        const blockedPct = (row.blocked / total) * 100
        return (
          <div className="stacked-row" key={row.key} style={{ height: `${rowHeight}px` }}>
            <span className="stacked-label">{row.label}</span>
            <div className="stacked-track" style={{ height: `${barHeight}px` }}>
              {sum === 0 ? (
                <span className="stacked-empty" />
              ) : (
                <svg width="100%" height={barHeight} preserveAspectRatio="none" aria-hidden="true">
                  <rect x="0" y="0" width={`${donePct}%`} height={barHeight} rx={6} className="stacked-done" />
                  <rect
                    x={`${donePct}%`}
                    y="0"
                    width={`${doingPct}%`}
                    height={barHeight}
                    rx={6}
                    className="stacked-doing"
                  />
                  <rect
                    x={`${donePct + doingPct}%`}
                    y="0"
                    width={`${blockedPct}%`}
                    height={barHeight}
                    rx={6}
                    className="stacked-blocked"
                  />
                </svg>
              )}
            </div>
            <span className="stacked-total">{sum}</span>
          </div>
        )
      })}
      <span className="visually-hidden">{`${height}px stacked chart`}</span>
    </div>
  )
}
