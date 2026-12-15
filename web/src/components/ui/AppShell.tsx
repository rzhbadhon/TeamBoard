import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom'

import { apiRequest } from '../../api/client'
import type { PeopleResponse, Role, TasksResponse, User } from '../../api/types'
import { useAuth } from '../../auth/context'
import { strings } from '../../i18n/strings'
import { roleHome } from '../../lib/roles'
import { startOfWeek, todayString } from '../../lib/tasks'
import { Icon, type IconName } from '../Icon'
import { NotificationsBell } from '../NotificationsBell'
import { Avatar } from './Avatar'
import { Badge } from './Badge'
import { SearchField } from './SearchField'

interface NavItem {
  to: string
  label: string
  icon: IconName
}

const COLLAPSE_KEY = 'teamboard.sidebar.collapsed'

function navItems(role: Role): NavItem[] {
  switch (role) {
    case 'admin':
      return [
        { to: '/overview', label: strings.nav.overview, icon: 'home' },
        { to: '/board', label: strings.nav.board, icon: 'board' },
        { to: '/week', label: strings.nav.myWeek, icon: 'calendar' },
        { to: '/people', label: strings.nav.people, icon: 'users' },
        { to: '/teams', label: strings.nav.teams, icon: 'shield' },
      ]
    case 'viewer':
      return [
        { to: '/overview', label: strings.nav.overview, icon: 'home' },
        { to: '/board', label: strings.nav.board, icon: 'board' },
      ]
    case 'lead':
      return [
        { to: '/board', label: strings.nav.board, icon: 'board' },
        { to: '/week', label: strings.nav.myWeek, icon: 'calendar' },
      ]
    default:
      return [{ to: '/week', label: strings.nav.myWeek, icon: 'calendar' }]
  }
}

interface SearchResult {
  kind: 'task' | 'person'
  id: number
  label: string
  meta: string
}

/** Pill search in the top bar: finds tasks by title and people by name. */
function GlobalSearch() {
  const navigate = useNavigate()
  const { user } = useAuth()
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState(false)
  const [tasks, setTasks] = useState<TasksResponse['tasks']>([])
  const [people, setPeople] = useState<User[]>([])
  const loaded = useRef(false)
  const boxRef = useRef<HTMLDivElement>(null)

  const load = useCallback(async () => {
    if (loaded.current) return
    loaded.current = true
    try {
      const [taskRes, peopleRes] = await Promise.all([
        apiRequest<TasksResponse>(`/tasks?week=${todayString()}`),
        apiRequest<PeopleResponse>('/people'),
      ])
      setTasks(taskRes.tasks)
      setPeople(peopleRes.people)
    } catch {
      // Search stays empty; the rest of the app still works.
    }
  }, [])

  useEffect(() => {
    const onDocMouseDown = (event: MouseEvent) => {
      if (!boxRef.current?.contains(event.target as Node)) setOpen(false)
    }
    document.addEventListener('mousedown', onDocMouseDown)
    return () => document.removeEventListener('mousedown', onDocMouseDown)
  }, [])

  const results = useMemo<SearchResult[]>(() => {
    const needle = query.trim().toLowerCase()
    if (needle.length < 2) return []
    const taskHits: SearchResult[] = tasks
      .filter((task) => task.title.toLowerCase().includes(needle))
      .slice(0, 5)
      .map((task) => ({
        kind: 'task',
        id: task.id,
        label: task.title,
        meta: `${strings.statuses[task.status]} · ${task.assignee_name}`,
      }))
    const peopleHits: SearchResult[] = people
      .filter((person) => person.display_name.toLowerCase().includes(needle))
      .slice(0, 3)
      .map((person) => ({
        kind: 'person',
        id: person.id,
        label: person.display_name,
        meta: `${strings.roles[person.role]}${person.team_name ? ` · ${person.team_name}` : ''}`,
      }))
    return [...taskHits, ...peopleHits]
  }, [people, query, tasks])

  const pick = (result: SearchResult) => {
    setOpen(false)
    setQuery('')
    if (result.kind === 'task') {
      const base = user?.role === 'member' ? '/week' : '/board'
      navigate(`${base}?task=${result.id}`)
      return
    }
    navigate(`/board?person=${result.id}`)
  }

  return (
    <div className="global-search" ref={boxRef}>
      <SearchField
        value={query}
        placeholder={strings.search.placeholder}
        label={strings.search.label}
        onChange={(event) => {
          setQuery(event.target.value)
          setOpen(true)
          void load()
        }}
        onClear={() => {
          setQuery('')
          setOpen(false)
        }}
      />
      {open && results.length > 0 ? (
        <div className="search-results card">
          {results.map((result) => (
            <button
              key={`${result.kind}-${result.id}`}
              type="button"
              className="search-result"
              onClick={() => pick(result)}
            >
              <span className="search-result-icon" aria-hidden="true">
                <Icon name={result.kind === 'task' ? 'kanban' : 'user'} size={16} />
              </span>
              <span className="search-result-text">
                <span className="search-result-label">{result.label}</span>
                <span className="search-result-meta">{result.meta}</span>
              </span>
            </button>
          ))}
        </div>
      ) : null}
    </div>
  )
}

