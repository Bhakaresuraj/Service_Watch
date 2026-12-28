import { useEffect, useState } from 'react'
import { api } from '../api'
import { formatDateTime } from '../utils'

const RISK_STYLE = {
  LOW: { badge: 'badge-up', card: 'good', label: 'Low Risk' },
  MEDIUM: { badge: 'badge-warn', card: 'warn', label: 'Medium Risk' },
  HIGH: { badge: 'badge-down', card: 'bad', label: 'High Risk' },
}

const TREND_LABEL = {
  IMPROVING: 'Improving',
  STABLE: 'Stable',
  DEGRADING: 'Degrading',
  UNKNOWN: '—',
}

export default function MLInsightsPanel({ serviceId, onAnomalies }) {
  const [insights, setInsights] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  async function load() {
    setError('')
    try {
      const data = await api(`/services/${serviceId}/ml-insights?limit=100`)
      setInsights(data)
      if (onAnomalies) {
        onAnomalies(new Set((data.anomalies || []).map((a) => a.health_check_id)))
      }
    } catch (err) {
      setError(err.message)
      if (onAnomalies) onAnomalies(new Set())
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
    const id = setInterval(load, 30000) // refresh every 30s
    return () => clearInterval(id)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [serviceId])

  if (loading && !insights) {
    return (
      <div className="card">
        <h2>ML Insights & Anomaly Detection</h2>
        <p className="muted">Running ML analysis...</p>
      </div>
    )
  }

  if (error) {
    return (
      <div className="card">
        <div className="page-head">
          <h2>ML Insights & Anomaly Detection</h2>
          <button className="btn btn-ghost" onClick={load}>Retry</button>
        </div>
        <div className="alert alert-error">{error}</div>
      </div>
    )
  }

  if (!insights || insights.status === 'INSUFFICIENT_DATA') {
    return (
      <div className="card">
        <h2>ML Insights & Anomaly Detection</h2>
        <p className="muted">
          Collecting baseline data ({insights?.sample_count ?? 0}/15 checks).
          Keep the worker running — anomaly detection & outage prediction activate automatically.
        </p>
      </div>
    )
  }

  const risk = RISK_STYLE[insights.risk_level] || RISK_STYLE.LOW
  const pct = Math.round(insights.failure_probability * 100)

  return (
    <div className="card">
      <div className="page-head">
        <div>
          <h2>ML Insights & Anomaly Detection</h2>
          <span className="muted small">
            Analyzed {insights.sample_count} checks · Model: {insights.model_version}
          </span>
        </div>
        <button className="btn btn-ghost" onClick={load}>Refresh</button>
      </div>

      <div className="stat-grid">
        <div className={`card stat ${risk.card}`}>
          <div className="stat-title">Outage Risk (Next Window)</div>
          <div className="stat-value">{pct}%</div>
          <span className={`badge ${risk.badge}`}>{risk.label}</span>
        </div>

        <div className={`card stat ${insights.anomaly_count > 0 ? 'warn' : ''}`}>
          <div className="stat-title">Anomalies Detected</div>
          <div className="stat-value">{insights.anomaly_count}</div>
          <div className="muted small">IsolationForest outliers</div>
        </div>

        <div className="card stat">
          <div className="stat-title">Predicted Next Latency</div>
          <div className="stat-value">
            {insights.predicted_next_ms != null ? `${Math.round(insights.predicted_next_ms)} ms` : '—'}
          </div>
          <div className="muted small">
            Baseline avg: {insights.baseline_avg_ms != null ? `${Math.round(insights.baseline_avg_ms)} ms` : '—'}
          </div>
        </div>

        <div className={`card stat ${insights.latency_trend === 'DEGRADING' ? 'bad' : ''}`}>
          <div className="stat-title">Latency Trend</div>
          <div className="stat-value small-value">{TREND_LABEL[insights.latency_trend] || '—'}</div>
          <div className="muted small">Linear regression slope</div>
        </div>
      </div>

      <div style={{ marginBottom: 16 }}>
        <strong>Why the model scored this way:</strong>
        <ul className="muted small" style={{ margin: '6px 0 0 18px', padding: 0 }}>
          {insights.reasons.map((reason, idx) => (
            <li key={idx}>{reason}</li>
          ))}
        </ul>
      </div>

      {insights.anomalies.length > 0 && (
        <div className="table-wrap scroll">
          <table>
            <thead>
              <tr><th>Time</th><th>Response</th><th>Score</th><th>Reason</th></tr>
            </thead>
            <tbody>
              {insights.anomalies.map((a) => (
                <tr key={a.health_check_id}>
                  <td>{formatDateTime(a.checked_at)}</td>
                  <td>{Math.round(a.response_time_ms)} ms</td>
                  <td><span className="badge badge-warn">{Math.round(a.anomaly_score * 100)}%</span></td>
                  <td className="muted small">{a.reason}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}