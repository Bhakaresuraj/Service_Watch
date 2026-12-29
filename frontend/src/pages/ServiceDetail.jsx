import { Link, useNavigate, useParams } from 'react-router-dom'
import ResponseChart from '../components/ResponseChart.jsx'
import StatusBadge from '../components/StatusBadge.jsx'
import usePolling from '../components/usePolling.js'
import { api } from '../api'
import { formatDateTime, formatDuration, formatMs, timeAgo } from '../utils'
import { useCallback, useState } from 'react'
import MLInsightsPanel from '../components/MLInsightsPanel.jsx'

export default function ServiceDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
    const [anomalyIds, setAnomalyIds] = useState(new Set())

  const loader = useCallback(async () => {
    const [service, checks, incidents] = await Promise.all([
      api(`/services/${id}`),
      api(`/services/${id}/health-checks?limit=50`),
      api(`/services/${id}/incidents`),
    ])
    return { service, checks, incidents }
  }, [id])

  const { data, error, reload } = usePolling(loader, 10)

  if (error && !data) return <div className="alert alert-error">{error}</div>
  if (!data) return <p className="muted">Loading...</p>

  const { service, checks, incidents } = data
  const upChecks = checks.filter((c) => c.status === 'UP').length
  const uptime = checks.length ? ((upChecks / checks.length) * 100).toFixed(1) : '—'

  async function handleToggle() {
    await api(`/services/${id}`, { method: 'PUT', body: { is_enabled: !service.is_enabled } })
    reload()
  }

  async function handleDelete() {
    if (!window.confirm(`Delete "${service.name}"? Its history will be removed.`)) return
    await api(`/services/${id}`, { method: 'DELETE' })
    navigate('/services')
  }

  return (
    <>
      <div className="page-head">
        <div>
          <h1>{service.name}</h1>
          <a href={service.url} target="_blank" rel="noreferrer" className="muted">{service.url}</a>
        </div>
        <div className="head-actions">
          <Link to={`/services/${id}/edit`} className="btn btn-ghost">✏️ Edit</Link>
          <button className="btn btn-ghost" onClick={handleToggle}>{service.is_enabled ? '⏸️ Pause' : '▶️ Resume'}</button>
          <button className="btn btn-danger" onClick={handleDelete}>🗑️ Delete</button>
        </div>
      </div>

      <div className="stat-grid">
        <div className="card stat">
          <div className="stat-title">Status</div>
          <div className="stat-value small-value"><StatusBadge status={service.current_status} paused={!service.is_enabled} /></div>
          <div className="muted">Last checked {timeAgo(service.last_checked_at)}</div>
        </div>
        <div className="card stat">
          <div className="stat-title">Last response</div>
          <div className="stat-value">{formatMs(service.last_response_ms)}</div>
          <div className="muted">HTTP {service.last_status_code ?? '—'}</div>
        </div>
        <div className="card stat">
          <div className="stat-title">Uptime (last {checks.length} checks)</div>
          <div className="stat-value">{uptime}{checks.length ? '%' : ''}</div>
        </div>
        <div className="card stat">
          <div className="stat-title">Settings</div>
          <div className="muted small">
            Every {service.monitoring_interval}s · timeout {service.timeout_seconds}s<br />
            DOWN after {service.failure_threshold} failures<br />
            UP after {service.recovery_threshold} successes
          </div>
        </div>
      </div>

      <div className="card">
        <h2>Response time</h2>
        <ResponseChart checks={checks} anomalyIds={anomalyIds} />
      </div>
      <MLInsightsPanel serviceId={id} onAnomalies={setAnomalyIds} />

      <div className="two-col">
        <div className="card">
          <h2>Recent checks</h2>
          {checks.length === 0 ? (
            <p className="muted">No checks yet. The first check runs within a few seconds.</p>
          ) : (
            <div className="table-wrap scroll">
              <table>
                <thead><tr><th>Time</th><th>Result</th><th>HTTP</th><th>Response</th></tr></thead>
                <tbody>
                  {checks.map((c) => (
                    <tr key={c.id}>
                      <td>{formatDateTime(c.checked_at)}</td>
                      <td><StatusBadge status={c.status} /></td>
                      <td>{c.http_status_code ?? '—'}</td>
                      <td>{c.error_message ? <span className="small bad-text">{c.error_message}</span> : formatMs(c.response_time_ms)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>

        <div className="card">
          <h2>Incidents</h2>
          {incidents.length === 0 ? (
            <p className="muted">No incidents. 🎉</p>
          ) : (
            <ul className="incident-list">
              {incidents.map((i) => (
                <li key={i.id}>
                  <span className={`badge ${i.status === 'OPEN' ? 'badge-down' : 'badge-up'}`}>{i.status}</span>
                  <div>
                    <div>{formatDateTime(i.started_at)}</div>
                    <div className="muted small">Duration: {formatDuration(i.started_at, i.resolved_at)}</div>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </>
  )
}
