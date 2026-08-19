import { getAuthUser } from './auth'
import { applyTheme, isThemeId, type ThemeId } from './themes'

const LEGACY_PREFS_KEY = 'workbench.prefs'

export type WorkbenchPrefs = {
  title: string
  subtitle: string
  theme: ThemeId
}

const DEFAULTS: WorkbenchPrefs = {
  title: 'Workbench',
  subtitle: 'Personal OS',
  theme: 'default',
}

function prefsKey(): string {
  const u = getAuthUser()?.username
  return u ? `workbench.prefs.${u}` : LEGACY_PREFS_KEY
}

function parsePrefs(raw: string | null): WorkbenchPrefs {
  if (!raw) return { ...DEFAULTS }
  try {
    const parsed = JSON.parse(raw) as Partial<WorkbenchPrefs>
    return {
      title: (parsed.title || DEFAULTS.title).trim() || DEFAULTS.title,
      subtitle: (parsed.subtitle ?? DEFAULTS.subtitle).trim(),
      theme: isThemeId(parsed.theme) ? parsed.theme : DEFAULTS.theme,
    }
  } catch {
    return { ...DEFAULTS }
  }
}

export function loadPrefs(): WorkbenchPrefs {
  const key = prefsKey()
  const raw = localStorage.getItem(key)
  if (raw) return parsePrefs(raw)
  // migrate legacy key once per user
  if (key !== LEGACY_PREFS_KEY) {
    const legacy = localStorage.getItem(LEGACY_PREFS_KEY)
    if (legacy) {
      const prefs = parsePrefs(legacy)
      localStorage.setItem(key, JSON.stringify(prefs))
      return prefs
    }
  }
  return { ...DEFAULTS }
}

export function savePrefs(prefs: WorkbenchPrefs) {
  const next: WorkbenchPrefs = {
    title: prefs.title.trim() || DEFAULTS.title,
    subtitle: prefs.subtitle.trim(),
    theme: isThemeId(prefs.theme) ? prefs.theme : DEFAULTS.theme,
  }
  localStorage.setItem(prefsKey(), JSON.stringify(next))
  // Keep guest/login page theme+brand in sync
  if (prefsKey() !== LEGACY_PREFS_KEY) {
    localStorage.setItem(LEGACY_PREFS_KEY, JSON.stringify(next))
  }
  window.dispatchEvent(new CustomEvent('workbench:prefs', { detail: next }))
  return next
}

export function applyDocumentTitle(title: string) {
  document.title = title || DEFAULTS.title
}

/** Apply stored theme before first paint when possible. */
export function bootstrapTheme() {
  applyTheme(loadPrefs().theme)
}
