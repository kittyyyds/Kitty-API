import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import MonitorStatusCards from '../MonitorStatusCards.vue'
import type { MonitorCoverage, MonitorMatrixRow } from '@/api/channelMonitorV2'
import { getMatrix } from '@/api/channelMonitorV2'

vi.mock('@/api/channelMonitorV2', async original => ({
  ...await original<typeof import('@/api/channelMonitorV2')>(),
  getMatrix: vi.fn(async () => ({ items: [] })),
}))

vi.mock('vue-i18n', async (importOriginal) => ({ ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string, values?: Record<string, unknown>) => key + (values ? ' ' + Object.values(values).join(' ') : ''), locale: ref('zh-CN') }) }))
it('orders platform filters and the combined card grid by the configured display order', () => {
  const row = (platform: string) => ({
    platform, group_id: 1, group_name: platform,
    metrics: { has_samples: false, request_count: 0, cache_rate: 0, error_rate: 0, ttft: { p50_ms: null } },
    health: { overall: 'unknown' }, buckets: [],
  }) as MonitorMatrixRow
  const wrapper = mount(MonitorStatusCards, {
    props: { items: [row('openai'), row('deepseek'), row('kimi')], platformOrder: ['kimi', 'deepseek', 'openai'], countdown: 1, loading: false, now: Date.now() },
    global: { stubs: { ProviderIcon: true } },
  })
  expect(wrapper.findAll('[data-platform]').map((button) => button.attributes('data-platform'))).toEqual(['all', 'kimi', 'deepseek', 'openai'])
  expect(wrapper.findAll('[data-testid="monitor-card-grid"]')).toHaveLength(1)
  expect(wrapper.findAll('[data-testid="monitor-group-card"] h3').map(card => card.text())).toEqual(['kimi', 'deepseek', 'openai'])
  wrapper.unmount()
})

it('renders platform groups, three passive metrics and observed-only candy bars', () => {
  const now = Date.parse('2026-09-28T01:00:00Z')
  const row = { platform: 'openai', group_id: 7, group_name: 'Group One', group_rate_multiplier: 0.2,
    metrics: { has_samples: true, has_cache_samples: true, request_count: 0, success_rate: 0.999, cache_rate: 0.837, error_rate: 0.001, duration: { avg_ms: 15000 }, ttft: { p50_ms: 100 } },
    health: { overall: 'healthy', error_rate: 'healthy' }, buckets: [],
    candy: { model: 'model', reasoning_effort: 'medium', interval_minutes: 1, results: [{ checked_at: '2026-09-28T00:59:00Z', verdict: 'incorrect', latency_ms: 50 }] },
  } as MonitorMatrixRow
  const wrapper = mount(MonitorStatusCards, { props: { items: [row], countdown: 32, loading: false, now }, global: { stubs: { ProviderIcon: true } } })
  expect(wrapper.text()).toContain('Group One')
  expect(wrapper.text()).toContain('83.70%')
  expect(wrapper.text()).toContain('99.90%')
  expect(wrapper.text()).toContain('15.00s')
  expect(wrapper.text()).toContain('channelMonitorV2.candy.states.incorrect')
  expect(wrapper.findAll('[data-testid="candy-history-bar"]')).toHaveLength(1)
  expect(wrapper.find('[data-testid="candy-history-bar"]').classes()).toContain('bg-amber-400')
  wrapper.unmount()
})

it('does not show zero traffic as 100 percent availability or invent candy records', () => {
  const row = { platform: 'openai', group_id: 7, group_name: 'No samples', metrics: { has_samples: false, request_count: 0, cache_rate: 0, error_rate: 0, ttft: { p50_ms: null } }, health: { overall: 'unknown' }, buckets: [], candy: { model: 'model', reasoning_effort: 'medium', interval_minutes: 1, results: [] } } as unknown as MonitorMatrixRow
  const wrapper = mount(MonitorStatusCards, { props: { items: [row], countdown: 32, loading: false, now: Date.now() }, global: { stubs: { ProviderIcon: true } } })
  expect(wrapper.text()).not.toContain('100.0%')
  expect(wrapper.text()).toContain('channelMonitorV2.candy.waiting')
  expect(wrapper.findAll('[data-testid="candy-history-bar"]')).toHaveLength(0)
  wrapper.unmount()
})

const mounted: ReturnType<typeof mount>[] = []
afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount()
  vi.useRealTimers()
  document.body.innerHTML = ''
})

