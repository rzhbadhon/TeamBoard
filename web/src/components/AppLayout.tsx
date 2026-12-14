import { useState } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'

import { useAuth } from '../auth/context'
import { strings } from '../i18n/strings'
import type { Role } from '../api/types'
import { Icon, type IconName } from './Icon'
import { NotificationsBell } from './NotificationsBell'

interface NavItem {
  to: string
  label: string
  icon: IconName
}

function navItems(role: Role): NavItem[] {
  const items: NavItem[] = []
  switch (role) {
    case 'admin':
      items.push({ to: '/overview', label: strings.nav.overview, icon: 'home' })
      items.push({ to: '/board', label: strings.nav.board, icon: 'board' })
      items.push({ to: '/people', label: strings.nav.people, icon: 'users' })
      items.push({ to: '/teams', label: strings.nav.teams, icon: 'shield' })
      break
    case 'viewer':
      items.push({ to: '/overview', label: strings.nav.overview, icon: 'home' })
      items.push({ to: '/board', label: strings.nav.board, icon: 'board' })
      break
    case 'lead':
      items.push({ to: '/board', label: strings.nav.board, icon: 'board' })
      break
    case 'member':
      items.push({ to: '/week', label: strings.nav.myWeek, icon: 'calendar' })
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
  const initials = user.display_name
    .split(/\s+/)
    .filter(Boolean)
    .map((part) => part[0])
    .slice(0, 2)
    .join('')
    .toUpperCase()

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

      {/* Mobile bar */}
      <header className="mobile-bar">
        <button
          type="button"
          className="menu-toggle"
          aria-expanded={menuOpen}
          aria-controls="sidebar"
          aria-label={menuOpen ? strings.nav.closeMenu : strings.nav.openMenu}
          onClick={() => setMenuOpen((open) => !open)}
        >
          <Icon name="menu" size={20} />
        </button>
        <div className="brand">
          <div className="brand-mark" aria-hidden="true">
            <Icon name="kanban" size={17} />
          </div>
          <span className="brand-name">{strings.app.name}</span>
        </div>
      </header>

      {/* Sidebar */}
      <aside id="sidebar" className={`sidebar${menuOpen ? ' sidebar-open' : ''}`}>
        <div className="sidebar-inner">
          <div className="brand-row">
            <div className="brand-mark" aria-hidden="true">
              <Icon name="kanban" size={19} />
            </div>
            <span className="brand-name">{strings.app.name}</span>
          </div>

          <div className="nav-section-label">{strings.nav.workspace}</div>
          <nav className="nav" aria-label="Main">
            {items.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                className={({ isActive }) => `nav-link${isActive ? ' nav-link-active' : ''}`}
                onClick={() => setMenuOpen(false)}
              >
                <Icon name={item.icon} size={17} />
                {item.label}
              </NavLink>
            ))}
          </nav>

          <div className="sidebar-footer">
            <div className="signed-in">
              <span className="sidebar-avatar" aria-hidden="true">
                {initials}
              </span>
              <div className="signed-in-text">
                <span className="signed-in-name">{user.display_name}</span>
                <span className="signed-in-meta">
                  {strings.roles[user.role]}
                  {user.team_name ? ` · ${user.team_name}` : ''}
                </span>
              </div>
            </div>
            <NotificationsBell />
            <NavLink to="/change-password" className="sidebar-action" onClick={() => setMenuOpen(false)}>
              <Icon name="lock" size={16} />
              {strings.nav.changePassword}
            </NavLink>
            <button
              type="button"
              className="sidebar-action"
              onClick={handleLogout}
              disabled={loggingOut}
            >
              <Icon name="logout" size={16} />
              {strings.nav.logout}
            </button>
          </div>
        </div>
      </aside>

      {menuOpen ? (
        <button
          type="button"
          className="sidebar-scrim"
          aria-label={strings.nav.closeMenu}
          onClick={() => setMenuOpen(false)}
        />
      ) : null}

      <main className="content" id="main-content">
        <Outlet />
      </main>
    </div>
  )
}
