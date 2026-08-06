import { useState } from 'react'
import { runBase64, runJSON, runTimestamp, runUUID } from '../api/tool'

export default function ToolsPage() {
  const [jsonIn, setJsonIn] = useState('{"a":1}')
  const [jsonOut, setJsonOut] = useState('')
  const [tsIn, setTsIn] = useState(String(Math.floor(Date.now() / 1000)))
  const [tsOut, setTsOut] = useState('')
  const [b64In, setB64In] = useState('hello')
  const [b64Out, setB64Out] = useState('')
  const [uuidOut, setUuidOut] = useState('')
  const [error, setError] = useState('')

  async function wrap(fn: () => Promise<void>) {
    setError('')
    try {
      await fn()
    } catch (e) {
      setError((e as Error).message || '失败')
    }
  }

  return (
    <div className="stack">
      <h1>工具</h1>
      {error ? <p className="error">{error}</p> : null}

      <section className="tool-panel">
        <h2>JSON</h2>
        <textarea rows={5} value={jsonIn} onChange={(e) => setJsonIn(e.target.value)} />
        <div className="actions">
          <button type="button" onClick={() => void wrap(async () => setJsonOut((await runJSON(jsonIn, 'format')).result))}>
            格式化
          </button>
          <button type="button" onClick={() => void wrap(async () => setJsonOut((await runJSON(jsonIn, 'minify')).result))}>
            压缩
          </button>
          <button type="button" onClick={() => void wrap(async () => { await runJSON(jsonIn, 'validate'); setJsonOut('valid') })}>
            校验
          </button>
        </div>
        <pre>{jsonOut}</pre>
      </section>

      <section className="tool-panel">
        <h2>时间戳</h2>
        <input value={tsIn} onChange={(e) => setTsIn(e.target.value)} />
        <div className="actions">
          <button type="button" onClick={() => void wrap(async () => setTsOut((await runTimestamp(tsIn, 'from_unix')).result))}>
            Unix → 日期
          </button>
          <button type="button" onClick={() => void wrap(async () => setTsOut((await runTimestamp(tsIn, 'to_unix')).result))}>
            日期 → Unix
          </button>
        </div>
        <pre>{tsOut}</pre>
      </section>

      <section className="tool-panel">
        <h2>Base64</h2>
        <textarea rows={3} value={b64In} onChange={(e) => setB64In(e.target.value)} />
        <div className="actions">
          <button type="button" onClick={() => void wrap(async () => setB64Out((await runBase64(b64In, 'encode')).result))}>
            编码
          </button>
          <button type="button" onClick={() => void wrap(async () => setB64Out((await runBase64(b64In, 'decode')).result))}>
            解码
          </button>
        </div>
        <pre>{b64Out}</pre>
      </section>

      <section className="tool-panel">
        <h2>UUID</h2>
        <button type="button" onClick={() => void wrap(async () => setUuidOut((await runUUID()).result))}>
          生成
        </button>
        <pre>{uuidOut}</pre>
      </section>
    </div>
  )
}
