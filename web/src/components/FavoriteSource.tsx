import type { ReactNode } from 'react'

export const SOURCE_LABEL: Record<string, string> = {
  douyin: '抖音',
  wechat: '微信',
  xhs: '小红书',
  web: '网页',
  unknown: '未知',
}

function sourceLabel(source: string) {
  return SOURCE_LABEL[source] || source || '未知'
}

type Props = {
  source: string
  /** 是否在图标旁显示文字，默认仅图标 */
  withLabel?: boolean
  className?: string
}

function IconSvg({ children }: { children: ReactNode }) {
  return (
    <svg className="source-icon-svg" viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">
      {children}
    </svg>
  )
}

function SourceGlyph({ source }: { source: string }) {
  switch (source) {
    case 'douyin':
      // 音符：贴近抖音印象
      return (
        <IconSvg>
          <path
            fill="currentColor"
            d="M17.5 4.2c.8 1.5 2.1 2.6 3.7 3.1v2.6c-1.5-.3-2.9-.9-4.1-1.8v6.6c0 3.3-2.7 6-6 6s-6-2.7-6-6 2.7-6 6-6c.4 0 .8 0 1.2.1v2.7c-.4-.1-.8-.2-1.2-.2-1.8 0-3.3 1.5-3.3 3.3s1.5 3.3 3.3 3.3 3.3-1.5 3.3-3.3V4.2h3.1z"
          />
        </IconSvg>
      )
    case 'wechat':
      return (
        <IconSvg>
          <path
            fill="currentColor"
            d="M9.5 4C5.9 4 3 6.5 3 9.6c0 1.8 1 3.4 2.6 4.5l-.6 2.2 2.4-1.2c.7.2 1.4.3 2.1.3.2 0 .5 0 .7 0-.1-.4-.2-.8-.2-1.2 0-2.9 2.7-5.3 6-5.3.2 0 .5 0 .7.1C16.1 5.8 13.1 4 9.5 4zm-2.2 3.2c.5 0 .8.4.8.8s-.4.8-.8.8-.8-.4-.8-.8.4-.8.8-.8zm4.4 0c.5 0 .8.4.8.8s-.4.8-.8.8-.8-.4-.8-.8.4-.8.8-.8z"
          />
          <path
            fill="currentColor"
            d="M20.5 12.2c0-2.5-2.4-4.5-5.3-4.5s-5.3 2-5.3 4.5 2.4 4.5 5.3 4.5c.6 0 1.2-.1 1.8-.3l2.1 1-.5-1.9c1.2-.9 1.9-2.1 1.9-3.3zm-7.1-.8c-.3 0-.6-.3-.6-.6s.3-.6.6-.6.6.3.6.6-.3.6-.6.6zm3.6 0c-.3 0-.6-.3-.6-.6s.3-.6.6-.6.6.3.6.6-.3.6-.6.6z"
          />
        </IconSvg>
      )
    case 'xhs':
      // 书本：小红书印象
      return (
        <IconSvg>
          <path
            fill="currentColor"
            d="M6 3.5h9.2c1.2 0 2.2 1 2.2 2.2v12.6c0 .9-.7 1.7-1.6 1.7H7.8c-1.2 0-2.2-1-2.2-2.2V5.3c0-1 .8-1.8 1.8-1.8h-.4zm1.8 2.2v11.8c0 .2.2.4.4.4h8.2V5.7c0-.2-.2-.4-.4-.4H8.2c-.2 0-.4.2-.4.4zm1.5 2.1h5.8v1.6H9.3V7.8zm0 3.2h5.8v1.6H9.3v-1.6zm0 3.2h3.8v1.6H9.3v-1.6z"
          />
        </IconSvg>
      )
    case 'web':
      return (
        <IconSvg>
          <path
            fill="currentColor"
            d="M12 2a10 10 0 100 20 10 10 0 000-20zm7.9 9h-3.2a15.4 15.4 0 00-1.3-5 8.1 8.1 0 014.5 5zM12 4c.9 0 2.3 1.8 3.1 5H8.9C9.7 5.8 11.1 4 12 4zM4.1 13h3.2c.2 1.8.7 3.5 1.3 5A8.1 8.1 0 014.1 13zm3.2-2H4.1a8.1 8.1 0 014.5-5 15.4 15.4 0 00-1.3 5zm1.6 0h6.2c-.3 1.9-.9 3.7-1.7 5H9.6c-.8-1.3-1.4-3.1-1.7-5zm6.2 2H9.6c.3 1.9.9 3.7 1.7 5h1.4c.8-1.3 1.4-3.1 1.7-5zm.7 5a15.4 15.4 0 001.3-5h3.2a8.1 8.1 0 01-4.5 5z"
          />
        </IconSvg>
      )
    default:
      return (
        <IconSvg>
          <path
            fill="currentColor"
            d="M12 2a10 10 0 100 20 10 10 0 000-20zm1 15h-2v-2h2v2zm1.1-6.3-.9.9c-.5.5-.8 1-.9 1.7H10.2v-.5c0-.8.3-1.5.9-2.1l1.2-1.3c.3-.3.5-.7.5-1.1 0-.8-.7-1.5-1.5-1.5S9.8 7.5 9.8 8.3H7.9c0-1.9 1.5-3.4 3.4-3.4s3.4 1.5 3.4 3.4c0 .8-.3 1.5-.8 2.1z"
          />
        </IconSvg>
      )
  }
}

/** 收藏来源图标（带悬停文案） */
export default function FavoriteSource({ source, withLabel, className }: Props) {
  const key = source || 'unknown'
  const label = sourceLabel(key)
  return (
    <span
      className={`source-badge source-${key}${withLabel ? ' with-label' : ''}${className ? ` ${className}` : ''}`}
      title={label}
      aria-label={label}
    >
      <SourceGlyph source={key} />
      {withLabel ? <span className="source-badge-label">{label}</span> : null}
    </span>
  )
}
