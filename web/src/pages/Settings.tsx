import { useEffect, useRef, useState } from 'react'
import { changePassword } from '../api/auth'
import { apiGet } from '../api/client'
import { testDB } from '../api/tool'
import { getAuthUser } from '../lib/auth'
import { applyDocumentTitle, loadPrefs, savePrefs } from '../lib/prefs'
import { applyTheme, THEME_OPTIONS, type ThemeId } from '../lib/themes'

export default function SettingsPage() {
  const initial = loadPrefs()
  const [version, setVersion] = useState('')
  const [dbMsg, setDbMsg] = useState('')
  const [error, setError] = useState('')
  const [title, setTitle] = useState(initial.title)
  const [subtitle, setSubtitle] = useState(initial.subtitle)
  const [theme, setTheme] = useState<ThemeId>(initial.theme)
  const [savedMsg, setSavedMsg] = useState('')
  const themeRef = useRef(theme)
  const dirtyRef = useRef(false)

  const [oldPassword, setOldPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [pwdMsg, setPwdMsg] = useState('')
  const me = getAuthUser()

  useEffect(() => {
    themeRef.current = theme
  }, [theme])

  useEffect(() => {
    applyTheme(theme)
    apiGet<{ version: string }>('/api/version')
      .then((d) => setVersion(d.version))
      .catch((e: Error) => setError(e.message))

    function persistTheme() {
      if (!dirtyRef.current) return
      const current = loadPrefs()
      if (current.theme === themeRef.current) {
        dirtyRef.current = false
        return
      }
      savePrefs({
        title: current.title,
        subtitle: current.subtitle,
        theme: themeRef.current,
      })
      dirtyRef.current = false
    }

    window.addEventListener('beforeunload', persistTheme)
    return () => {
      window.removeEventListener('beforeunload', persistTheme)
      persistTheme()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- mount/unmount persist only
  }, [])

  async function onTestDB() {
    setError('')
    setDbMsg('')
    try {
      await testDB()
      setDbMsg('数据库连接正常')
    } catch (e) {
      setError((e as Error).message || '连接失败')
    }
  }

  function onSavePrefs() {
    setSavedMsg('')
    const next = savePrefs({ title, subtitle, theme })
    setTitle(next.title)
    setSubtitle(next.subtitle)
    setTheme(next.theme)
    applyDocumentTitle(next.title)
    applyTheme(next.theme)
    dirtyRef.current = false
    setSavedMsg('已保存工作台标题')
  }

  function onPickTheme(id: ThemeId) {
    dirtyRef.current = true
    setTheme(id)
    applyTheme(id)
  }

  async function onChangePassword() {
    setPwdMsg('')
    try {
      await changePassword(oldPassword, newPassword)
      setOldPassword('')
      setNewPassword('')
      setPwdMsg('密码已更新')
    } catch (e) {
      setPwdMsg((e as Error).message || '修改失败')
    }
  }

  return (
    <div className="stack">
      <header className="page-head">
        <h1>设置</h1>
        <p className="muted">工作台名称、外观、账号与连接</p>
      </header>

      <section className="panel stack">
        <h2 className="settings-h2">外观</h2>
        <p className="muted">点选即时预览；离开本页后自动保存主题</p>
        <div className="theme-grid" role="listbox" aria-label="主题">
          {THEME_OPTIONS.map((opt) => (
            <button
              key={opt.id}
              type="button"
              role="option"
              aria-selected={theme === opt.id}
              className={theme === opt.id ? 'theme-card active' : 'theme-card'}
              onClick={() => onPickTheme(opt.id)}
            >
              <span className="theme-swatches" aria-hidden="true">
                {opt.swatches.map((c) => (
                  <span key={c} className="theme-swatch" style={{ background: c }} />
                ))}
              </span>
              <span className="theme-label">{opt.label}</span>
            </button>
          ))}
        </div>
      </section>

      <section className="panel stack">
        <h2 className="settings-h2">工作台标题</h2>
        <label className="field">
          <span>主标题</span>
          <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Workbench" />
        </label>
        <label className="field">
          <span>副标题</span>
          <input value={subtitle} onChange={(e) => setSubtitle(e.target.value)} placeholder="Personal OS" />
        </label>
        <div className="actions">
          <button type="button" onClick={onSavePrefs}>
            保存标题
          </button>
        </div>
        {savedMsg ? <p className="ok">{savedMsg}</p> : null}
      </section>

      <section className="panel stack">
        <h2 className="settings-h2">账号</h2>
        <p className="muted">当前用户：{me?.username || '—'}</p>
        <label className="field">
          <span>原密码</span>
          <input
            type="password"
            autoComplete="current-password"
            value={oldPassword}
            onChange={(e) => setOldPassword(e.target.value)}
          />
        </label>
        <label className="field">
          <span>新密码</span>
          <input
            type="password"
            autoComplete="new-password"
            value={newPassword}
            onChange={(e) => setNewPassword(e.target.value)}
          />
        </label>
        <div className="actions">
          <button
            type="button"
            disabled={!oldPassword || newPassword.length < 6}
            onClick={() => void onChangePassword()}
          >
            修改密码
          </button>
        </div>
        {pwdMsg ? <p className={pwdMsg.includes('已') ? 'ok' : 'error'}>{pwdMsg}</p> : null}
      </section>

      <section className="panel stack">
        <h2 className="settings-h2">系统</h2>
        <p className="muted">快捷键（默认）：显隐 Cmd+Shift+W；抖音微信收藏剪贴板 Cmd+Shift+S</p>
        {error ? <p className="error">{error}</p> : null}
        <p className="muted">版本：{version || '…'}</p>
        <div className="actions">
          <button type="button" className="ghost" onClick={() => void onTestDB()}>
            测试数据库
          </button>
        </div>
        {dbMsg ? <p className="ok">{dbMsg}</p> : null}
      </section>
    </div>
  )
}
