import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import Heatmap from '../UsageActivityHeatmap.vue'
import type { TrendDataPoint } from '@/types'

const row = (date: string, total_tokens: number) => ({ date, total_tokens, requests: 1 } as TrendDataPoint)
it('aggregates the supplied filtered hours by day and week, and excludes days outside the filter', async () => {
  const wrapper = mount(Heatmap, {
    props: { start: '2026-11-23', end: '2026-11-25', loading: false,
      trend: [row('2026-11-22', 100000), row('2026-11-23T10:00', 8), row('2026-11-23T11:00', 4), row('2026-11-25', 4)] },
    global: { plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })] }
  })
  const cells = () => wrapper.findAll('.activity-cells i')
  expect(cells()).toHaveLength(371)
  expect(cells().filter(c => c.attributes('data-level') !== '-1')).toHaveLength(3)
  expect(wrapper.get('.activity-cells i[title="2026-11-23 · 12 Token"]').attributes('data-level')).toBe('4')
  expect(wrapper.get('.activity-cells i[title="2026-11-24 · 0 Token"]').attributes('data-level')).toBe('0')
  await wrapper.findAll('button')[1].trigger('click')
  expect(cells()).toHaveLength(53)
  expect(cells().find(c => c.attributes('data-level') === '4')?.attributes('title')).toContain('16 Token')
  await wrapper.findAll('button')[2].trigger('click')
  expect(wrapper.get('.activity-cells i[title="2026-11-24 · 12 Token"]').exists()).toBe(true)
  await wrapper.setProps({ trend: [] })
  expect(wrapper.findAll('.activity-cells i[data-level="0"]')).toHaveLength(3)
  wrapper.unmount()
})
