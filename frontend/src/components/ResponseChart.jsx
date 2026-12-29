// A simple line chart drawn with plain SVG (no chart library needed).
// `checks` is a list of health checks, newest first (as the API returns).
export default function ResponseChart({ checks, anomalyIds = new Set()}) {
  // Oldest -> newest, only checks that have a response time.
  const points = [...checks].reverse().filter((c) => c.response_time_ms !== null)

  if (points.length < 2) {
    return <p className="muted">Not enough data yet. Results appear after a few checks.</p>
  }

  const width = 700
  const height = 180
  const pad = 30

  const max = Math.max(...points.map((p) => p.response_time_ms), 1)
  const stepX = (width - pad * 2) / (points.length - 1)

  const coords = points.map((p, i) => {
    const x = pad + i * stepX
    const y = height - pad - (p.response_time_ms / max) * (height - pad * 2)
    return [x, y, p]
  })

  const line = coords.map(([x, y]) => `${x},${y}`).join(' ')

  return (
    <svg viewBox={`0 0 ${width} ${height}`} className="chart" role="img" aria-label="Response time chart">
      {/* horizontal base line and top line */}
      <line x1={pad} y1={height - pad} x2={width - pad} y2={height - pad} className="chart-axis" />
      <line x1={pad} y1={pad} x2={width - pad} y2={pad} className="chart-axis" />
      <text x={4} y={pad + 4} className="chart-label">{Math.round(max)} ms</text>
      <text x={4} y={height - pad + 4} className="chart-label">0</text>

      <polyline points={line} className="chart-line" />

      {coords.map(([x, y, p]) => {
        const isAnomaly = anomalyIds.has(p.id)
        const cls = isAnomaly ? 'dot-anomaly' : (p.status === 'UP' ? 'dot-up' : 'dot-down')
        return (
          <circle key={p.id} cx={x} cy={y} r={isAnomaly ? '5.5' : '3.5'} className={cls}>
            <title>
              {`${new Date(p.checked_at).toLocaleTimeString()} - ${p.status} - ${p.response_time_ms} ms${isAnomaly ? ' (ANOMALY)' : ''}`}
            </title>
          </circle>
        )
      })}
    </svg>
  )
}
