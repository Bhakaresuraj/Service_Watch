import { useCallback, useState } from 'react'
import { Link } from 'react-router-dom'
import StatusBadge from '../components/StatusBadge.jsx'
import usePolling from '../components/usePolling.js'
import { api } from '../api'
import { formatMs, timeAgo } from '../utils'

export default function Services() {
  const loader = useCallback(() => api('/services'), [])
  const { data: services, error, reload } = usePolling(loader, 10)

  const [search, setSearch] = useState('')
  const [filter, setFilter] = useState('ALL')
  const [actionError, setActionError] = useState('')

  if (error && !services) return <div className="alert alert-error">{error}</div>
  if (!services) return <p className="muted">Loading services...</p>

  const visible = services.filter((s) => {
    const text = `${s.name} ${s.url}`.toLowerCase()
    const matchesSearch = text.includes(search.toLowerCase())
    const matchesFilter = filter === 'ALL' || s.current_status === filter
    return matchesSearch && matchesFilter
  })

  async function handleDelete(service) {
    if (!window.confirm(`Delete "${service.name}"? Its history will be removed.`)) return
    try {
      await api(`/services/${service.id}`, { method: 'DELETE' })
      reload()
    } catch (err) {
      setActionError(err.message)
    }
  }

  async function handleToggle(service) {
    try {
      await api(`/services/${service.id}`, { method: 'PUT', body: { is_enabled: !service.is_enabled } })
      reload()
    } catch (err) {
      setActionError(err.message)
    }
  }

  return (
    <>
      <div className="page-head">
        <h1>All Services</h1>
        <Link to="/services/new" className="btn">+ Add service</Link>
      </div>

      {actionError && <div className="alert alert-error">{actionError}</div>}

      <div className="card">
        <div className="toolbar">
          <input placeholder="Search services..." value={search} onChange={(e) => setSearch(e.target.value)} />
          <select value={filter} onChange={(e) => setFilter(e.target.value)}>
            <option value="ALL">All status</option>
            <option value="UP">Healthy</option>
            <option value="DOWN">Down</option>
            <option value="UNKNOWN">Pending</option>
          </select>
        </div>

        {visible.length === 0 ? (
          <p className="muted">No services found.</p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Service</th><th>Status</th><th>Response</th><th>Interval</th><th>Last checked</th><th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {visible.map((s) => (
                  <tr key={s.id}>
                    <td>
                      <Link to={`/services/${s.id}`} className="service-name">{s.name}</Link>
                      <div className="muted small">{s.url}</div>
                    </td>
                    <td><StatusBadge status={s.current_status} paused={!s.is_enabled} /></td>
                    <td>{formatMs(s.last_response_ms)}</td>
                    <td>{s.monitoring_interval}s</td>
                    <td>{timeAgo(s.last_checked_at)}</td>
                    <td className="actions">
                      <Link to={`/services/${s.id}/edit`} className="icon-btn" title="Edit">✏️</Link>
                      <button className="icon-btn" title={s.is_enabled ? 'Pause' : 'Resume'} onClick={() => handleToggle(s)}>
                        {s.is_enabled ? '⏸️' : '▶️'}
                      </button>
                      <button className="icon-btn" title="Delete" onClick={() => handleDelete(s)}>🗑️</button>
                    </td>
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