/** "This week" card in the sidebar: a small live summary plus a green action. */
function WeekSummaryCard({ collapsed }: { collapsed: boolean }) {
  const { user } = useAuth()
  const [summary, setSummary] = useState<{ total: number; done: number } | null>(null)

  useEffect(() => {
    let cancelled = false
    const load = async () => {
      try {
        const res = await apiRequest<TasksResponse>(`/tasks?week=${todayString()}`)
        if (cancelled) return
        const total = res.tasks.length
        const done = res.tasks.filter((task) => task.status === 'done').length
        setSummary({ total, done })
      } catch {
        if (!cancelled) setSummary(null)
      }
    }
    void load()
    return () => {
      cancelled = true
    }
  }, [])

  if (collapsed || !user) return null
  const boardHref = user.role === 'member' ? '/week' : '/board'
  return (
    <div className="week-summary">
      <div className="week-summary-top">
        <span className="week-summary-title">{strings.sidebar.thisWeek}</span>
        <Badge tone="accent">{startOfWeek(todayString(), 'sunday').slice(5)}</Badge>
      </div>
      <p className="week-summary-numbers">
        <strong>{summary ? summary.done : '—'}</strong>
        <span>/ {summary ? summary.total : '—'}</span>
        <span className="week-summary-caption">{strings.sidebar.doneThisWeek}</span>
      </p>
      <Link to={boardHref} className="week-summary-link">
        {strings.sidebar.openBoard}
        <Icon name="arrow-right" size={15} />
      </Link>
    </div>
  )
}

