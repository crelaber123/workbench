import { useEffect, useState } from 'react'
import { Navigate } from 'react-router-dom'
import {
  createUser,
  listUsers,
  resetUserPassword,
  setUserStatus,
} from '../api/auth'
import { getAuthUser, isAdmin, type AuthUser } from '../lib/auth'
import ThemeSelect from '../components/ThemeSelect'

export default function UsersPage() {
  const me = getAuthUser()
  const [users, setUsers] = useState<AuthUser[]>([])
  const [userMsg, setUserMsg] = useState('')
  const [newUsername, setNewUsername] = useState('')
  const [newUserPassword, setNewUserPassword] = useState('')
  const [newUserRole, setNewUserRole] = useState('user')

  useEffect(() => {
    if (!isAdmin()) return
    void refreshUsers()
  }, [])

  if (!isAdmin()) {
    return <Navigate to="/" replace />
  }

  async function refreshUsers() {
    setUserMsg('')
    try {
      const data = await listUsers()
      setUsers(data.list || [])
    } catch (e) {
      setUserMsg((e as Error).message || '加载用户失败')
    }
  }

  async function onCreateUser() {
    setUserMsg('')
    try {
      await createUser(newUsername.trim(), newUserPassword, newUserRole)
      setNewUsername('')
      setNewUserPassword('')
      setNewUserRole('user')
      setUserMsg('用户已创建')
      await refreshUsers()
    } catch (e) {
      setUserMsg((e as Error).message || '创建失败')
    }
  }

  async function onToggleStatus(u: AuthUser) {
    setUserMsg('')
    try {
      await setUserStatus(u.id, u.status === 1 ? 0 : 1)
      await refreshUsers()
    } catch (e) {
      setUserMsg((e as Error).message || '更新失败')
    }
  }

  async function onResetPassword(u: AuthUser) {
    const pwd = window.prompt(`为 ${u.username} 设置新密码（至少 6 位）`)
    if (!pwd) return
    setUserMsg('')
    try {
      await resetUserPassword(u.id, pwd)
      setUserMsg(`已重置 ${u.username} 的密码`)
    } catch (e) {
      setUserMsg((e as Error).message || '重置失败')
    }
  }

  return (
    <div className="stack">
      <header className="page-head">
        <h1>用户管理</h1>
        <p className="muted">仅管理员可见；创建账号、启停与重置密码</p>
      </header>

      <section className="panel stack">
        <h2 className="settings-h2">创建用户</h2>
        <div className="user-create-row">
          <label className="field">
            <span>用户名</span>
            <input value={newUsername} onChange={(e) => setNewUsername(e.target.value)} />
          </label>
          <label className="field">
            <span>初始密码</span>
            <input
              type="password"
              value={newUserPassword}
              onChange={(e) => setNewUserPassword(e.target.value)}
            />
          </label>
          <label className="field">
            <span>角色</span>
            <ThemeSelect
              value={newUserRole}
              options={[
                { value: 'user', label: '普通用户' },
                { value: 'admin', label: '管理员' },
              ]}
              onChange={setNewUserRole}
            />
          </label>
        </div>
        <div className="actions">
          <button
            type="button"
            disabled={!newUsername.trim() || newUserPassword.length < 6}
            onClick={() => void onCreateUser()}
          >
            创建用户
          </button>
          <button type="button" className="ghost" onClick={() => void refreshUsers()}>
            刷新
          </button>
        </div>
        {userMsg ? <p className={userMsg.includes('已') ? 'ok' : 'error'}>{userMsg}</p> : null}
      </section>

      <section className="panel stack">
        <h2 className="settings-h2">账号列表</h2>
        <div className="user-table">
          {users.map((u) => (
            <div key={u.id} className="user-row">
              <div>
                <strong>{u.username}</strong>
                <span className="muted"> · {u.role === 'admin' ? '管理员' : '用户'}</span>
                <span className="muted"> · {u.status === 1 ? '启用' : '禁用'}</span>
              </div>
              <div className="actions">
                {u.id !== me?.id ? (
                  <button type="button" className="ghost" onClick={() => void onToggleStatus(u)}>
                    {u.status === 1 ? '禁用' : '启用'}
                  </button>
                ) : null}
                <button type="button" className="ghost" onClick={() => void onResetPassword(u)}>
                  重置密码
                </button>
              </div>
            </div>
          ))}
        </div>
      </section>
    </div>
  )
}
