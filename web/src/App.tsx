import { useEffect, useState } from 'react'
import { NavLink, Navigate, Route, Routes, useNavigate } from 'react-router-dom'
import DashboardPage from './pages/Dashboard'
import MemosPage from './pages/Memos'
import FavoritesPage from './pages/Favorites'
import ToolsPage from './pages/Tools'
import LedgerPage from './pages/Ledger'
import HabitsPage from './pages/Habits'
import AnniversariesPage from './pages/Anniversaries'
import SettingsPage from './pages/Settings'
import UsersPage from './pages/Users'
import LoginPage from './pages/Login'
import { clearSession, getAuthUser, getToken, type AuthUser } from './lib/auth'
import { applyDocumentTitle, bootstrapTheme, loadPrefs, type WorkbenchPrefs } from './lib/prefs'
import './App.css'

const NAV_COLLAPSED_KEY = 'wb-nav-collapsed'

function loadNavCollapsed(): boolean {
  try {
    return localStorage.getItem(NAV_COLLAPSED_KEY) === '1'
  } catch {
    return false
  }
}

function saveNavCollapsed(collapsed: boolean) {
  try {
    localStorage.setItem(NAV_COLLAPSED_KEY, collapsed ? '1' : '0')
  } catch {
    /* ignore */
  }
}

function NavIcon({ d }: { d: string }) {
  return (
    <svg className="nav-icon" viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
      <path fill="currentColor" d={d} />
    </svg>
  )
}

const navIcons = {
  today:
    'M19 3h-1V1h-2v2H8V1H6v2H5c-1.11 0-1.99.9-1.99 2L3 19c0 1.1.89 2 2 2h14c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2zm0 16H5V8h14v11zM7 10h5v5H7z',
  memos:
    'M9 21c0 .55.45 1 1 1h4c.55 0 1-.45 1-1v-1H9v1zm3-19C8.14 2 5 5.14 5 9c0 2.38 1.19 4.47 3 5.74V17c0 .55.45 1 1 1h6c.55 0 1-.45 1-1v-2.26c1.81-1.27 3-3.36 3-5.74 0-3.86-3.14-7-7-7z',
  favorites:
    'M17 3H7c-1.1 0-1.99.9-1.99 2L5 21l7-3 7 3V5c0-1.1-.9-2-2-2z',
  tools:
    'M22.7 19l-9.1-9.1c.9-2.3.4-5-1.5-6.9-2-2-5-2.4-7.4-1.3L9 6 6 9 1.6 4.7C.4 7.1.9 10.1 2.9 12.1c1.9 1.9 4.6 2.4 6.9 1.5l9.1 9.1c.4.4 1 .4 1.4 0l2.3-2.3c.5-.4.5-1.1.1-1.4z',
  ledger:
    'M20 4H4c-1.11 0-1.99.89-1.99 2L2 18c0 1.11.89 2 2 2h16c1.11 0 2-.89 2-2V6c0-1.11-.89-2-2-2zm0 14H4v-6h16v6zm0-10H4V6h16v2z',
  habits:
    'M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 15l-5-5 1.41-1.41L10 14.17l7.59-7.59L19 8l-9 9z',
  anniversary:
    'M19 3h-1V1h-2v2H8V1H6v2H5c-1.11 0-1.99.9-1.99 2L3 19c0 1.1.89 2 2 2h14c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2zm0 16H5V8h14v11zM12 10.5l1.76 3.57 3.94.57-2.85 2.78.67 3.92L12 19.25l-3.52 1.85.67-3.92-2.85-2.78 3.94-.57L12 10.5z',
  users:
    'M16 11c1.66 0 2.99-1.34 2.99-3S17.66 5 16 5c-1.66 0-3 1.34-3 3s1.34 3 3 3zm-8 0c1.66 0 2.99-1.34 2.99-3S9.66 5 8 5C6.34 5 5 6.34 5 8s1.34 3 3 3zm0 2c-2.33 0-7 1.17-7 3.5V19h14v-2.5c0-2.33-4.67-3.5-7-3.5zm8 0c-.29 0-.62.02-.97.05 1.16.84 1.97 1.97 1.97 3.45V19h6v-2.5c0-2.33-4.67-3.5-7-3.5z',
  settings:
    'M19.14 12.94c.04-.31.06-.63.06-.94 0-.31-.02-.63-.06-.94l2.03-1.58c.18-.14.23-.41.12-.61l-1.92-3.32c-.12-.22-.37-.29-.59-.22l-2.39.96c-.5-.38-1.03-.7-1.62-.94l-.36-2.54c-.04-.24-.24-.41-.48-.41h-3.84c-.24 0-.43.17-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96c-.22-.08-.47 0-.59.22L2.74 8.87c-.12.21-.08.47.12.61l2.03 1.58c-.04.31-.06.63-.06.94s.02.63.06.94l-2.03 1.58c-.18.14-.23.41-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32c.12-.22.07-.47-.12-.61l-2.01-1.58zM12 15.6c-1.98 0-3.6-1.62-3.6-3.6s1.62-3.6 3.6-3.6 3.6 1.62 3.6 3.6-1.62 3.6-3.6 3.6z',
  logout:
    'M17 7l-1.41 1.41L18.17 11H8v2h10.17l-2.58 2.58L17 17l5-5zM4 5h8V3H4c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h8v-2H4V5z',
  /** « 双左箭头：收起侧栏 */
  collapse:
    'M17.59 18L19 16.59 14.42 12 19 7.41 17.59 6l-6 6 6 6zm-6 0L13 16.59 8.42 12 13 7.41 11.59 6l-6 6 6 6z',
  /** » 双右箭头：展开侧栏 */
  expand:
    'M6.41 6L5 7.41 9.58 12 5 16.59 6.41 18l6-6-6-6zm6 0L11 7.41 15.58 12 11 16.59 12.41 18l6-6-6-6z',
} as const

