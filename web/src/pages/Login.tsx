import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { login } from '../api/auth'
import { setSession } from '../lib/auth'
import { bootstrapTheme, loadPrefs, savePrefs } from '../lib/prefs'
import { applyTheme, THEME_OPTIONS, type ThemeId } from '../lib/themes'

export default function LoginPage() {
  const nav = useNavigate()
  const initial = loadPrefs()
  const [username, setUsername] = useState('admin')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [theme, setTheme] = useState<ThemeId>(initial.theme)
  const [title] = useState(initial.title)
  const [subtitle] = useState(initial.subtitle)

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      const data = await login(username.trim(), password)
      setSession(data.token, data.user)
      const prefs = loadPrefs()
      savePrefs({ ...prefs, theme })
      bootstrapTheme()
      nav('/', { replace: true })
    } catch (err) {
      setError((err as Error).message || '登录失败')
    } finally {
      setBusy(false)
    }
  }

  function onPickTheme(id: ThemeId) {
    setTheme(id)
    applyTheme(id)
    const prefs = loadPrefs()
    savePrefs({ ...prefs, theme: id })
  }

  return (
    <div className="login-page">
      <div className="login-stage" aria-hidden="true">
        <div className="login-orb login-orb-a" />
        <div className="login-orb login-orb-b" />
        <div className="login-orb login-orb-c" />
        <div className="login-art" />
        <div className="login-grid" />
      </div>

      <div className="login-shell">
        <aside className="login-brand">
          <p className="login-brand-mark">{title}</p>
          {subtitle ? <p className="login-brand-sub">{subtitle}</p> : null}
          <p className="login-brand-lead">个人工作台 · 备忘与灵感、收藏与工具</p>
        </aside>

        <form className="login-card panel stack" onSubmit={(e) => void onSubmit(e)}>
          <header className="page-head">
            <h1>登录</h1>
            <p className="muted">使用管理员开通的账号进入工作台</p>
          </header>
          {error ? <p className="error">{error}</p> : null}
          <label className="field">
            <span>用户名</span>
            <input
              autoFocus
              autoComplete="username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
          </label>
          <label className="field">
            <span>密码</span>
            <input
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </label>
          <div className="actions">
            <button type="submit" disabled={busy || !username.trim() || !password}>
              {busy ? '登录中…' : '登录'}
            </button>
          </div>

          <div className="login-themes">
            <span className="login-themes-label muted">外观</span>
            <div className="login-theme-row" role="listbox" aria-label="主题">
              {THEME_OPTIONS.map((opt) => (
                <button
                  key={opt.id}
                  type="button"
                  role="option"
                  title={opt.label}
                  aria-selected={theme === opt.id}
                  className={theme === opt.id ? 'login-theme-dot active' : 'login-theme-dot'}
                  style={{
                    background: `linear-gradient(135deg, ${opt.swatches[0]}, ${opt.swatches[1]})`,
                  }}
                  onClick={() => onPickTheme(opt.id)}
                />
              ))}
            </div>
          </div>
        </form>
      </div>
    </div>
  )
}
