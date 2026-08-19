export type ThemeId =
  | 'default'
  | 'dark'
  | 'forest'
  | 'sand'
  | 'violet'
  | 'graphite'
  | 'sunrise'
  | 'cyan'
  | 'rose'
  | 'ink'
  | 'sakura'
  | 'amber'
  | 'glacier'
  | 'matcha'
  | 'coral'
  | 'dusk'
  | 'starnight'

export type ThemeOption = {
  id: ThemeId
  label: string
  /** preview swatches: accent, bg, panel */
  swatches: [string, string, string]
  mermaid: 'default' | 'dark'
}

export const THEME_OPTIONS: ThemeOption[] = [
  { id: 'default', label: '默认蓝', swatches: ['#0d8cff', '#f4f8fc', '#ffffff'], mermaid: 'default' },
  { id: 'dark', label: '暗色', swatches: ['#5eb1ff', '#12171f', '#1a222e'], mermaid: 'dark' },
  { id: 'forest', label: '墨绿', swatches: ['#1f8a5b', '#eef6f1', '#ffffff'], mermaid: 'default' },
  { id: 'sand', label: '暖砂', swatches: ['#c2783b', '#f7f1e8', '#fffcf7'], mermaid: 'default' },
  { id: 'violet', label: '紫罗兰', swatches: ['#7c5cbf', '#f5f2fa', '#ffffff'], mermaid: 'default' },
  { id: 'graphite', label: '石墨灰', swatches: ['#8b9bb0', '#1c1e22', '#262a30'], mermaid: 'dark' },
  { id: 'sunrise', label: '日出橙', swatches: ['#e85c2e', '#fff6f0', '#ffffff'], mermaid: 'default' },
  { id: 'cyan', label: '青瓷', swatches: ['#0d9ea3', '#eef8f8', '#ffffff'], mermaid: 'default' },
  { id: 'rose', label: '玫瑰', swatches: ['#c45b7a', '#faf0f3', '#ffffff'], mermaid: 'default' },
  { id: 'ink', label: '水墨', swatches: ['#c8c4b8', '#161616', '#222222'], mermaid: 'dark' },
  { id: 'sakura', label: '樱粉', swatches: ['#e891b0', '#fff5f8', '#ffffff'], mermaid: 'default' },
  { id: 'amber', label: '琥珀', swatches: ['#d4a017', '#fbf6e8', '#ffffff'], mermaid: 'default' },
  { id: 'glacier', label: '冰川', swatches: ['#4aa3d9', '#eef7fc', '#ffffff'], mermaid: 'default' },
  { id: 'matcha', label: '抹茶', swatches: ['#7cb342', '#f3f8ec', '#ffffff'], mermaid: 'default' },
  { id: 'coral', label: '珊瑚', swatches: ['#ff7043', '#fff3f0', '#ffffff'], mermaid: 'default' },
  { id: 'dusk', label: '暮色', swatches: ['#7e57c2', '#f4f0fa', '#ffffff'], mermaid: 'default' },
  { id: 'starnight', label: '星夜', swatches: ['#7986cb', '#14182a', '#1c2238'], mermaid: 'dark' },
]

const IDS = new Set(THEME_OPTIONS.map((t) => t.id))

export function isThemeId(v: unknown): v is ThemeId {
  return typeof v === 'string' && IDS.has(v as ThemeId)
}

export function applyTheme(theme: ThemeId) {
  document.documentElement.dataset.theme = theme
  window.dispatchEvent(new CustomEvent('workbench:theme', { detail: theme }))
}

export function currentTheme(): ThemeId {
  const raw = document.documentElement.dataset.theme
  return isThemeId(raw) ? raw : 'default'
}

export function mermaidThemeFor(theme: ThemeId): 'default' | 'dark' {
  return THEME_OPTIONS.find((t) => t.id === theme)?.mermaid ?? 'default'
}
