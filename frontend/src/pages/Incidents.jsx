import { useCallback, useState } from 'react'
import { Link } from 'react-router-dom'
import usePolling from '../components/usePolling.js'
import { api } from '../api'
import { formatDateTime, formatDuration } from '../utils'

const tabs = [
  ['', 'All'],
  ['OPEN', 'Open'],
  ['RESOLVED', 'Resolved'],
]

export default function Incidents() {
  const [status, setStatus] = useState('')

  const loader = useCallback(async () => {
    const query = status ? `?status=${status}` : ''
    const [incidents, notifications] = await Promise.all([
      api(`/incidents${query}`),
      api('/notifications'),
    ])
    return { incidents, notifications }
  }, [status])

  const { data, error } = usePolling(loader, 10)

  if (error && !data) return <div className="alert alert-error">{error}</div>
  if (!data) return <p className="muted">Loading...</p>

  const { incidents, notifications } = data

  return (
    <>
      <div className="page-head">
        <h1>Incidents &amp; Alerts</h1>
      </div>

      <div className="card">
        <div className="tabs">
          {tabs.map(([value, label]) => (
            <button key={label} className={status === value ? 'tab active' : 'tab'} onClick={() => setStatus(value)}>
              {label}
            </button>
          ))}
        </div>

        {incidents.length === 0 ? (
          <p className="muted">No incidents found.</p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead><tr><th>Service</th><th>Status</th><th>Started</th><th>Resolved</th><th>Duration</th></tr></thead>
              <tbody>
                {incidents.map((i) => (
                  <tr key={i.id}>
                    <td>
                      <Link to={`/services/${i.service_id}`} className="service-name">{i.service_name}</Link>
                      <div className="muted small">{i.description}</div>
                    </td>
                    <td><span className={`badge ${i.status === 'OPEN' ? 'badge-down' : 'badge-up'}`}>{i.status}</span></td>
                    <td>{formatDateTime(i.started_at)}</td>
                    <td>{formatDateTime(i.resolved_at)}</td>
                    <td>{formatDuration(i.started_at, i.resolved_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <div className="card">
        <h2>Email alert history</h2>
        {notifications.length === 0 ? (
          <p className="muted">No alerts have been created yet.</p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead><tr><th>Service</th><th>Type</th><th>Delivery</th><th>Created</th></tr></thead>
              <tbody>
                {notifications.map((n) => (
                  <tr key={n.id}>
                    <td>{n.service_name}</td>
                    <td><span className={`badge ${n.type === 'DOWN' ? 'badge-down' : 'badge-up'}`}>{n.type}</span></td>
                    <td>
                      {n.status === 'SENT' && <span className="good-text">Sent</span>}
                      {n.status === 'PENDING' && <span className="muted">Pending{n.retry_count > 0 ? ` (retry ${n.retry_count})` : ''}</span>}
                      {n.status === 'FAILED' && <span className="bad-text" title={n.error_message || ''}>Failed</span>}
                    </td>
                    <td>{formatDateTime(n.created_at)}</td>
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