function hoverFixture() {
  const metrics = { has_samples: true, request_count: 0, success_rate: 0.99, has_cache_samples: true, cache_rate: 0.881, error_rate: 0, duration: { avg_ms: 12345 }, ttft: { p50_ms: 8000 } }
  const row = {
    platform: 'openai', group_id: 7, group_name: 'Demo group', metrics,
    health: { overall: 'healthy', error_rate: 'healthy' },
    buckets: [
      { bucket_start: '2026-09-28T00:00:00Z', metrics, health: { overall: 'healthy' } },
      { bucket_start: '2026-09-28T01:00:00Z', metrics: { ...metrics, cache_rate: 0.5, error_rate: 0.25, ttft: { p50_ms: null } }, health: { overall: 'warning' } },
    ],
    candy: { model: 'demo', reasoning_effort: 'medium', interval_minutes: 1, results: [{ checked_at: '2026-09-28T00:59:00Z', verdict: 'error', latency_ms: 1500 }] },
  } as MonitorMatrixRow
  const coverage = { requested_start: '2026-09-28T00:00:00Z', requested_end: '2026-09-29T00:00:00Z', bucket_seconds: 3600, data_through: '2026-09-28T23:59:00Z' } as MonitorCoverage
  const wrapper = mount(MonitorStatusCards, { attachTo: document.body, props: { items: [row], coverage, countdown: 32, loading: false, now: Date.now() }, global: { stubs: { ProviderIcon: true } } })
  mounted.push(wrapper)
  return { wrapper, row }
}
const tooltip = () => document.querySelector<HTMLElement>('[role="tooltip"]')

it('renders the deployed hourly history with real gaps and success-rate titles', () => {
  const { wrapper } = hoverFixture()
  const slots = wrapper.findAll('[data-testid="reference-24h-timeline"] [role="img"]')
  expect(slots).toHaveLength(24)
  expect(slots[0].attributes('data-state')).toBe('healthy')
  expect(slots[0].attributes('title')).toContain('99.00%')
  expect(slots[2].attributes('data-state')).toBe('unknown')
  expect(slots[2].attributes('style')).toContain('background-color: transparent')
  expect(slots[2].attributes('title')).toContain('暂无可用成功率')
  expect(wrapper.get('[data-testid="reference-status-legend"]').text()).toContain('无数据')
})

it('supports keyboard focus, Escape, touch-style clicks and outside dismissal', async () => {
  const { wrapper } = hoverFixture()
  const bar = wrapper.find('[data-testid="candy-history-bar"]')
  await bar.trigger('focus')
  expect(tooltip()).not.toBeNull()
  document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
  await wrapper.vm.$nextTick()
  expect(tooltip()).toBeNull()
  await bar.trigger('click')
  expect(tooltip()).not.toBeNull()
  document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }))
  await wrapper.vm.$nextTick()
  expect(tooltip()).toBeNull()
})

it('keeps details open when entering or scrolling the tooltip and closes on leave', async () => {
  vi.useFakeTimers()
  const { wrapper } = hoverFixture()
  const bar = wrapper.find('[data-testid="candy-history-bar"]')
  await bar.trigger('mouseenter')
  await bar.trigger('mouseleave')
  tooltip()!.dispatchEvent(new MouseEvent('mouseenter'))
  await vi.advanceTimersByTimeAsync(150)
  expect(tooltip()).not.toBeNull()
  tooltip()!.querySelector('[data-testid="monitor-card-tooltip-content"]')!.dispatchEvent(new Event('scroll'))
  expect(tooltip()).not.toBeNull()
  tooltip()!.dispatchEvent(new MouseEvent('mouseleave'))
  await vi.advanceTimersByTimeAsync(150)
  expect(tooltip()).toBeNull()
})

it('dismisses stale details when data changes or the viewport moves', async () => {
  const { wrapper, row } = hoverFixture()
  const bar = wrapper.find('[data-testid="candy-history-bar"]')
  await bar.trigger('mouseenter')
  await wrapper.setProps({ items: [{ ...row, group_name: 'Refreshed group' }] })
  expect(tooltip()).toBeNull()
  await bar.trigger('mouseenter')
  window.dispatchEvent(new Event('resize'))
  await wrapper.vm.$nextTick()
  expect(tooltip()).toBeNull()
  await bar.trigger('mouseenter')
  window.dispatchEvent(new Event('scroll'))
  await wrapper.vm.$nextTick()
  expect(tooltip()).toBeNull()
})

