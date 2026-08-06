import { NavLink, Route, Routes } from 'react-router-dom'
import DashboardPage from './pages/Dashboard'
import MemosPage from './pages/Memos'
import FavoritesPage from './pages/Favorites'
import ToolsPage from './pages/Tools'
import SettingsPage from './pages/Settings'
import './App.css'

export default function App() {
  return (
    <div className="app-shell">
      <nav className="side-nav">
        <div className="brand">Workbench</div>
        <NavLink to="/" end>
          今日
        </NavLink>
        <NavLink to="/memos">备忘</NavLink>
        <NavLink to="/favorites">收藏</NavLink>
        <NavLink to="/tools">工具</NavLink>
        <NavLink to="/settings">设置</NavLink>
      </nav>
      <main className="main">
        <Routes>
          <Route path="/" element={<DashboardPage />} />
          <Route path="/memos" element={<MemosPage />} />
          <Route path="/favorites" element={<FavoritesPage />} />
          <Route path="/tools" element={<ToolsPage />} />
          <Route path="/settings" element={<SettingsPage />} />
        </Routes>
      </main>
    </div>
  )
}
