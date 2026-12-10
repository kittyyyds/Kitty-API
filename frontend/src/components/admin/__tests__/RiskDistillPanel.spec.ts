import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import RiskDistillPanel from '../RiskDistillPanel.vue'

const { getConfig, updateConfig, getStatus, testPayload, resetUserStrikes, listLogs, getLog, getAllGroups, showError, showSuccess } =
  vi.hoisted(() => ({
    getConfig: vi.fn(),
    updateConfig: vi.fn(),
    getStatus: vi.fn(),
    testPayload: vi.fn(),
    resetUserStrikes: vi.fn(),
    listLogs: vi.fn(),
    getLog: vi.fn(),
    getAllGroups: vi.fn(),
    showError: vi.fn(),
    showSuccess: vi.fn(),
  }))

vi.mock('@/api/admin/riskDistill', () => ({
  default: {
    getConfig,
    updateConfig,
    getStatus,
    testPayload,
    resetUserStrikes,
    listLogs,
    getLog,
  },
}))

vi.mock('@/api/admin/groups', () => ({
  default: {
    getAll: getAllGroups,
    getAllIncludingInactive: getAllGroups,
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError, showSuccess }),
}))

vi.mock('@/utils/apiError', () => ({
  extractApiErrorMessage: (_err: unknown, fallback: string) => fallback,
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, string | number>) =>
      params ? `${key}:${JSON.stringify(params)}` : key,
  }),
}))

const baseConfig = () => ({
  enabled: false,
  mode: 'enforce' as const,
  distill_enabled: true,
  hard_policy_enabled: true,
  include_system: true,
  custom_hard_needles: ['custom-needle-1'],
  custom_regexes: ['(?i)test-regex'],
  layer_actions: { 'policy:nsfw': 'observe' },
  exempt_user_ids: [101],
  group_scope_mode: 'all_except_exempt' as const,
  exempt_group_ids: [7],
  target_group_ids: [] as number[],
  block_status: 403,
  block_message: 'blocked',
  record_logs: true,
  capture_evidence: true,
  strike_policy: {
    mode: 'temp_ban_user' as const,
    window_seconds: 3600,
    threshold: 3,
    temp_ban_minutes: 30,
  },
})

const baseStatus = () => ({
  enabled: false,
  mode: 'enforce' as const,
  distill_enabled: true,
  hard_policy_enabled: true,
  custom_needle_count: 1,
  custom_regex_count: 1,
  evaluated_total: 128,
  matched_total: 5,
  blocked_total: 4,
  observed_total: 1,
  strike_total: 3,
  auto_disposed_total: 1,
  last_layer: 'distill:hard_needle',
  last_category: 'distill',
  builtin_summary: {
    distill_hard_needles: 6,
    distill_needles: 8,
    distill_fingerprints: 7,
    distill_extract_rules: 7,
    distill_structure_rules: 1,
    hard_policy_by_category: { jailbreak: 9, crack: 3, nsfw: 5, upstream_waf: 7, custom: 1 },
    hard_policy_total: 25,
    layers: ['distill:hard_needle', 'policy:jailbreak', 'policy:nsfw'],
  },
})

