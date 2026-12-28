import { Link, Navigate } from 'react-router-dom'
import { useAuth } from '../auth.jsx'
import ThemeToggle from '../components/ThemeToggle.jsx'
const features = [
  ['⏱️', 'Automatic checks', 'Websites and APIs are checked on a schedule you choose.'],
  ['⚡', 'Response time', 'See how fast every service answers, with a history chart.'],
  ['🚨', 'Smart incidents', 'Failure and recovery thresholds avoid false alarms.'],
  ['📧', 'Email alerts', 'Get an email when a service goes down and when it recovers.'],
]

export default function Home() {
  const { user } = useAuth()

  // Logged-in users do not need the landing page.
  if (user) return <Navigate to="/dashboard" replace />

  return (
    <div className="landing-actions">
      <ThemeToggle />
      <header className="landing-nav">
        <span className="brand">ServiceWatch</span>
        <div>
          <Link to="/login" className="btn btn-ghost">Log in</Link>
          <Link to="/register" className="btn">Get started</Link>
        </div>
      </header>

      <section className="hero">
        <h1>Know when your website or API goes down — before your users do.</h1>
        <p>
          ServiceWatch checks your services around the clock, keeps a history of response times,
          records incidents and sends you an email alert.
        </p>
        <Link to="/register" className="btn btn-big">Create free account</Link>
      </section>

      <section className="features">
        {features.map(([icon, title, text]) => (
          <div className="card feature" key={title}>
            <div className="feature-icon">{icon}</div>
            <h3>{title}</h3>
            <p className="muted">{text}</p>
          </div>
        ))}
      </section>

      <footer className="landing-footer">
        ServiceWatch · Final Year Engineering Project · Department of Information Technology
      </footer>
    </div>
  )
}
