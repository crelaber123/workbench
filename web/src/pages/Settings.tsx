import { useEffect, useState } from 'react'
import { apiGet } from '../api/client'
import { testDB } from '../api/tool'

export default function SettingsPage() {
  const [version, setVersion] = useState('')
  const [dbMsg, setDbMsg] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    apiGet<{ version: string }>('/api/version')
      .then((d) => setVersion(d.version))
      .catch((e: Error) => setError(e.message))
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

  return (
    <div className="stack">
      <h1>设置</h1>
      <p>快捷键（默认）：显隐 Cmd+Shift+W；收藏剪贴板 Cmd+Shift+S</p>
      {error ? <p className="error">{error}</p> : null}
      <p className="muted">版本：{version || '…'}</p>
      <div className="actions">
        <button type="button" onClick={() => void onTestDB()}>
          测试数据库
        </button>
      </div>
      {dbMsg ? <p>{dbMsg}</p> : null}
    </div>
  )
}