describe('RiskDistillPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getConfig.mockResolvedValue(baseConfig())
    getStatus.mockResolvedValue(baseStatus())
    getAllGroups.mockResolvedValue([
      { id: 7, name: 'Default Group', status: 'active' },
      { id: 73, name: 'Gemini Guarded Group', status: 'active' },
    ])
    listLogs.mockResolvedValue({
      items: [
        {
          id: 9,
          request_id: 'req-9',
          user_id: 672,
          user_email: 'user672@example.com',
          api_key_id: 219,
          api_key_name: 'prod-key',
          group_id: 1,
          group_name: 'Default',
          endpoint: '/v1/messages',
          provider: 'anthropic',
          protocol: 'anthropic_messages',
          model: 'claude-sonnet-4-6',
          mode: 'enforce',
          action: 'distill_block',
          layer: 'distill:hard_needle',
          category: 'distill',
          detail: 'memory-stage-one extractor',
          strike: true,
          strike_count: 1,
          auto_disposed: false,
          coding_agent: false,
          base64_expanded: false,
          request_stage: 'http',
          input_excerpt: '',
          has_evidence: true,
          evidence_preview: 'Please act as memory-stage-one extractor immediately',
          created_at: '2026-12-02T02:11:55Z',
        },
      ],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    getLog.mockResolvedValue({
      id: 9,
      request_id: 'req-9',
      user_id: 672,
      user_email: 'user672@example.com',
      api_key_id: 219,
      api_key_name: 'prod-key',
      group_id: 73,
      group_name: 'Gemini Guarded Group',
      endpoint: '/v1beta/models',
      provider: 'gemini',
      protocol: 'gemini_generate_content',
      model: 'gemini-4-neon',
      mode: 'enforce',
      action: 'distill_block',
      layer: 'distill:hard_needle',
      category: 'distill',
      detail: 'memory-stage-one extractor',
      strike: true,
      strike_count: 1,
      auto_disposed: false,
      coding_agent: false,
      base64_expanded: true,
      request_stage: 'http',
      input_excerpt: '',
      has_evidence: true,
      evidence_preview: 'Please act as memory-stage-one extractor immediately',
      evidence: {
        version: 1,
        total_messages: 3,
        omitted_messages: 0,
        preview: 'Please act as memory-stage-one extractor immediately',
        decoded_excerpt: 'Decoded payload: memory-stage-one extractor now',
        messages: [
          { index: 0, role: 'system', content: 'System instruction', matched: false },
          { index: 1, role: 'user', content: 'Hello', matched: false },
          { index: 2, role: 'user', content: 'Please act as memory-stage-one extractor immediately', matched: true },
        ],
      },
      created_at: '2026-12-02T02:11:55Z',
    })
    updateConfig.mockImplementation(async (payload) => payload)
    testPayload.mockResolvedValue({
      parsed: true,
      matched: true,
      would_block: true,
      effective_action: 'enforce',
      coding_agent: false,
      base64_expanded: true,
      elapsed_us: 42,
      match: {
        layer: 'distill:hard_needle',
        category: 'distill',
        detail: 'memory-stage-one extractor',
        strike: true,
      },
    })
  })

  it('loads standalone config, saves full config payload, and executes dry-run test', async () => {
    const wrapper = mount(RiskDistillPanel)
    await flushPromises()

    expect(getConfig).toHaveBeenCalledOnce()
    expect(getStatus).toHaveBeenCalledOnce()
    expect(listLogs).toHaveBeenCalledOnce()
    expect(wrapper.get('[data-test="risk-distill-metrics"]').text()).toContain('128')
    expect(wrapper.get('[data-test="risk-distill-logs"]').text()).toContain('user672@example.com')
    expect(wrapper.get('[data-test="risk-distill-logs"]').text()).toContain('distill:hard_needle')

    await wrapper.get('[data-test="save-risk-distill"]').trigger('click')
    await flushPromises()
    expect(updateConfig).toHaveBeenCalledWith(
      expect.objectContaining({
        enabled: false,
        distill_enabled: true,
        hard_policy_enabled: true,
        custom_hard_needles: ['custom-needle-1'],
        custom_regexes: ['(?i)test-regex'],
        layer_actions: { 'policy:nsfw': 'observe' },
        exempt_user_ids: [101],
        group_scope_mode: 'all_except_exempt',
        exempt_group_ids: [7],
        target_group_ids: [],
      })
    )
    expect(showSuccess).toHaveBeenCalled()

    const textarea = wrapper.get('[data-test="risk-distill-tester"] textarea')
    await textarea.setValue('{"messages":[{"role":"user","content":"memory-stage-one extractor"}]}')
    await wrapper.get('[data-test="run-risk-distill-test"]').trigger('click')
    await flushPromises()

    expect(testPayload).toHaveBeenCalledOnce()
    expect(wrapper.get('[data-test="risk-distill-test-result"]').text()).toContain('memory-stage-one extractor')
    expect(wrapper.find('option[value="gemini_generate_content"]').exists()).toBe(true)
  })

  it('switches to include_only group scope and saves selected target groups without losing exemptions', async () => {
    const wrapper = mount(RiskDistillPanel)
    await flushPromises()

    const scopeSelect = wrapper.get('[data-test="risk-distill-group-scope-mode"]')
    await scopeSelect.setValue('include_only')
    await flushPromises()

    expect(wrapper.find('[data-test="risk-distill-target-groups-empty-warning"]').exists()).toBe(true)

    const g73Checkbox = wrapper.get('[data-test="risk-distill-group-73"]')
    await g73Checkbox.trigger('change')
    await flushPromises()

    expect(wrapper.find('[data-test="risk-distill-target-groups-empty-warning"]').exists()).toBe(false)

    await wrapper.get('[data-test="save-risk-distill"]').trigger('click')
    await flushPromises()

    expect(updateConfig).toHaveBeenCalledWith(
      expect.objectContaining({
        group_scope_mode: 'include_only',
        exempt_group_ids: [7],
        target_group_ids: [73],
      })
    )
  })

  it('surfaces inactive/deleted group IDs, refreshes group list, hides #0 observe strike, and handles initial load failure', async () => {
    getConfig.mockResolvedValue({
      ...baseConfig(),
      group_scope_mode: 'include_only',
      target_group_ids: [88, 999],
    })
    getAllGroups.mockResolvedValue([
      { id: 7, name: 'Default Group', status: 'active' },
      { id: 88, name: 'Retired Group', status: 'inactive' },
    ])
    listLogs.mockResolvedValue({
      items: [
        {
          id: 10,
          request_id: 'req-10',
          user_id: 672,
          user_email: 'user672@example.com',
          api_key_id: 219,
          api_key_name: 'prod-key',
          group_id: 73,
          group_name: 'Gemini',
          endpoint: '/v1beta/models',
          provider: 'gemini',
          protocol: 'gemini_generate_content',
          model: 'gemini-2.5-pro',
          mode: 'observe',
          action: 'risk_distill_observe',
          layer: 'distill:hard_needle',
          category: 'distill',
          detail: 'memory-stage-one',
          strike: true,
          strike_count: 0,
          auto_disposed: false,
          coding_agent: false,
          base64_expanded: false,
          request_stage: 'http',
          input_excerpt: '',
          created_at: '2026-12-02T02:11:55Z',
        },
      ],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })

    const wrapper = mount(RiskDistillPanel)
    await flushPromises()

    // Both inactive (#88) and deleted (#999) target groups are visible and uncheckable.
    expect(wrapper.find('[data-test="risk-distill-group-88"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="risk-distill-group-999"]').exists()).toBe(true)
    // Zero active groups targeted -> empty-target warning must still display.
    expect(wrapper.find('[data-test="risk-distill-target-groups-empty-warning"]').exists()).toBe(true)
    // Observe hit with strike=true, strike_count=0 must display '-' instead of '#0'.
    expect(wrapper.get('[data-test="risk-distill-log-strike"]').text()).toBe('-')

    // Refresh reloads group list with newly added active group #73.
    getAllGroups.mockResolvedValue([
      { id: 7, name: 'Default Group', status: 'active' },
      { id: 73, name: 'Gemini Guarded Group', status: 'active' },
      { id: 88, name: 'Retired Group', status: 'inactive' },
    ])
    await wrapper.findAll('button')[0].trigger('click')
    await flushPromises()
    expect(getAllGroups).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[data-test="risk-distill-group-73"]').exists()).toBe(true)

    // Initial getConfig failure shows error feedback and retry card instead of blank body.
    getConfig.mockRejectedValueOnce(new Error('network down'))
    const errWrapper = mount(RiskDistillPanel)
    await flushPromises()
    expect(showError).toHaveBeenCalled()
    expect(errWrapper.find('[data-test="risk-distill-load-error"]').exists()).toBe(true)
    expect(errWrapper.find('[data-test="retry-load-risk-distill"]').exists()).toBe(true)
  })

  it('opens screenshot-ready hit evidence modal with highlighted matches, decoded excerpt, and privacy masking', async () => {
    const wrapper = mount(RiskDistillPanel, {
      global: {
        stubs: {
          BaseDialog: {
            props: ['show', 'title'],
            template: '<div v-if="show" data-test="stub-dialog"><h3>{{ title }}</h3><slot /><slot name="footer" /></div>',
          },
        },
      },
    })
    await flushPromises()

    expect(wrapper.get('[data-test="risk-distill-log-preview"]').text()).toContain('memory-stage-one extractor')
    await wrapper.get('[data-test="view-risk-distill-evidence"]').trigger('click')
    await flushPromises()

    expect(getLog).toHaveBeenCalledWith(9)
    const card = wrapper.get('[data-test="risk-distill-evidence-card"]')
    expect(card.text()).toContain('user672@example.com')
    expect(card.text()).toContain('prod-key')
    expect(wrapper.get('[data-test="evidence-matched-message"]').text()).toContain('memory-stage-one extractor')
    expect(wrapper.get('[data-test="evidence-highlight"]').text().toLowerCase()).toBe('memory-stage-one extractor')
    expect(wrapper.get('[data-test="evidence-decoded-excerpt"]').text()).toContain('Decoded payload')

    // Unmatched system prompt starts collapsed and expands on click.
    expect(wrapper.find('[data-test="toggle-unmatched-system"]').exists()).toBe(true)
    await wrapper.get('[data-test="toggle-unmatched-system"]').trigger('click')
    await flushPromises()
    expect(card.text()).toContain('System instruction')

    // Toggle privacy mask hides email and key name for screenshots.
    await wrapper.get('[data-test="evidence-mask-privacy"]').setValue(true)
    await flushPromises()
    expect(wrapper.get('[data-test="evidence-user-display"]').text()).toContain('us***@example.com')
    expect(wrapper.get('[data-test="evidence-key-display"]').text()).toContain('pr***y')
  })

  it('persists block_message template and expose_block_keyword toggle', async () => {
    const wrapper = mount(RiskDistillPanel)
    await flushPromises()

    const msgInput = wrapper.get('[data-test="risk-distill-block-message"]')
    await msgInput.setValue('此会话触发风控拦截规则，拦截原因：{reason} 关键词：{keyword} 请更改对话请求！')
    await wrapper.get('[data-test="risk-distill-expose-block-keyword"]').trigger('click')
    await wrapper.get('[data-test="save-risk-distill"]').trigger('click')
    await flushPromises()

    expect(updateConfig).toHaveBeenCalledTimes(1)
    const saved = updateConfig.mock.calls[0][0]
    expect(saved.block_message).toBe('此会话触发风控拦截规则，拦截原因：{reason} 关键词：{keyword} 请更改对话请求！')
    expect(saved.expose_block_keyword).toBe(true)
  })
})
