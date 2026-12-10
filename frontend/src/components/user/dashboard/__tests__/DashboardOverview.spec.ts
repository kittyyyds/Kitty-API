import { describe, expect, it } from 'vitest'
import { mount, RouterLinkStub } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import DashboardOverview from '../DashboardOverview.vue'
import { homeMessages } from '@/i18n/homeOverview'
import type { UserDashboardStats } from '@/api/usage'

const M = 1e6
const stats: UserDashboardStats = {
  total_api_keys: 11,
  active_api_keys: 9,
  total_requests: 96420,
  total_input_tokens: 1053.56 * M,
  total_output_tokens: 91.59 * M,
  total_cache_creation_tokens: 130.83 * M,
  total_cache_read_tokens: 7200 * M,
  total_tokens: 8475.98 * M,
  total_cost: 7074.5,
  total_actual_cost: 1414.9,
  today_requests: 1263,
  today_input_tokens: 7.96 * M,
  today_output_tokens: 817560,
  today_cache_creation_tokens: 2.44 * M,
  today_cache_read_tokens: 127 * M,
  today_tokens: 138.21 * M,
  today_cost: 21.28,
  today_actual_cost: 4.2571,
  average_duration_ms: 642,
  rpm: 28,
  tpm: 42500,
}

function render(overrides: Partial<UserDashboardStats> = {}, balance = 1286.5) {
  return mount(DashboardOverview, {
    props: { stats: { ...stats, ...overrides }, balance, isSimple: false, rechargeEnabled: true },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { homeOverview: homeMessages.zh } } })],
      stubs: {
        RouterLink: RouterLinkStub,
        Icon: true,
        DashboardApiGuide: { template: '<aside data-testid="guide" />' },
        DashboardAnnouncementFeed: { template: '<section data-testid="feed" />' },
      },
    },
  })
}

describe('dashboard overview editorial reference layout', () => {
  it('renders the ticket balance card, 3 top KPI cards, and 4-column secondary strip', () => {
    const wrapper = render()
    expect(wrapper.get('[data-testid="home-balance"] .dashboard-ticket__number').text()).toBe('1,286.50')
    expect(wrapper.get('.dashboard-ticket__cta').text()).toContain('充值')

    expect(wrapper.get('[data-metric="today-requests"] strong').text()).toBe('1,263')
    expect(wrapper.get('[data-metric="today-requests"]').text()).toContain('累计 96,420 次调用')

    expect(wrapper.get('[data-metric="today-cost"] strong').text()).toBe('4.2571')
    expect(wrapper.get('[data-metric="today-cost"]').text()).toContain('累计实付 $1,414.9000')
    expect(wrapper.get('[data-metric="today-cost"]').text()).toContain('标准 $21.2800 · 累计 $7,074.5000')

    expect(wrapper.get('[data-metric="api-keys"] strong').text()).toBe('11')
    expect(wrapper.get('[data-metric="api-keys"]').text()).toContain('9 个正在使用')

    expect(wrapper.get('[data-metric="today-tokens"] strong').text()).toBe('138.21M')
    expect(wrapper.get('[data-metric="total-tokens"] strong').text()).toBe('8.48B')
    expect(wrapper.get('[data-testid="home-rpm"]').text()).toBe('28')
    expect(wrapper.get('[data-testid="home-tpm"]').text()).toBe('42.5K TPM')
    expect(wrapper.get('[data-metric="latency"] strong').text()).toBe('642ms')
    expect(wrapper.get('.dashboard-statistics').element.nextElementSibling?.className).toBe('dashboard-resources')
    expect(wrapper.get('.dashboard-resources').findAll('[data-testid]').map(el => el.attributes('data-testid'))).toEqual(['feed', 'guide'])
    expect(wrapper.find('.dashboard-recent').exists()).toBe(false)
    expect(wrapper.find('.dashboard-connect').exists()).toBe(false)
    wrapper.unmount()
  })

  it('handles zero stats cleanly without NaN', () => {
    const wrapper = render(
      {
        total_api_keys: 0,
        active_api_keys: 0,
        today_requests: 0,
        total_requests: 0,
        today_actual_cost: 0,
        total_actual_cost: 0,
        today_cost: 0,
        total_cost: 0,
        today_tokens: 0,
        total_tokens: 0,
        average_duration_ms: 0,
        rpm: 0,
        tpm: 0,
      },
      0
    )
    expect(wrapper.get('[data-testid="home-balance"] .dashboard-ticket__number').text()).toBe('0.00')
    expect(wrapper.get('[data-metric="today-cost"] strong').text()).toBe('0.0000')
    expect(wrapper.get('[data-metric="latency"] strong').text()).toBe('0ms')
    wrapper.unmount()
  })
})