it('shows candy time, verdict and duration, rendering an authorized preview only as text', async () => {
  const { wrapper, row } = hoverFixture()
  const result = row.candy!.results[0]
  await wrapper.find('[data-testid="candy-history-bar"]').trigger('mouseenter')
  expect(tooltip()?.textContent).toContain('channelMonitorV2.candy.states.error')
  expect(tooltip()?.textContent).toContain('1.5s')
  const preview = '<img src=x onerror=alert(1)>'
  await wrapper.setProps({ items: [{ ...row, candy: { ...row.candy!, results: [{ ...result, answer_preview: preview }] } }] })
  await wrapper.find('[data-testid="candy-history-bar"]').trigger('mouseenter')
  expect(tooltip()?.textContent).toContain(preview)
  expect(tooltip()?.querySelector('img')).toBeNull()
})

it('removes the teleported tooltip and pending close timer on unmount', async () => {
  vi.useFakeTimers()
  const { wrapper } = hoverFixture()
  const bar = wrapper.find('[data-testid="candy-history-bar"]')
  await bar.trigger('mouseenter')
  await bar.trigger('mouseleave')
  wrapper.unmount()
  mounted.splice(mounted.indexOf(wrapper), 1)
  expect(tooltip()).toBeNull()
  expect(vi.getTimerCount()).toBe(0)
})

it('shows the not-configured intelligence state when the group has no candy check configured', async () => {
  const { wrapper, row } = hoverFixture()
  expect(wrapper.find('[data-testid="candy-history"]').exists()).toBe(true)
  await wrapper.setProps({ items: [{ ...row, candy: undefined, candy_checks: [] }] })
  expect(wrapper.find('[data-testid="candy-history"]').exists()).toBe(true)
  expect(wrapper.find('[data-testid="candy-not-configured"]').exists()).toBe(true)
  expect(wrapper.text()).toContain('channelMonitorV2.candy.title')
  expect(wrapper.text()).toContain('channelMonitorV2.candy.disabled')
  expect(wrapper.text()).toContain('channelMonitorV2.candy.disabledHint')
  expect(wrapper.text()).not.toContain('channelMonitorV2.candy.states.correct')
  expect(wrapper.text()).not.toContain('channelMonitorV2.candy.waiting')
})

it('keeps hourly threshold colors independent of health scoring and the theme', async () => {
  const { wrapper, row } = hoverFixture()
  const buckets = [1, .98, .94].map((success_rate, index) => ({
    bucket_start: new Date(Date.UTC(2026, 8, 28, index)).toISOString(),
    metrics: { ...row.metrics, success_rate }, health: { overall: 'unknown' },
  })) as MonitorMatrixRow['buckets']
  await wrapper.setProps({ items: [{ ...row, buckets }] })
  const slots = wrapper.findAll('[data-testid="reference-24h-timeline"] [role="img"]')
  expect(slots.slice(0, 4).map(slot => slot.attributes('data-state'))).toEqual(['healthy', 'warning', 'critical', 'unknown'])
  expect(slots.slice(0, 3).map(slot => (slot.element as HTMLElement).style.backgroundColor)).toEqual(['rgb(52, 211, 153)', 'rgb(167, 243, 208)', 'rgb(251, 191, 36)'])
})

it('uses actual hourly success even below the health-score minimum sample count', async () => {
  const { wrapper, row } = hoverFixture()
  await wrapper.setProps({ items: [{ ...row, buckets: [{ bucket_start: '2026-09-28T00:00:00Z', metrics: { ...row.metrics, request_count: 3, success_requests: 0, success_rate: 0 }, health: { overall: 'unknown', minimum_sample: 50 } }] }] })
  const slots = wrapper.findAll('[data-testid="reference-24h-timeline"] [role="img"]')
  expect(slots).toHaveLength(24)
  expect(slots[0].attributes('data-state')).toBe('critical')
  expect(slots[0].attributes('title')).toContain('0.00%')
})

it('never fills real hourly gaps using sampled history outside the selected day', async () => {
  const { wrapper, row } = hoverFixture()
  const outside = { bucket_start: '2026-09-20T00:00:00Z', metrics: row.metrics, health: { overall: 'healthy' } }
  await wrapper.setProps({ items: [{ ...row, buckets: [], sample_buckets: [outside] }] })
  const slots = wrapper.findAll('[data-testid="reference-24h-timeline"] [role="img"]')
  expect(slots).toHaveLength(24)
  expect(slots.every(slot => slot.attributes('data-state') === 'unknown')).toBe(true)
  await wrapper.setProps({ coverage: undefined })
  expect(wrapper.find('[data-testid="reference-24h-timeline"]').exists()).toBe(false)
  expect(wrapper.text()).toContain('暂无历史数据')
})

