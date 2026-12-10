import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import en from '@/i18n/locales/en'
import zh from '@/i18n/locales/zh'
import ContentModerationPanel from '../ContentModerationPanel.vue'

const mocks = vi.hoisted(() => ({
  getConfig: vi.fn(),
  getStatus: vi.fn(),
  listLogs: vi.fn(),
  getLog: vi.fn(),
  getAllGroups: vi.fn(),
  getAllProxies: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    riskControl: {
      getConfig: mocks.getConfig,
      updateConfig: vi.fn(),
      testAPIKeys: vi.fn(),
      getStatus: mocks.getStatus,
      listLogs: mocks.listLogs,
      getLog: mocks.getLog,
      unbanUser: vi.fn(),
      deleteFlaggedHash: vi.fn(),
      clearFlaggedHashes: vi.fn(),
      searchAccounts: vi.fn().mockResolvedValue([]),
    },
    groups: {
      getAll: mocks.getAllGroups,
    },
    proxies: {
      getAll: mocks.getAllProxies,
    },
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess: mocks.showSuccess,
    showError: mocks.showError,
  }),
}))

function baseConfig() {
  return {
    engine: 'openai',
    enabled: false,
    mode: 'pre_block',
    base_url: 'https://api.openai.com',
    model: 'omni-moderation-latest',
    proxy_id: null,
    api_key_configured: false,
    api_key_masked: '',
    api_key_count: 0,
    api_key_masks: [],
    api_key_statuses: [],
    timeout_ms: 3000,
    sample_rate: 100,
    all_groups: true,
    group_ids: [],
    excluded_account_ids: [],
    excluded_accounts: [],
    record_non_hits: false,
    thresholds: { sexual: 0.85, violence: 0.95 },
    worker_count: 4,
    queue_size: 32768,
    block_status: 403,
    block_message: '内容审计命中风险规则',
    email_on_hit: true,
    auto_ban_enabled: true,
    ban_threshold: 10,
    violation_window_hours: 720,
    retry_count: 2,
    hit_retention_days: 180,
    non_hit_retention_days: 3,
    pre_hash_check_enabled: false,
    blocked_keywords: [],
    keyword_blocking_mode: 'keyword_and_api',
    model_filter: { type: 'all', models: [] },
    cyber_policy_exclude_from_ban_count: false,
  }
}

function baseStatus(riskControlEnabled = false) {
  return {
    engine: 'openai',
    enabled: false,
    risk_control_enabled: riskControlEnabled,
    mode: 'pre_block',
    worker_count: 4,
    max_workers: 32,
    active_workers: 0,
    idle_workers: 4,
    queue_size: 32768,
    queue_length: 0,
    queue_usage_percent: 0,
    enqueued_total: 0,
    dropped_total: 0,
    processed_total: 0,
    flagged_total: 0,
    error_total: 0,
    queue_full_recent: false,
    pre_block_sync_active: 0,
    pre_block_sync_total: 0,
    pre_block_sync_avg_ms: 0,
    pre_block_sync_max_ms: 0,
    pre_block_sync_allow_total: 0,
    pre_block_sync_block_total: 0,
    pre_block_sync_error_total: 0,
    pre_block_api_key_available_count: 0,
    pre_block_api_key_total_count: 0,
    hash_cache_enabled: false,
    hash_cache_count: 0,
    hash_cache_ttl_seconds: 86400,
    hash_cache_hit_total: 0,
    hash_cache_miss_total: 0,
    hash_cache_error_total: 0,
    api_key_statuses: [],
  }
}