function AuthedApp() {
  const nav = useNavigate()
  const [prefs, setPrefs] = useState<WorkbenchPrefs>(() => loadPrefs())
  const [user, setUser] = useState<AuthUser | null>(() => getAuthUser())
  const [navCollapsed, setNavCollapsed] = useState(() => loadNavCollapsed())

  useEffect(() => {
    applyDocumentTitle(prefs.title)
    const onPrefs = (e: Event) => {
      const detail = (e as CustomEvent<WorkbenchPrefs>).detail
      if (detail) {
        setPrefs(detail)
        applyDocumentTitle(detail.title)
      } else {
        const next = loadPrefs()
        setPrefs(next)
        applyDocumentTitle(next.title)
      }
    }
    const onAuth = () => setUser(getAuthUser())
    window.addEventListener('workbench:prefs', onPrefs)
    window.addEventListener('storage', onPrefs)
    window.addEventListener('workbench:auth', onAuth)
    return () => {
      window.removeEventListener('workbench:prefs', onPrefs)
      window.removeEventListener('storage', onPrefs)
      window.removeEventListener('workbench:auth', onAuth)
    }
  }, [prefs.title])

  function onLogout() {
    clearSession()
    nav('/login', { replace: true })
  }

  function toggleNav() {
    setNavCollapsed((prev) => {
      const next = !prev
      saveNavCollapsed(next)
      return next
    })
  }

  return (
    <div className={navCollapsed ? 'app-shell nav-collapsed' : 'app-shell'}>
      <nav className={navCollapsed ? 'side-nav collapsed' : 'side-nav'} aria-label="主导航">
        <div className="nav-top">
          <div className="brand" title={prefs.title}>
            <span className="brand-mark">{navCollapsed ? prefs.title.slice(0, 1) : prefs.title}</span>
            {!navCollapsed && prefs.subtitle ? <span className="brand-sub">{prefs.subtitle}</span> : null}
          </div>
          <div className="nav-top-actions">
            <NavLink to="/settings" className="nav-icon-btn" title="设置" aria-label="设置">
              <NavIcon d={navIcons.settings} />
            </NavLink>
            <button
              type="button"
              className="nav-icon-btn nav-toggle"
              onClick={toggleNav}
              title={navCollapsed ? '展开侧栏' : '收起侧栏'}
              aria-label={navCollapsed ? '展开侧栏' : '收起侧栏'}
              aria-expanded={!navCollapsed}
            >
              <NavIcon d={navCollapsed ? navIcons.expand : navIcons.collapse} />
            </button>
          </div>
        </div>
        <NavLink to="/" end title="今日">
          <NavIcon d={navIcons.today} />
          <span>今日</span>
        </NavLink>
        <NavLink to="/memos" title="备忘与灵感">
          <NavIcon d={navIcons.memos} />
          <span>备忘与灵感</span>
        </NavLink>
        <NavLink to="/favorites" title="抖音微信收藏">
          <NavIcon d={navIcons.favorites} />
          <span>抖音微信收藏</span>
        </NavLink>
        <NavLink to="/tools" title="工具">
          <NavIcon d={navIcons.tools} />
          <span>工具</span>
        </NavLink>
        <div className="nav-group">
          <div className="nav-group-label">生活</div>
          <NavLink to="/habits" title="习惯">
            <NavIcon d={navIcons.habits} />
            <span>习惯</span>
          </NavLink>
          <NavLink to="/anniversaries" title="纪念日">
            <NavIcon d={navIcons.anniversary} />
            <span>纪念日</span>
          </NavLink>
          <NavLink to="/ledger" title="记账">
            <NavIcon d={navIcons.ledger} />
            <span>记账</span>
          </NavLink>
        </div>
        {user?.role === 'admin' ? (
          <NavLink to="/users" title="用户管理">
            <NavIcon d={navIcons.users} />
            <span>用户管理</span>
          </NavLink>
        ) : null}
        <div className="nav-foot">
          <div className="nav-user" title={user?.username || ''}>
            {user?.username || '…'}
          </div>
          <button type="button" className="nav-logout" onClick={onLogout} title="退出">
            <NavIcon d={navIcons.logout} />
            <span>退出</span>
          </button>
        </div>
      </nav>
      <main className="main">
        <Routes>
          <Route path="/" element={<DashboardPage />} />
          <Route path="/memos" element={<MemosPage />} />
          <Route path="/favorites" element={<FavoritesPage />} />
          <Route path="/tools" element={<ToolsPage />} />
          <Route path="/ledger" element={<LedgerPage />} />
          <Route path="/habits" element={<HabitsPage />} />
          <Route path="/anniversaries" element={<AnniversariesPage />} />
          <Route path="/users" element={<UsersPage />} />
          <Route path="/settings" element={<SettingsPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
    </div>
  )
}

export default function App() {
  const [token, setToken] = useState(() => getToken())

  useEffect(() => {
    bootstrapTheme()
    const sync = () => setToken(getToken())
    window.addEventListener('workbench:auth', sync)
    window.addEventListener('storage', sync)
    return () => {
      window.removeEventListener('workbench:auth', sync)
      window.removeEventListener('storage', sync)
    }
  }, [])

  return (
    <Routes>
      <Route path="/login" element={token ? <Navigate to="/" replace /> : <LoginPage />} />
      <Route path="/*" element={token ? <AuthedApp /> : <Navigate to="/login" replace />} />
    </Routes>
  )
}