it('distinguishes an enabled check awaiting its first result from a disabled check', async () => {
  const { wrapper, row } = hoverFixture()
  await wrapper.setProps({ items: [{ ...row, candy: { ...row.candy!, results: [] } }] })
  const section = wrapper.get('[data-testid="candy-history"]')
  expect(section.text()).toContain('channelMonitorV2.candy.waiting')
  expect(section.text()).toContain('channelMonitorV2.candy.states.unknown')
  expect(section.text()).not.toContain('channelMonitorV2.candy.disabled')
  expect(section.findAll('[data-testid="candy-history-bar"]')).toHaveLength(0)
})

it.each([0, 1, 99, 100, 120])('renders exactly 100 enabled-check slots for %i actual results', async (count) => {
  const { wrapper, row } = hoverFixture()
  const results = Array.from({ length: count }, (_, index) => ({ ...row.candy!.results[0], checked_at: new Date(Date.UTC(2026, 8, 29, 0, index)).toISOString() }))
  await wrapper.setProps({ items: [{ ...row, candy: { ...row.candy!, results } }] })
  const grid = wrapper.get('[data-testid="candy-history-slots"]')
  const bars = grid.findAll('[data-testid="candy-history-bar"]')
  const blanks = grid.findAll('[data-testid="candy-history-placeholder"]')
  expect(bars).toHaveLength(Math.min(count, 100))
  expect(blanks).toHaveLength(Math.max(100 - count, 0))
  expect(grid.element.children).toHaveLength(100)
  expect(grid.attributes('aria-label')).toContain(Math.min(count, 100) + ' 100')
  expect(blanks.every(blank => blank.attributes('tabindex') === undefined)).toBe(true)
  if (count > 0) {
    await bars.at(-1)!.trigger('mouseenter')
    expect(tooltip()?.textContent).toContain('channelMonitorV2.candy.states.error')
  }
})

it('shows each configured model with its own history limit', async () => {
  const { wrapper, row } = hoverFixture()
  const base = row.candy!.results[0]
  await wrapper.setProps({ now: Date.parse('2026-09-28T01:00:00Z'), items: [{ ...row, candy_checks: [
    { model: 'gpt-a', reasoning_effort: 'medium', interval_minutes: 1, history_limit: 30, results: [{ ...base, verdict: 'incorrect' }] },
    { model: 'gpt-b', reasoning_effort: 'high', interval_minutes: 5, history_limit: 30, results: [{ ...base, verdict: 'correct', checked_at: '2026-09-28T00:58:00Z' }] },
  ] }] })
  const models = wrapper.findAll('[data-testid="candy-model-history"]')
  expect(models).toHaveLength(2)
  expect(models[0].text()).toContain('gpt-a')
  expect(models[0].text()).toContain('channelMonitorV2.candy.states.incorrect')
  expect(models[1].text()).toContain('gpt-b')
  expect(models[1].find('[data-testid="candy-history-slots"]').element.children).toHaveLength(30)
  expect(wrapper.findAll('[data-testid="candy-history-bar"]')).toHaveLength(2)
})

it('reserves aligned intelligence space while retaining production card classes', () => {
  const { wrapper } = hoverFixture()
  expect(wrapper.get('[data-testid="monitor-card-grid"]').classes()).toContain('items-stretch')
  const article = wrapper.get('[data-testid="monitor-group-card"]')
  expect(article.classes()).toContain('studio-monitor-group-card')
  expect((article.element as HTMLElement).style.height).toBe('100%')
  const intelligence = wrapper.get('[data-testid="candy-history"]').element as HTMLElement
  expect(intelligence.style.minHeight).toBe('108px')
  expect(intelligence.style.maxHeight).toBe('')
})

it('opens model details in the fixed 24h period without reloading on every clock tick', async () => {
  const { wrapper, row } = hoverFixture()
  vi.mocked(getMatrix).mockClear()
  await wrapper.setProps({ filter: { range: '30d', platforms: ['openai'], groupIds: [7], models: [] } })
  await wrapper.get('[data-testid="reference-view-models"]').trigger('click')
  await flushPromises()
  expect(getMatrix).toHaveBeenCalledOnce()
  expect(getMatrix).toHaveBeenCalledWith(expect.objectContaining({ range: '24h', groupIds: [row.group_id] }), 'platform_group_model', false, expect.any(AbortSignal))
  for (const offset of [1000, 2000, 3000]) await wrapper.setProps({ now: Date.now() + offset })
  await flushPromises()
  expect(getMatrix).toHaveBeenCalledOnce()
})
