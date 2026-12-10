import { computed } from 'vue'
import { useTheme } from './useTheme'

export function useChartTheme() {
  const { isDark } = useTheme()
  return computed(() => {
    const dark = isDark.value
    const style = typeof document === 'undefined' ? null : getComputedStyle(document.documentElement)
    const token = (name: string, fallback: string) => style?.getPropertyValue(name).trim() || fallback
    return {
      text: token('--studio-ink-secondary', dark ? '#c2c3b8' : '#4a4c44'),
      grid: token('--studio-line', dark ? '#363930' : '#deded5'),
      surface: token('--studio-surface', dark ? '#22241f' : '#fffefa'),
      ink: token('--studio-ink', dark ? '#ecece2' : '#20211d'),
    }
  })
}
