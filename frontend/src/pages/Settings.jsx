import { useEffect, useState } from 'react'
import { useAuth } from '../auth.jsx'
import { api } from '../api'

const options = [
  ['email_notifications_enabled', 'Email notifications', 'Master switch. Turn it off to stop all alert emails.'],
  ['down_alerts_enabled', 'Downtime alerts', 'Send an email when a service goes DOWN.'],
  ['recovery_alerts_enabled', 'Recovery alerts', 'Send an email when a service is back UP.'],
]

export default function Settings() {
  const { user } = useAuth()
  const [settings, setSettings] = useState(null)
  const [message, setMessage] = useState({ type: '', text: '' })
  const [busy, setBusy] = useState(false)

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

  return (
    <>
      <div className="page-head"><h1>Settings</h1></div>

      <div className="card">
        <h2>Account</h2>
        <p><strong>{user.name}</strong><br /><span className="muted">{user.email}</span></p>
      </div>

      <div className="card">
        <h2>Alert preferences</h2>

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
                  checked={settings[key]}
                  onChange={(e) => setSettings({ ...settings, [key]: e.target.checked })}
                />
              </label>
            ))}

            <button className="btn" onClick={handleSave} disabled={busy}>{busy ? 'Saving...' : 'Save settings'}</button>
          </>
        )}
      </div>
    </>
  )
}
