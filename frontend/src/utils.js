// Small helper functions used by several pages.

export function formatDateTime(value) {
  if (!value) return '—'
  return new Date(value).toLocaleString()
}

// "5 minutes ago"
export function timeAgo(value) {
  if (!value) return 'Never'
  const seconds = Math.max(0, Math.floor((Date.now() - new Date(value)) / 1000))
  if (seconds < 10) return 'just now'
  if (seconds < 60) return `${seconds}s ago`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`
  if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ago`
  return `${Math.floor(seconds / 86400)}d ago`
}

// Length of an incident: "2h 5m", "45s"
export function formatDuration(start, end) {
  const seconds = Math.max(0, Math.floor(((end ? new Date(end) : new Date()) - new Date(start)) / 1000))
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = seconds % 60
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m ${s}s`
  return `${s}s`
}

export function formatMs(ms) {
  if (ms === null || ms === undefined) return '—'
  return `${Math.round(ms)} ms`
}
