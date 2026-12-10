import { afterEach,describe,expect,it } from 'vitest'
import { useChartTheme } from '../useChartTheme'
import { setTheme } from '../useTheme'
afterEach(()=>{document.documentElement.style.removeProperty('--studio-ink-secondary');setTheme('light')})
describe('reactive chart theme',()=>{
  it('updates open chart colors when the shared theme changes',()=>{
    setTheme('light')
    document.documentElement.style.setProperty('--studio-ink-secondary','#4a4c44')
    const palette=useChartTheme()
    expect(palette.value.text).toBe('#4a4c44')
    document.documentElement.style.setProperty('--studio-ink-secondary','#c2c3b8')
    setTheme('dark')
    expect(palette.value.text).toBe('#c2c3b8')
    expect(palette.value.surface).toBe('#22241f')
  })
})
