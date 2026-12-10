import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, shallowMount } from '@vue/test-utils'
import { reactive, ref } from 'vue'
import ChannelStatusV2View from '../ChannelStatusV2View.vue'
import type { MonitorFilter, MonitorMatrixResponse, MonitorMatrixRow, MonitorSnapshot } from '@/api/channelMonitorV2'
import { getModels } from '@/api/channelMonitorV2'

const auth = reactive({ isAdmin: false, user: { id: 7 } })
const route = reactive({ path: '/monitor', query: {} as Record<string, string> })
const getMatrix = vi.fn()
const getSnapshot = vi.fn()
const showError = vi.fn()
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError }) }))
vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ replace: vi.fn() }) }))
vi.mock('vue-i18n', async original => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key, te: () => true, locale: ref('zh-CN') }),
}))
vi.mock('@/utils/featureFlags', () => ({
  isChannelMonitorThroughputHidden: () => false, isChannelMonitorUserRankingHidden: () => false,
}))
vi.mock('@/api/channelMonitorV2', async original => ({
  ...await original<typeof import('@/api/channelMonitorV2')>(),
  getSnapshot: (...args: unknown[]) => getSnapshot(...args),
  getMatrix: (...args: unknown[]) => getMatrix(...args),
  getDimensions: vi.fn(async () => ({ platforms: [], groups: [], models: [] })),
  getModels: vi.fn(async () => ({ items: [] })),
}))

const now = Date.parse('2026-12-10T05:00:00Z')
function matrix(range: string, groupId = 44): MonitorMatrixResponse {
  const metric = {
    has_samples: true, request_count: 100, success_requests: 80, error_requests: 20,
    error_rate: range === '7d' ? .1 : .2, cache_rate: 0, rpm: 0, tpm: 0, token_count: 0,
    ttft: { p50_ms: 100, p95_ms: 200, avg_ms: 150, sample_count: 100 },
    duration: { p50_ms: 1000, p95_ms: 2000, avg_ms: 1500, sample_count: 100 },
  }
  return {
    group_by: 'platform_group',
    coverage: {
      requested_start: new Date(now - (range === '90m' ? 90 * 60_000 : range === '7d' ? 7 * 86400_000 : 86400_000)).toISOString(),
      requested_end: new Date(now).toISOString(), computed_at: new Date(now).toISOString(),
      data_through: new Date(now - 60_000).toISOString(), bucket_seconds: 3600, coverage_complete: true,
    },
    items: [{
      platform: 'openai', group_id: groupId, group_name: 'Group ' + groupId, metrics: metric,
      health: { overall: range === '90m' ? 'healthy' : 'critical', error_rate: 'critical', ttft: 'healthy', minimum_sample: 50 },
      buckets: [],
    }],
  } as MonitorMatrixResponse
}
function snapshot(): MonitorSnapshot {
  return {
    coverage: matrix('24h').coverage, metrics: matrix('24h').items[0].metrics,
    health: matrix('24h').items[0].health, trend: [],
    config: { enabled: true, platforms: [], refresh_interval_seconds: 300 },
  } as MonitorSnapshot
}
type Page = { filter: MonitorFilter; analytics: boolean; snapshot: MonitorSnapshot | null; modelRows: unknown[]; reload: (silent?: boolean) => Promise<void> }
const wrappers: ReturnType<typeof shallowMount>[] = []
function render(query: Record<string, string> = {}) {
  route.query = query
  const wrapper = shallowMount(ChannelStatusV2View, {
    global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } },
  })
  wrappers.push(wrapper)
  return wrapper
}
function page(wrapper: ReturnType<typeof render>) { return wrapper.vm as unknown as Page }
function cards(wrapper: ReturnType<typeof render>) { return wrapper.findComponent({ name: 'MonitorStatusCards' }) }
function summary(wrapper: ReturnType<typeof render>) { return wrapper.findComponent({ name: 'MonitorSummary' }) }
function pending<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>(done => { resolve = done })
  return { promise, resolve }
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(now)
  auth.isAdmin = false
  auth.user = { id: 7 }
  getMatrix.mockReset().mockImplementation(async (filter: MonitorFilter) => matrix(filter.range))
  getSnapshot.mockReset().mockImplementation(async () => snapshot())
  showError.mockReset()
  vi.mocked(getModels).mockReset().mockResolvedValue({ items: [] })
})
afterEach(() => {
  wrappers.splice(0).forEach(wrapper => wrapper.unmount())
  vi.useRealTimers()
})

