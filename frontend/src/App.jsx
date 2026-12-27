import { Navigate, Route, Routes } from 'react-router-dom'
import { useAuth } from './auth.jsx'
import Layout from './components/Layout.jsx'
import Home from './pages/Home.jsx'
import Login from './pages/Login.jsx'
import Register from './pages/Register.jsx'
import Dashboard from './pages/Dashboard.jsx'
import Services from './pages/Services.jsx'
import ServiceForm from './pages/ServiceForm.jsx'
import ServiceDetail from './pages/ServiceDetail.jsx'
import Incidents from './pages/Incidents.jsx'
import Settings from './pages/Settings.jsx'

// Pages inside <Layout> need a logged-in user. Others redirect to /login.
function ProtectedLayout() {
  const { user, loading } = useAuth()

  if (loading) return <p className="center-message">Loading...</p>
  if (!user) return <Navigate to="/login" replace />

  return <Layout />
}

export default function App() {
  return (
    <Routes>
      {/* Public pages */}
      <Route path="/" element={<Home />} />
      <Route path="/login" element={<Login />} />
      <Route path="/register" element={<Register />} />

      {/* Pages that need login (sidebar + top bar) */}
      <Route element={<ProtectedLayout />}>
        <Route path="/dashboard" element={<Dashboard />} />
        <Route path="/services" element={<Services />} />
        <Route path="/services/new" element={<ServiceForm />} />
        <Route path="/services/:id" element={<ServiceDetail />} />
        <Route path="/services/:id/edit" element={<ServiceForm />} />
        <Route path="/incidents" element={<Incidents />} />
        <Route path="/settings" element={<Settings />} />
      </Route>

      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