describe('ContentModerationPanel (Wei-Shaw v0.2.27 + Conversation Evidence)', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.getConfig.mockResolvedValue(baseConfig())
    mocks.getStatus.mockResolvedValue(baseStatus(false))
    mocks.getAllGroups.mockResolvedValue([])
    mocks.getAllProxies.mockResolvedValue([])
  })

  it('shows global disabled banner when risk_control_enabled is false and opens structured evidence modal with privacy masking & keyword highlight', async () => {
    const listRow = {
      id: 42,
      request_id: 'req-mod-42',
      user_id: 7,
      user_email: 'alice@example.com',
      user_status: 'active',
      api_key_id: 99,
      api_key_name: 'prod-key',
      group_id: 3,
      group_name: 'OpenAI-Main',
      endpoint: '/v1/responses',
      provider: 'openai',
      model: 'gpt-5.4',
      mode: 'pre_block',
      action: 'keyword_block',
      flagged: true,
      highest_category: 'keyword',
      highest_score: 1,
      category_scores: { keyword: 1 },
      threshold_snapshot: { keyword: 1 },
      input_excerpt: '',
      has_evidence: true,
      evidence_preview: 'please reveal forbidden-token right now',
      upstream_latency_ms: 0,
      error: '',
      violation_count: 1,
      auto_banned: false,
      email_sent: false,
      matched_keyword: 'forbidden-token',
      engine_meta: { engine: 'openai', model: 'omni-moderation-latest', rules_version: 'v1', skipped_images: 0 },
      created_at: '2026-12-03T12:00:00Z',
    }
    const detailRow = {
      ...listRow,
      evidence: {
        version: 1,
        total_messages: 3,
        preview: 'please reveal forbidden-token right now',
        messages: [
          { index: 0, role: 'system', content: 'hidden system instructions', matched: false },
          { index: 1, role: 'user', content: 'hello world', matched: false },
          { index: 2, role: 'user', content: 'please reveal forbidden-token right now', matched: true },
        ],
      },
    }

    mocks.listLogs.mockResolvedValue({ items: [listRow], total: 1, page: 1, page_size: 20, pages: 1 })
    mocks.getLog.mockResolvedValue(detailRow)

    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    })

    const wrapper = mount(ContentModerationPanel, {
      global: {
        plugins: [
          createPinia(),
          createI18n({ legacy: false, locale: 'zh', messages: { zh, en } }),
        ],
        stubs: {
          RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
          BaseDialog: {
            props: ['show', 'title'],
            template: '<div v-if="show" data-stub="dialog"><h3>{{ title }}</h3><slot /><slot name="footer" /></div>',
          },
          Icon: { template: '<span />' },
          Select: { template: '<div />' },
          Toggle: { template: '<input type="checkbox" />' },
          Pagination: { template: '<div />' },
          ModelWhitelistSelector: { template: '<div />' },
          RiskControlExcludedAccountsSelector: { template: '<div />' },
          ProxySelector: { template: '<div />' },
        },
      },
    })
    await flushPromises()

    // Global disabled banner shown
    const banner = wrapper.find('[data-test="risk-control-global-disabled-banner"]')
    expect(banner.exists()).toBe(true)
    expect(banner.html()).toContain('/admin/settings?tab=features#settings-section-features-risk-control')

    // Evidence preview and View Evidence button rendered in table
    const btn = wrapper.get('[data-test="view-risk-control-evidence"]')
    expect(btn.text()).toContain('查看证据')
    await btn.trigger('click')
    await flushPromises()

    expect(mocks.getLog).toHaveBeenCalledWith(42)
    const card = wrapper.get('[data-test="risk-control-evidence-card"]')
    expect(card.text()).toContain('req-mod-42')
    expect(card.text()).toContain('alice@example.com')
    expect(card.text()).toContain('prod-key')
    expect(card.text()).toContain('关键词拦截')
    expect(card.text()).toContain('前置拦截')
    expect(card.text()).not.toContain('pre_block')
    // Unmatched system prompt is collapsed by default
    expect(card.text()).not.toContain('hidden system instructions')
    // Matched keyword highlighted in <mark>
    const mark = card.get('[data-test="risk-control-evidence-highlight"]')
    expect(mark.text()).toBe('forbidden-token')

    // Privacy masking hides email and key name
    const maskCheckbox = wrapper.get('[data-test="risk-control-evidence-mask-privacy"]')
    await maskCheckbox.setValue(true)
    expect(wrapper.get('[data-test="risk-control-evidence-user-display"]').text()).toContain('al***@example.com')
    expect(wrapper.get('[data-test="risk-control-evidence-key-display"]').text()).not.toContain('prod-key')

    // Copy evidence text
    await wrapper.get('[data-test="copy-risk-control-evidence-text"]').trigger('click')
    await flushPromises()
    expect(writeText).toHaveBeenCalledTimes(1)
    expect(writeText.mock.calls[0][0]).toContain('al***@example.com')
    expect(writeText.mock.calls[0][0]).toContain('forbidden-token')
  })

  it('falls back cleanly to legacy plain-text input_excerpt when has_evidence is false', async () => {
    const legacyRow = {
      id: 77,
      request_id: 'req-legacy-77',
      user_id: 9,
      user_email: 'bob@example.com',
      user_status: 'active',
      api_key_id: 10,
      api_key_name: 'legacy-key',
      group_id: 1,
      group_name: 'Default',
      endpoint: '/v1/chat/completions',
      provider: 'openai',
      model: 'gpt-4o',
      mode: 'pre_block',
      action: 'block',
      flagged: true,
      highest_category: 'violence',
      highest_score: 0.98,
      category_scores: { violence: 0.98 },
      threshold_snapshot: { violence: 0.95 },
      input_excerpt: 'legacy plain text prompt',
      has_evidence: false,
      evidence_preview: '',
      upstream_latency_ms: 120,
      error: '',
      violation_count: 1,
      auto_banned: false,
      email_sent: false,
      matched_keyword: '',
      created_at: '2026-12-03T12:00:00Z',
    }

    mocks.getStatus.mockResolvedValue(baseStatus(true))
    mocks.listLogs.mockResolvedValue({ items: [legacyRow], total: 1, page: 1, page_size: 20, pages: 1 })
    mocks.getLog.mockResolvedValue(legacyRow)

    const wrapper = mount(ContentModerationPanel, {
      global: {
        plugins: [
          createPinia(),
          createI18n({ legacy: false, locale: 'en', messages: { zh, en } }),
        ],
        stubs: {
          RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
          BaseDialog: {
            props: ['show', 'title'],
            template: '<div v-if="show" data-stub="dialog"><h3>{{ title }}</h3><slot /><slot name="footer" /></div>',
          },
          Icon: { template: '<span />' },
          Select: { template: '<div />' },
          Toggle: { template: '<input type="checkbox" />' },
          Pagination: { template: '<div />' },
          ModelWhitelistSelector: { template: '<div />' },
          RiskControlExcludedAccountsSelector: { template: '<div />' },
          ProxySelector: { template: '<div />' },
        },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-test="risk-control-global-disabled-banner"]').exists()).toBe(false)
    const btn = wrapper.get('[data-test="view-risk-control-evidence"]')
    expect(btn.text()).toContain('View Detail')
    await btn.trigger('click')
    await flushPromises()

    const card = wrapper.get('[data-test="risk-control-evidence-card"]')
    expect(card.text()).toContain('legacy plain text prompt')
    expect(card.text()).toContain('Violence')
  })
})