describe('deployed monitor data scopes in the production view', () => {
  it.each(['90m', '7d', '30d'])('keeps cards at 24h, summary at 7d and status at 90m when %s is selected', async range => {
    const wrapper = render({ range, platform: 'openai', group: '44', model: 'gpt-test' })
    await flushPromises()
    expect(getMatrix.mock.calls.map(call => call[0].range)).toEqual(['24h', '7d', '90m'])
    for (const [filter, grouping, admin] of getMatrix.mock.calls) {
      expect(filter).toMatchObject({ platforms: ['openai'], groupIds: [44], models: ['gpt-test'] })
      expect(grouping).toBe('platform_group')
      expect(admin).toBe(false)
    }
    expect(cards(wrapper).props('coverage').requested_start).toBe(matrix('24h').coverage.requested_start)
    expect(summary(wrapper).props()).toMatchObject({ healthy: 1, abnormal: 0, unknown: 0, availability: 90, active: true })
  })

  it('updates recent recovery even when the independent seven-day request fails', async () => {
    getMatrix.mockImplementation(async (filter: MonitorFilter) => {
      if (filter.range === '7d') throw new Error('7d unavailable')
      return matrix(filter.range)
    })
    const wrapper = render()
    await flushPromises()
    expect(cards(wrapper).props('items')).toHaveLength(1)
    expect(summary(wrapper).props()).toMatchObject({ healthy: 1, availability: null, active: true })
    expect(showError).not.toHaveBeenCalled()
  })

  it('keeps the card signal inactive when no card rows carry recent business evidence', async () => {
    getMatrix.mockImplementation(async (filter: MonitorFilter) => ({ ...matrix(filter.range), items: [] }))
    const wrapper = render()
    await flushPromises()
    expect(summary(wrapper).props()).toMatchObject({ total: 0, healthy: 0, active: false })
  })

  it('clears a previously green recent state when the next recent request fails', async () => {
    const wrapper = render()
    await flushPromises()
    getMatrix.mockImplementation(async (filter: MonitorFilter) => {
      if (filter.range === '90m') throw new Error('recent unavailable')
      return matrix(filter.range)
    })
    await page(wrapper).reload()
    await flushPromises()
    expect(summary(wrapper).props()).toMatchObject({ healthy: 0, unknown: 1, active: false })
    expect((cards(wrapper).props('items') as MonitorMatrixRow[])[0]).toHaveProperty('kitty_recent_status', null)
    expect(showError).not.toHaveBeenCalled()
  })

  it('ignores old group responses after filters change', async () => {
    const old = pending<MonitorMatrixResponse>()
    getMatrix.mockImplementation((filter: MonitorFilter) => filter.groupIds[0] === 44 ? old.promise : Promise.resolve(matrix(filter.range, 70)))
    const wrapper = render({ group: '44' })
    page(wrapper).filter.groupIds = [70]
    await flushPromises()
    old.resolve(matrix('24h', 44))
    await flushPromises()
    expect((cards(wrapper).props('items') as MonitorMatrixRow[]).map(row => row.group_id)).toEqual([70])
  })

  it('clears the previous identity immediately and rejects its late response', async () => {
    const wrapper = render()
    await flushPromises()
    const old = pending<MonitorMatrixResponse>()
    getMatrix.mockImplementation(() => old.promise)
    const refresh = page(wrapper).reload()
    const next = pending<MonitorMatrixResponse>()
    getMatrix.mockImplementation(() => next.promise)
    auth.user = { id: 8 }
    await wrapper.vm.$nextTick()
    expect(cards(wrapper).props('items')).toEqual([])
    old.resolve(matrix('24h', 44))
    await refresh
    await flushPromises()
    expect(cards(wrapper).props('items')).toEqual([])
    next.resolve(matrix('24h', 70))
    await flushPromises()
    expect((cards(wrapper).props('items') as MonitorMatrixRow[])[0].group_id).toBe(70)
  })

  it('keeps analysis requests in the selected range without requesting extra card matrices', async () => {
    const wrapper = render({ range: '30d' })
    await flushPromises()
    getMatrix.mockClear()
    page(wrapper).analytics = true
    await flushPromises()
    expect(getMatrix.mock.calls.map(call => call[0].range)).toEqual(['30d'])
    expect(cards(wrapper).exists()).toBe(false)
  })

  it('clears a snapshot from a partial failure before switching the group', async () => {
    getMatrix.mockImplementation(async (filter: MonitorFilter) => {
      if (filter.range === '24h') throw new Error('24h unavailable')
      return matrix(filter.range)
    })
    const wrapper = render({ group: '44' })
    await flushPromises()
    expect(page(wrapper).snapshot).not.toBeNull()
    expect(summary(wrapper).props('active')).toBe(false)
    getSnapshot.mockRejectedValueOnce(new Error('next snapshot unavailable'))
    getMatrix.mockImplementation(async (filter: MonitorFilter) => matrix(filter.range, 70))
    page(wrapper).filter.groupIds = [70]
    await flushPromises()
    expect(page(wrapper).snapshot).toBeNull()
    expect((cards(wrapper).props('items') as MonitorMatrixRow[])[0].group_id).toBe(70)
  })

  it('does not restore an old identity through a late analysis detail response', async () => {
    const wrapper = render()
    await flushPromises()
    const old = pending<{ items: [] }>()
    vi.mocked(getModels).mockImplementationOnce(() => old.promise)
    page(wrapper).analytics = true
    await flushPromises()
    auth.user = { id: 8 }
    await flushPromises()
    expect(page(wrapper).modelRows).toEqual([])
    old.resolve({ items: ['previous identity'] } as unknown as { items: [] })
    await flushPromises()
    expect(page(wrapper).modelRows).toEqual([])
  })
})

