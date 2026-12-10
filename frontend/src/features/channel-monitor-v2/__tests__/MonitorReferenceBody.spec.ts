import { afterEach, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import type { MonitorCoverage, MonitorMatrixRow } from '@/api/channelMonitorV2'
import MonitorReferenceBody from '../MonitorReferenceBody.vue'

const locale = ref('zh-CN')
vi.mock('vue-i18n', async (original) => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ locale }),
}))
const coverage = {
  requested_start: '2026-12-09T00:00:00Z', requested_end: '2026-12-10T00:00:00Z',
  bucket_seconds: 3600, data_through: '2026-12-09T23:59:00Z',
} as MonitorCoverage
const row = {
  platform: 'openai', group_id: 44, group_name: 'Production group',
  metrics: {
    has_samples: true, request_count: 0, success_rate: .8, error_rate: .01,
    has_cache_samples: true, cache_rate: .7, duration: { avg_ms: 12345 }, ttft: { p50_ms: 100 },
  }, health: { overall: 'critical' }, buckets: [],
} as unknown as MonitorMatrixRow
const wrappers: ReturnType<typeof mount>[] = []
function render() {
  const wrapper = mount(MonitorReferenceBody, { props: { row, coverage } })
  wrappers.push(wrapper)
  return wrapper
}
afterEach(() => {
  wrappers.splice(0).forEach(wrapper => wrapper.unmount())
  locale.value = 'zh-CN'
})

it('renders average total duration, actual success and sampled cache over 24 hours', () => {
  const wrapper = render()
  expect(wrapper.findAll('dd').map(metric => metric.text())).toEqual(['12.35s', '80.00%', '70.00%'])
  expect(wrapper.findAll('dt').map(metric => metric.text())).toEqual(['平均延迟', '成功率', '缓存命中率'])
  expect(wrapper.text()).toContain('近 1440 分钟')
  expect(wrapper.get('time').attributes('datetime')).toBe(coverage.data_through)
  expect(wrapper.findAll('dd').every(metric => metric.classes().includes('font-mono'))).toBe(true)
})

it('remains reactive across polls and preserves genuine zero values', async () => {
  const wrapper = render()
  await wrapper.setProps({ row: { ...row, metrics: {
    ...row.metrics, success_rate: 0, cache_rate: 0, duration: { ...row.metrics.duration, avg_ms: 0 },
  } } as MonitorMatrixRow })
  expect(wrapper.findAll('dd').map(metric => metric.text())).toEqual(['0.00s', '0.00%', '0.00%'])
})

it('renders unknown metrics honestly without deriving success from ignored errors', async () => {
  const wrapper = render()
  await wrapper.setProps({ row: { ...row, metrics: {
    ...row.metrics, has_samples: false, has_cache_samples: false, request_count: 0,
    success_rate: undefined, cache_rate_denominator: 0, cache_rate_numerator: 0,
  } } as MonitorMatrixRow })
  expect(wrapper.findAll('dd').map(metric => metric.text())).toEqual(['—', '—', '—'])
})

it('forwards the exact group to the two existing actions', async () => {
  const wrapper = render()
  await wrapper.get('[data-testid="reference-view-models"]').trigger('click')
  await wrapper.get('[data-testid="reference-create-key"]').trigger('click')
  expect(wrapper.emitted('open-models')).toEqual([[row]])
  expect(wrapper.emitted('create-key')).toEqual([[row]])
})

it('updates the reader labels when the existing locale changes', async () => {
  const wrapper = render()
  locale.value = 'en-US'
  await wrapper.vm.$nextTick()
  expect(wrapper.findAll('dt').map(metric => metric.text())).toEqual(['Average latency', 'Success rate', 'Cache hit rate'])
  expect(wrapper.get('[data-testid="reference-create-key"]').text()).toBe('Create API key')
})

