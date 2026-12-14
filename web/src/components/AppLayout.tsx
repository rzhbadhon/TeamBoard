import { useState } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'

import { useAuth } from '../auth/context'
import { strings } from '../i18n/strings'
import type { Role } from '../api/types'
import { NotificationsBell } from './NotificationsBell'

interface NavItem {
  to: string
  label: string
}

function navItems(role: Role): NavItem[] {
  const items: NavItem[] = []
  switch (role) {
    case 'admin':
      items.push({ to: '/overview', label: strings.nav.overview })
      items.push({ to: '/board', label: strings.nav.board })
      items.push({ to: '/people', label: strings.nav.people })
      items.push({ to: '/teams', label: strings.nav.teams })
      break
    case 'viewer':
      items.push({ to: '/overview', label: strings.nav.overview })
      items.push({ to: '/board', label: strings.nav.board })
      break
    case 'lead':
      items.push({ to: '/board', label: strings.nav.board })
      break
    case 'member':
      items.push({ to: '/week', label: strings.nav.myWeek })
      break
  }
  return items
}

export function AppLayout() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const [menuOpen, setMenuOpen] = useState(false)
  const [loggingOut, setLoggingOut] = useState(false)

  if (!user) return null
  const items = navItems(user.role)

  const handleLogout = async () => {
    setLoggingOut(true)
    try {
      await logout()
      navigate('/login', { replace: true })
    } finally {
      setLoggingOut(false)
    }
  }

  return (
    <div className="app-shell">
      <a className="skip-link" href="#main-content">
        {strings.nav.skipToContent}
      </a>
      <button
        type="button"
        className="menu-toggle"
        aria-expanded={menuOpen}
        aria-controls="sidebar"
        onClick={() => setMenuOpen((open) => !open)}
      >
        {menuOpen ? strings.nav.closeMenu : strings.nav.openMenu}
      </button>

      <aside id="sidebar" className={`sidebar${menuOpen ? ' sidebar-open' : ''}`}>
        <div className="brand">
          <span className="brand-mark" aria-hidden="true">
            {strings.app.short}
          </span>
          <span className="brand-name">{strings.app.name}</span>
          <NotificationsBell />
        </div>

        <nav className="nav" aria-label="Main">
          {items.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              className={({ isActive }) => `nav-link${isActive ? ' nav-link-active' : ''}`}
              onClick={() => setMenuOpen(false)}
            >
              {item.label}
            </NavLink>
          ))}
        </nav>

        <div className="sidebar-footer">
          <div className="signed-in">
            <span className="signed-in-name">{user.display_name}</span>
            <span className="signed-in-meta">
              {strings.roles[user.role]}
              {user.team_name ? ` · ${user.team_name}` : ''}
            </span>
          </div>
          <NavLink to="/change-password" className="sidebar-action" onClick={() => setMenuOpen(false)}>
            {strings.nav.changePassword}
          </NavLink>
          <button
            type="button"
            className="sidebar-action"
            onClick={handleLogout}
            disabled={loggingOut}
          >
            {strings.nav.logout}
          </button>
        </div>
      </aside>

      <main className="content" id="main-content">
        <Outlet />
      </main>
    </div>
  )
}
