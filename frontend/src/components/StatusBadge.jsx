// Small coloured pill: UP -> Healthy, DOWN -> Down, UNKNOWN -> Pending
const labels = { UP: 'Healthy', DOWN: 'Down', UNKNOWN: 'Pending' }

export default function StatusBadge({ status, paused }) {
  if (paused) return <span className="badge badge-paused">Paused</span>

  return (
    <span className={`badge badge-${status.toLowerCase()}`}>
      <span className="dot" /> {labels[status] || status}
    </span>
  )
}