function Sidebar({ collapsed, onToggle }: { collapsed: boolean; onToggle: () => void }) {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const [menuOpen, setMenuOpen] = useState(false)

  if (!user) return null
  const items = navItems(user.role)

  const handleLogout = async () => {
    await logout()
    navigate('/login', { replace: true })
  }

  return (
    <aside className={`sidebar${collapsed ? ' sidebar-collapsed' : ''}`} aria-label={strings.nav.workspace}>
      <div className="sidebar-brand">
        <span className="brand-mark" aria-hidden="true">
          <Icon name="kanban" size={18} />
        </span>
        {collapsed ? null : <span className="brand-name">{strings.app.name}</span>}
      </div>

      <p className="sidebar-section-label">{collapsed ? '' : strings.nav.home}</p>
      <nav className="sidebar-nav" aria-label={strings.nav.home}>
        {items.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            className={({ isActive }) => `nav-item${isActive ? ' nav-item-active' : ''}`}
            title={collapsed ? item.label : undefined}
          >
            <span className="nav-item-icon" aria-hidden="true">
              <Icon name={item.icon} size={18} />
            </span>
            {collapsed ? null : <span className="nav-item-label">{item.label}</span>}
          </NavLink>
        ))}
      </nav>

      <WeekSummaryCard collapsed={collapsed} />

      <div className="sidebar-footer">
        <button
          type="button"
          className="user-card"
          aria-expanded={menuOpen}
          onClick={() => setMenuOpen((open) => !open)}
        >
          <Avatar name={user.display_name} size={32} />
          {collapsed ? null : (
            <span className="user-card-text">
              <span className="user-card-name">{user.display_name}</span>
              <span className="user-card-role">
                {strings.roles[user.role]}
                {user.team_name ? ` · ${user.team_name}` : ''}
              </span>
            </span>
          )}
        </button>

        {menuOpen ? (
          <div className="user-menu card">
            <Link to="/change-password" className="user-menu-item" onClick={() => setMenuOpen(false)}>
              <Icon name="key" size={16} />
              {strings.nav.changePassword}
            </Link>
            <button type="button" className="user-menu-item" onClick={() => void handleLogout()}>
              <Icon name="logout" size={16} />
              {strings.nav.logout}
            </button>
          </div>
        ) : null}

        <button
          type="button"
          className="collapse-button"
          onClick={onToggle}
          aria-label={collapsed ? strings.nav.expandSidebar : strings.nav.collapseSidebar}
          aria-expanded={!collapsed}
        >
          <Icon name={collapsed ? 'chevrons-right' : 'chevrons-left'} size={16} />
          {collapsed ? null : <span>{strings.nav.collapse}</span>}
        </button>
      </div>
    </aside>
  )
}

function Topbar() {
  return (
    <header className="topbar">
      <div className="topbar-mobile-brand">
        <span className="brand-mark" aria-hidden="true">
          <Icon name="kanban" size={18} />
        </span>
        <span className="brand-name">{strings.app.name}</span>
      </div>
      <GlobalSearch />
      <div className="topbar-actions">
        <NotificationsBell />
      </div>
    </header>
  )
}

function MobileTabs() {
  const { user } = useAuth()
  if (!user) return null
  const tabs: NavItem[] = [
    { to: roleHome(user.role), label: strings.nav.overview, icon: 'home' },
    { to: '/board', label: strings.nav.board, icon: 'board' },
    { to: '/week', label: strings.nav.myWeek, icon: 'calendar' },
    { to: '/notifications', label: strings.nav.notifications, icon: 'bell' },
  ]
  return (
    <nav className="mobile-tabs" aria-label={strings.nav.home}>
      {tabs.map((tab) => (
        <NavLink
          key={tab.to}
          to={tab.to}
          end={tab.to === '/week' || tab.to === '/board'}
          className={({ isActive }) => `mobile-tab${isActive ? ' mobile-tab-active' : ''}`}
        >
          <Icon name={tab.icon} size={20} />
          <span>{tab.label}</span>
        </NavLink>
      ))}
    </nav>
  )
}

/** Sidebar + topbar around every signed-in screen. */
export function AppShell() {
  const [collapsed, setCollapsed] = useState(() => localStorage.getItem(COLLAPSE_KEY) === '1')

  const toggle = () => {
    setCollapsed((current) => {
      localStorage.setItem(COLLAPSE_KEY, current ? '0' : '1')
      return !current
    })
  }

  return (
    <div className={`app-shell${collapsed ? ' app-shell-collapsed' : ''}`}>
      <a className="skip-link" href="#main-content">
        {strings.nav.skipToContent}
      </a>
      <Sidebar collapsed={collapsed} onToggle={toggle} />
      <div className="app-main">
        <Topbar />
        <main className="app-content" id="main-content">
          <Outlet />
        </main>
      </div>
      <MobileTabs />
    </div>
  )
}
