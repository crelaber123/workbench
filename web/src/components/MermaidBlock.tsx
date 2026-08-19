import { useEffect, useId, useState } from 'react'
import { currentTheme, mermaidThemeFor } from '../lib/themes'

type Props = {
  chart: string
}

let mermaidReady: Promise<typeof import('mermaid').default> | null = null
let lastMermaidTheme: 'default' | 'dark' | null = null

function loadMermaid(theme: 'default' | 'dark') {
  if (!mermaidReady) {
    mermaidReady = import('mermaid').then((m) => m.default)
  }
  return mermaidReady.then((mermaid) => {
    if (lastMermaidTheme !== theme) {
      mermaid.initialize({
        startOnLoad: false,
        theme,
        securityLevel: 'strict',
        suppressErrorRendering: true,
      })
      lastMermaidTheme = theme
    }
    return mermaid
  })
}

export default function MermaidBlock({ chart }: Props) {
  const reactId = useId().replace(/:/g, '')
  const [svg, setSvg] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [uiTheme, setUiTheme] = useState(currentTheme)

  useEffect(() => {
    const onTheme = () => setUiTheme(currentTheme())
    window.addEventListener('workbench:theme', onTheme)
    return () => window.removeEventListener('workbench:theme', onTheme)
  }, [])

  useEffect(() => {
    let cancelled = false
    const source = chart.trim()
    if (!source) {
      setLoading(false)
      setError('空的 Mermaid 图')
      setSvg('')
      return
    }

    setLoading(true)
    setError('')
    setSvg('')

    void (async () => {
      try {
        const mermaid = await loadMermaid(mermaidThemeFor(uiTheme))
        const id = `mermaid-${reactId}-${Math.random().toString(36).slice(2, 8)}`
        const { svg: rendered } = await mermaid.render(id, source)
        if (!cancelled) {
          setSvg(rendered)
          setError('')
        }
      } catch (e) {
        if (!cancelled) {
          setSvg('')
          setError((e as Error).message || 'Mermaid 渲染失败')
        }
      } finally {
        if (!cancelled) setLoading(false)
      }
    })()

    return () => {
      cancelled = true
    }
  }, [chart, reactId, uiTheme])

  if (loading) {
    return <p className="muted mermaid-status">图表渲染中…</p>
  }

  if (error) {
    return (
      <div className="mermaid-error">
        <p className="error">Mermaid 渲染失败：{error}</p>
        <details>
          <summary>查看源码</summary>
          <pre>
            <code>{chart}</code>
          </pre>
        </details>
      </div>
    )
  }

  return (
    <div
      className="mermaid-diagram"
      role="img"
      aria-label="Mermaid 图表"
      dangerouslySetInnerHTML={{ __html: svg }}
    />
  )
}
