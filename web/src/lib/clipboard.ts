declare global {
  interface Window {
    nativeReadClipboard?: () => Promise<string> | string
    nativeWriteClipboard?: (text: string) => Promise<void> | void
    nativeOpenURL?: (url: string) => Promise<void> | void
    workbenchPasteClipboard?: (target?: Element | null) => Promise<string>
  }
}

export async function readWorkbenchClipboard(): Promise<string> {
  if (typeof window.nativeReadClipboard === 'function') {
    const v = await window.nativeReadClipboard()
    return String(v ?? '')
  }
  if (navigator.clipboard?.readText) {
    return await navigator.clipboard.readText()
  }
  throw new Error('当前环境无法读取剪贴板')
}

export async function openExternalURL(url: string): Promise<void> {
  const u = String(url || '').trim()
  if (!u) return
  if (typeof window.nativeOpenURL === 'function') {
    await window.nativeOpenURL(u)
    return
  }
  window.open(u, '_blank', 'noopener,noreferrer')
}
