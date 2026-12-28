import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth.jsx'
import ThemeToggle from './ThemeToggle.jsx'
const links = [
  { to: '/dashboard', label: 'Dashboard', icon: '📊' },
  { to: '/services', label: 'All Services', icon: '🔗' },
  { to: '/services/new', label: 'Add Service', icon: '➕' },
  { to: '/incidents', label: 'Incidents & Alerts', icon: '🚨' },
  { to: '/settings', label: 'Settings', icon: '⚙️' },
]

// The frame shared by all logged-in pages: sidebar + top bar + page content.
export default function Layout() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  function handleLogout() {
    logout()
    navigate('/login')
  }

  return (
    <div className="app">
      <aside className="sidebar">
        <div className="brand">ServiceWatch</div>

        <nav>
          {links.map((link) => (
            <NavLink
              key={link.to}
              to={link.to}
              end={link.to === '/services'}
              className={({ isActive }) => (isActive ? 'nav-link active' : 'nav-link')}
            >
              <span>{link.icon}</span> {link.label}
            </NavLink>
          ))}
        </nav>

        <button className="nav-link logout" onClick={handleLogout}>
          <span>🚪</span> Log out
        </button>
      </aside>

      <div className="main">
        <header className="topbar">
          <ThemeToggle />
          <div className="user">
            <div className="avatar">{user.name.charAt(0).toUpperCase()}</div>
            <div>
              <strong>{user.name}</strong>
              <small>{user.email}</small>
            </div>
          </div>
        </header>

        <main className="content">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
