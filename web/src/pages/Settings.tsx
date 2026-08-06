import { useEffect, useState } from 'react'
import { apiGet } from '../api/client'

export default function SettingsPage() {
  const [version, setVersion] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    apiGet<{ version: string }>('/api/version')
      .then((d) => setVersion(d.version))
      .catch((e: Error) => setError(e.message))
  }, [])

  return (
    <div className="stack">
      <h1>设置</h1>
      <p>快捷键（默认）：显隐 Cmd+Shift+W；收藏剪贴板 Cmd+Shift+S</p>
      {error ? <p className="error">{error}</p> : <p className="muted">版本：{version || '…'}</p>}
    </div>
  )
}
