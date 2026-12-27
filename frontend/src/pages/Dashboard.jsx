import { useCallback } from 'react'
import { Link } from 'react-router-dom'
import StatusBadge from '../components/StatusBadge.jsx'
import usePolling from '../components/usePolling.js'
import { api } from '../api'
import { formatMs, timeAgo } from '../utils'

export default function Dashboard() {
  // Load the summary and the service list together, refresh every 10 seconds.
  const loader = useCallback(async () => {
    const [stats, services] = await Promise.all([api('/dashboard'), api('/services')])
    return { stats, services }
  }, [])

  const { data, error } = usePolling(loader, 10)

  if (error && !data) return <div className="alert alert-error">{error}</div>
  if (!data) return <p className="muted">Loading dashboard...</p>

  const { stats, services } = data

  const cards = [
    { icon: '🔗', value: stats.total_services, title: 'Total services', hint: 'Monitored endpoints' },
    { icon: '✅', value: stats.up_services, title: 'Healthy', hint: 'Operating normally', cls: 'good' },
    { icon: '📡', value: stats.down_services, title: 'Down', hint: 'Require attention', cls: stats.down_services ? 'bad' : '' },
    { icon: '⚡', value: stats.avg_response_ms ? `${Math.round(stats.avg_response_ms)} ms` : '—', title: 'Avg response', hint: 'Last hour' },
  ]

  return (
    <>
      <div className="page-head">
        <h1>Dashboard</h1>
        <span className="muted">Auto-refreshes every 10 seconds</span>
      </div>

      <div className="stat-grid">
        {cards.map((c) => (
          <div className={`card stat ${c.cls || ''}`} key={c.title}>
            <div className="stat-icon">{c.icon}</div>
            <div className="stat-value">{c.value}</div>
            <div className="stat-title">{c.title}</div>
            <div className="muted">{c.hint}</div>
          </div>
        ))}
      </div>

      {stats.open_incidents > 0 && (
        <div className="alert alert-error">
          🚨 {stats.open_incidents} open incident{stats.open_incidents > 1 ? 's' : ''}. <Link to="/incidents">View incidents</Link>
        </div>
      )}

      <div className="card">
        <div className="page-head">
          <h2>Recent services</h2>
          <Link to="/services" className="btn btn-ghost">View all</Link>
        </div>

        {services.length === 0 ? (
          <p className="muted">
            You are not monitoring anything yet. <Link to="/services/new">Add your first service</Link>.
          </p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr><th>Service</th><th>Status</th><th>Response</th><th>Last checked</th></tr>
              </thead>
              <tbody>
                {services.slice(0, 8).map((s) => (
                  <tr key={s.id}>
                    <td>
                      <Link to={`/services/${s.id}`} className="service-name">{s.name}</Link>
                      <div className="muted small">{s.url}</div>
                    </td>
                    <td><StatusBadge status={s.current_status} paused={!s.is_enabled} /></td>
                    <td>{formatMs(s.last_response_ms)}</td>
                    <td>{timeAgo(s.last_checked_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </>
  )
}
