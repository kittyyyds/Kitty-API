import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'

const store = reactive({
  currentVersion: '0.2.24.4-kitty.42', latestVersion: '0.2.28', hasUpdate: true,
  fetchVersion: vi.fn(), clearVersionCache: vi.fn(),
})
const native = vi.hoisted(() => ({
  performUpdate: vi.fn(), getSourceUpdateStatus: vi.fn(), restartService: vi.fn(),
  getRollbackVersions: vi.fn(), rollback: vi.fn(),
}))
vi.mock('@/stores', () => ({ useAuthStore: () => ({ isAdmin: true }), useAppStore: () => store }))
vi.mock('@/api/admin/system', () => native)
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: { value: 'zh' } }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copied: false, copyToClipboard: vi.fn() }) }))

const published = {
  id: 500000001, tag_name: 'czc-v2026.12.10.13', name: '作者正式发布 (0.2.24.13)',
  published_at: '2026-12-10T00:00:00Z',
  html_url: 'https://github.com/zuchengchen/sub2api/releases/tag/czc-v2026.12.10.13',
  draft: false, prerelease: false,
}
const wrappers: ReturnType<typeof mount>[] = []
const fetchRelease = vi.fn()
beforeEach(() => {
  vi.resetModules()
  vi.clearAllMocks()
  vi.useFakeTimers()
  vi.setSystemTime(new Date('2026-12-10T01:00:00Z'))
  vi.stubGlobal('fetch', fetchRelease)
  fetchRelease.mockReset().mockResolvedValue({ ok: true, json: async () => published })
  localStorage.clear()
})
afterEach(async () => {
  wrappers.splice(0).forEach(wrapper => wrapper.unmount())
  await flushPromises()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})
async function render() {
  const { default: VersionBadge } = await import('../VersionBadge.vue')
  const wrapper = mount(VersionBadge, {
    props: { version: '0.2.24.4-kitty.42', releaseReminderOnly: true },
    global: { stubs: { Icon: true, Transition: true } },
  })
  wrappers.push(wrapper)
  await flushPromises()
  return wrapper
}

it('shows the author release and site version independently and only opens the author Releases page', async () => {
  localStorage.setItem('sub2api-source-update-job', 'native-pending-job')
  const wrapper = await render()
  const link = wrapper.get('[data-upstream-release-reminder="zuchengchen/sub2api"]')
  expect(link.attributes('href')).toBe('https://github.com/zuchengchen/sub2api/releases')
  expect(link.attributes('rel')).toBe('noopener noreferrer')
  expect(link.text()).toBe('v0.2.24.4-kitty.42')
  expect(link.attributes('title')).toContain(published.name)
  expect(link.attributes('title')).not.toMatch(/0\.2\.28|完整合并|完整合入/)
  expect(wrapper.find('[data-testid="upstream-release-dot"]').exists()).toBe(true)
  expect(wrapper.find('button').exists()).toBe(false)
  expect(fetchRelease).toHaveBeenCalledWith(
    'https://api.github.com/repos/zuchengchen/sub2api/releases/latest',
    expect.objectContaining({ method: 'GET', credentials: 'omit', referrerPolicy: 'no-referrer',
      headers: { Accept: 'application/vnd.github+json' } }),
  )
  await link.trigger('click')
  expect(store.fetchVersion).not.toHaveBeenCalled()
  for (const operation of Object.values(native)) expect(operation).not.toHaveBeenCalled()
})

it('ignores native 0.2.28 and Kitty numbering, and filters same, older, draft and prerelease author releases', async () => {
  const { isNewZuchengchenRelease, ZUCHENGCHEN_REMINDER_BASELINE } = await import('@/composables/useZuchengchenReleaseReminder')
  const baseline = { ...published, ...ZUCHENGCHEN_REMINDER_BASELINE }
  fetchRelease.mockResolvedValueOnce({ ok: true, json: async () => baseline })
  const wrapper = await render()
  expect(wrapper.find('[data-testid="upstream-release-dot"]').exists()).toBe(false)
  for (const release of [
    baseline, { ...published, published_at: '2026-11-22T00:00:00Z' },
    { ...published, draft: true }, { ...published, prerelease: true },
    { ...published, published_at: 'invalid' },
  ]) expect(isNewZuchengchenRelease(release)).toBe(false)
  expect(isNewZuchengchenRelease(published)).toBe(true)
  expect(store.fetchVersion).not.toHaveBeenCalled()
})

it('shares the public check, retains a known reminder on failure, and removes polling on unmount', async () => {
  const first = await render()
  const second = await render()
  expect(fetchRelease).toHaveBeenCalledOnce()
  fetchRelease.mockRejectedValue(new Error('offline'))
  await vi.advanceTimersByTimeAsync(15 * 60_000)
  await flushPromises()
  expect(fetchRelease).toHaveBeenCalledTimes(2)
  for (const wrapper of [first, second]) {
    expect(wrapper.find('[data-testid="upstream-release-dot"]').exists()).toBe(true)
    expect(wrapper.get('a').attributes('title')).toContain('作者发布检查失败')
    expect(wrapper.get('a').attributes('title')).toContain(published.name)
  }
  first.unmount()
  second.unmount()
  expect(vi.getTimerCount()).toBe(0)
})

