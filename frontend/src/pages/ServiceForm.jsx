import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api } from '../api'

// Default values from the project presentation.
const emptyForm = {
  name: '',
  url: '',
  monitoring_interval: 60,
  timeout_seconds: 10,
  failure_threshold: 3,
  recovery_threshold: 2,
}

// One form for both "Add service" (/services/new) and "Edit service" (/services/:id/edit).
export default function ServiceForm() {
  const { id } = useParams() // undefined when adding
  const isEdit = Boolean(id)
  const navigate = useNavigate()

  const [form, setForm] = useState(emptyForm)
  const [loading, setLoading] = useState(isEdit)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  // When editing, load the existing values into the form.
  useEffect(() => {
    if (!isEdit) return
    api(`/services/${id}`)
      .then((s) =>
        setForm({
          name: s.name,
          url: s.url,
          monitoring_interval: s.monitoring_interval,
          timeout_seconds: s.timeout_seconds,
          failure_threshold: s.failure_threshold,
          recovery_threshold: s.recovery_threshold,
        }),
      )
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [id, isEdit])

  function update(field, value) {
    setForm((current) => ({ ...current, [field]: value }))
  }

  async function handleSubmit(event) {
    event.preventDefault()
    setError('')
    setBusy(true)

    const body = {
      ...form,
      monitoring_interval: Number(form.monitoring_interval),
      timeout_seconds: Number(form.timeout_seconds),
      failure_threshold: Number(form.failure_threshold),
      recovery_threshold: Number(form.recovery_threshold),
    }

    try {
      if (isEdit) {
        await api(`/services/${id}`, { method: 'PUT', body })
        navigate(`/services/${id}`)
      } else {
        const created = await api('/services', { method: 'POST', body })
        navigate(`/services/${created.id}`)
      }
    } catch (err) {
      setError(err.message)
      setBusy(false)
    }
  }

  if (loading) return <p className="muted">Loading...</p>

  return (
    <>
      <div className="page-head">
        <h1>{isEdit ? 'Edit service' : 'Add new service'}</h1>
      </div>

      <form className="card form" onSubmit={handleSubmit}>
        {error && <div className="alert alert-error">{error}</div>}

        <label htmlFor="name">Service name</label>
        <input id="name" value={form.name} onChange={(e) => update('name', e.target.value)} placeholder="My website" required maxLength={100} />

        <label htmlFor="url">URL</label>
        <input id="url" value={form.url} onChange={(e) => update('url', e.target.value)} placeholder="https://example.com/health" required />

        <div className="form-grid">
          <div>
            <label htmlFor="interval">Check every (seconds)</label>
            <input id="interval" type="number" min="10" max="86400" value={form.monitoring_interval} onChange={(e) => update('monitoring_interval', e.target.value)} required />
          </div>
          <div>
            <label htmlFor="timeout">Timeout (seconds)</label>
            <input id="timeout" type="number" min="1" max="60" value={form.timeout_seconds} onChange={(e) => update('timeout_seconds', e.target.value)} required />
          </div>
          <div>
            <label htmlFor="failures">Failures before DOWN</label>
            <input id="failures" type="number" min="1" max="10" value={form.failure_threshold} onChange={(e) => update('failure_threshold', e.target.value)} required />
          </div>
          <div>
            <label htmlFor="successes">Successes before UP</label>
            <input id="successes" type="number" min="1" max="10" value={form.recovery_threshold} onChange={(e) => update('recovery_threshold', e.target.value)} required />
          </div>
        </div>

        <p className="muted small">
          A service is marked DOWN only after several failed checks in a row. This avoids false alarms from a single slow response.
        </p>

        <div className="form-actions">
          <button className="btn" disabled={busy}>{busy ? 'Saving...' : isEdit ? 'Save changes' : 'Add service'}</button>
          <Link to={isEdit ? `/services/${id}` : '/services'} className="btn btn-ghost">Cancel</Link>
        </div>
      </form>
    </>
  )
}
