import { useEffect, useState } from 'react'
import { useAuth } from '../auth.jsx'
import { api } from '../api'

const options = [
  ['email_notifications_enabled', 'Email notifications', 'Master switch. Turn it off to stop all alert emails.'],
  ['down_alerts_enabled', 'Downtime alerts', 'Send a detailed email (with HTTP code, latency & ML risk) when a service goes DOWN.'],
  ['recovery_alerts_enabled', 'Recovery alerts', 'Send an email with total downtime duration when a service is back UP.'],
  ['ml_alerts_enabled', 'Include ML insights', 'Highlight ML anomaly & outage-risk predictions in reports and alerts.'],
]

export default function Settings() {
  const { user } = useAuth()
  const [settings, setSettings] = useState(null)
  const [message, setMessage] = useState({ type: '', text: '' })
  const [busy, setBusy] = useState(false)
  const [sendingTest, setSendingTest] = useState(false)

  useEffect(() => {
    api('/settings')
      .then(setSettings)
      .catch((err) => setMessage({ type: 'error', text: err.message }))
  }, [])

  async function handleSave() {
    setBusy(true)
    setMessage({ type: '', text: '' })
    try {
      const saved = await api('/settings', {
        method: 'PUT',
        body: {
          email_notifications_enabled: settings.email_notifications_enabled,
          down_alerts_enabled: settings.down_alerts_enabled,
          recovery_alerts_enabled: settings.recovery_alerts_enabled,
          ml_alerts_enabled: settings.ml_alerts_enabled,
          report_frequency: settings.report_frequency || 'WEEKLY',
        },
      })
      setSettings(saved)
      setMessage({ type: 'success', text: 'Settings saved.' })
    } catch (err) {
      setMessage({ type: 'error', text: err.message })
    } finally {
      setBusy(false)
    }
  }

  async function handleSendTest() {
    setSendingTest(true)
    setMessage({ type: '', text: '' })
    try {
      const res = await api('/settings/send-test-report', { method: 'POST' })
      setMessage({
        type: 'success',
        text: `Status report sent to ${user.email} (${res.service_count} service${res.service_count === 1 ? '' : 's'}). Check your inbox or worker console.`,
      })
    } catch (err) {
      setMessage({ type: 'error', text: err.message })
    } finally {
      setSendingTest(false)
    }
  }

  return (
    <>
      <div className="page-head"><h1>Settings</h1></div>

      <div className="card">
        <h2>Account</h2>
        <p><strong>{user.name}</strong><br /><span className="muted">{user.email}</span></p>
      </div>

      <div className="card">
        <h2>Alert & report preferences</h2>

        {message.text && <div className={`alert alert-${message.type}`}>{message.text}</div>}

        {!settings ? (
          <p className="muted">Loading...</p>
        ) : (
          <>
            {options.map(([key, title, hint]) => (
              <label className="switch-row" key={key}>
                <div>
                  <strong>{title}</strong>
                  <div className="muted small">{hint}</div>
                </div>
                <input
                  type="checkbox"
                  checked={!!settings[key]}
                  onChange={(e) => setSettings({ ...settings, [key]: e.target.checked })}
                />
              </label>
            ))}

            <div style={{ margin: '18px 0' }}>
              <label htmlFor="report_frequency"><strong>Scheduled Status Report (with ML Predictions)</strong></label>
              <select
                id="report_frequency"
                value={settings.report_frequency || 'WEEKLY'}
                onChange={(e) => setSettings({ ...settings, report_frequency: e.target.value })}
              >
                <option value="OFF">Off — don't send scheduled reports</option>
                <option value="DAILY">Daily — summary every 24 hours</option>
                <option value="WEEKLY">Weekly — summary every 7 days</option>
              </select>
            </div>

            <div className="form-actions">
              <button className="btn" onClick={handleSave} disabled={busy}>
                {busy ? 'Saving...' : 'Save settings'}
              </button>
              <button className="btn btn-ghost" type="button" onClick={handleSendTest} disabled={sendingTest}>
                {sendingTest ? 'Sending...' : '📧 Send Test Report Now'}
              </button>
            </div>
          </>
        )}
      </div>
    </>
  )
}