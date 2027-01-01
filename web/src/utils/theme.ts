import { computed, ref } from 'vue'
import { darkTheme, useOsTheme } from 'naive-ui'

export type ThemePreference = 'auto' | 'light' | 'dark'

const STORAGE_KEY = 'fragpanel-theme'

function readPreference(): ThemePreference {
  try {
    const value = localStorage.getItem(STORAGE_KEY)
    if (value === 'light' || value === 'dark' || value === 'auto') return value
  } catch {
    // Private mode / storage disabled: fall back to following the system.
  }
  return 'auto'
}

/** Persisted preference; 'auto' follows the OS via Naive's useOsTheme. */
export const themePreference = ref<ThemePreference>(readPreference())

export function cycleThemePreference() {
  themePreference.value =
    themePreference.value === 'auto'
      ? 'dark'
      : themePreference.value === 'dark'
        ? 'light'
        : 'auto'
  try {
    localStorage.setItem(STORAGE_KEY, themePreference.value)
  } catch {
    // Non-fatal: the choice still applies for this session.
  }
}

export const THEME_PREFERENCE_LABELS: Record<ThemePreference, string> = {
  auto: '跟随系统',
  light: '浅色',
  dark: '深色',
}

/** Call once in App.vue (needs a component setup context for useOsTheme). */
export function usePanelTheme() {
  const osTheme = useOsTheme()
  const isDark = computed(
    () =>
      themePreference.value === 'dark' ||
      (themePreference.value === 'auto' && osTheme.value === 'dark'),
  )
  const theme = computed(() => (isDark.value ? darkTheme : null))
  return { theme, isDark }
}
