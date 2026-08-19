import { useEffect, useState } from 'react'
import { createPortal } from 'react-dom'
import { openExternalURL } from '../lib/clipboard'
import { previewFavorite, type FavoritePreview } from '../api/favorite'

type Props = {
  favoriteId: number
  url: string
  title?: string
  onClose: () => void
}

/** iPhone 16 逻辑分辨率（CSS px） */
const DEVICE_W = 393
const DEVICE_H = 852

export default function PhonePreview({ favoriteId, url, title, onClose }: Props) {
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [data, setData] = useState<FavoritePreview | null>(null)

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      window.removeEventListener('keydown', onKey)
      document.body.style.overflow = prev
    }
  }, [onClose])

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    setData(null)
    void previewFavorite(favoriteId)
      .then((d) => {
        if (!cancelled) setData(d)
      })
      .catch((e) => {
        if (!cancelled) setError((e as Error).message || '预览失败')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [favoriteId])

  const node = (
    <div className="phone-preview-backdrop" role="presentation" onClick={onClose}>
      <div
        className="phone-preview-stage"
        role="dialog"
        aria-modal="true"
        aria-label="手机预览"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="phone-preview-tools">
          <button
            type="button"
            className="phone-preview-tool"
            title="浏览器打开"
            aria-label="浏览器打开"
            onClick={() => void openExternalURL(url)}
          >
            <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
              <path
                fill="currentColor"
                d="M14 3h7v7h-2V6.41l-9.29 9.3-1.42-1.42 9.3-9.29H14V3zM5 5h6v2H7v10h10v-4h2v6H5V5z"
              />
            </svg>
          </button>
          <button
            type="button"
            className="phone-preview-tool"
            title="关闭（Esc）"
            aria-label="关闭"
            onClick={onClose}
          >
            <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
              <path
                fill="currentColor"
                d="M18.3 5.71 12 12.01l-6.29-6.3-1.42 1.42L10.59 13.4l-6.3 6.29 1.42 1.42L12 14.83l6.29 6.28 1.42-1.42-6.3-6.29 6.3-6.29z"
              />
            </svg>
          </button>
        </div>

        <div className="iphone16">
          <div className="iphone16-shell">
            <div className="iphone16-btn iphone16-btn-silent" aria-hidden="true" />
            <div className="iphone16-btn iphone16-btn-vol-up" aria-hidden="true" />
            <div className="iphone16-btn iphone16-btn-vol-down" aria-hidden="true" />
            <div className="iphone16-btn iphone16-btn-power" aria-hidden="true" />

            <div className="iphone16-glass">
              <div className="iphone16-island" aria-hidden="true" />

              <div className="iphone16-screen">
                <div className="iphone16-scaler" style={{ width: DEVICE_W, height: DEVICE_H }}>
                  <div className="iphone16-reader">
                    {loading ? <p className="iphone16-reader-status">正在抓取正文…</p> : null}
                    {!loading && error ? <p className="iphone16-reader-status error">{error}</p> : null}
                    {!loading && !error && data ? (
                      <>
                        <h1 className="iphone16-reader-title">{data.title || title || '未命名'}</h1>
                        {data.coverUrl ? (
                          <img
                            className="iphone16-reader-cover"
                            src={
                              data.coverUrl.startsWith('http')
                                ? `/api/media/proxy?u=${encodeURIComponent(data.coverUrl)}`
                                : data.coverUrl
                            }
                            alt=""
                          />
                        ) : null}
                        <div
                          className="iphone16-reader-body"
                          dangerouslySetInnerHTML={{ __html: data.html }}
                        />
                      </>
                    ) : null}
                  </div>
                </div>
              </div>

              <div className="iphone16-home" aria-hidden="true">
                <span className="iphone16-home-bar" />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )

  return createPortal(node, document.body)
}
