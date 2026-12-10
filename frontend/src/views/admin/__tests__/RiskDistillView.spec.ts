import { createPinia } from 'pinia'
import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { createI18n } from 'vue-i18n'
import en from '@/i18n/locales/en'
import zh from '@/i18n/locales/zh'
import RiskDistillView from '../RiskDistillView.vue'

vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 1 } }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/admin/JevModerationPanel.vue', () => ({ default: { template: '<div data-stub="jev" />' } }))
vi.mock('@/components/admin/RiskDistillPanel.vue', () => ({ default: { template: '<div data-stub="distill" />' } }))
vi.mock('@/components/admin/ContentModerationPanel.vue', () => ({ default: { template: '<div data-stub="moderation" />' } }))
vi.mock('@/components/admin/GroupAntiDistillationPanel.vue', () => ({ default: { template: '<div data-stub="behavior" />' } }))
vi.mock('@/features/ip-risk/IPRiskSettings.vue', () => ({
  default: {
    props: ['view', 'expanded'],
    template: '<div :data-stub="`ip-risk-${view}`" />',
  },
}))
vi.mock('@/features/ip-audit/IPAuditPanel.vue', () => ({ default: { template: '<div data-stub="ip-audit" />' } }))
vi.mock('@/features/ip-audit/KeyRiskPanel.vue', () => ({ default: { template: '<div data-stub="key-risk" />' } }))

function createTestRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/admin/risk-distill', component: RiskDistillView }],
  })
}

describe('RiskDistillView (Unified 7-Tab Risk Center)', () => {
  it('renders all 7 tabs with jev first and switches cleanly across jev, moderation, distill, behavior, ip-risk, audit, and key-risk', async () => {
    const router = createTestRouter()
    await router.push('/admin/risk-distill')
    await router.isReady()

    const wrapper = mount(RiskDistillView, {
      global: {
        plugins: [
          createPinia(),
          router,
          createI18n({ legacy: false, locale: 'zh', messages: { zh, en } }),
        ],
      },
    })
    await flushPromises()

    const tabButtons = wrapper.findAll('[data-test^="risk-center-tab-"]')
    expect(tabButtons).toHaveLength(7)
    expect(tabButtons.map(b => b.attributes('data-test'))).toEqual([
      'risk-center-tab-jev',
      'risk-center-tab-moderation',
      'risk-center-tab-distill',
      'risk-center-tab-behavior',
      'risk-center-tab-ip-risk',
      'risk-center-tab-audit',
      'risk-center-tab-key-risk',
    ])
    expect(wrapper.find('[data-stub="jev"]').exists()).toBe(true)

    await wrapper.get('[data-test="risk-center-tab-moderation"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.tab).toBe('moderation')
    expect(wrapper.find('[data-stub="moderation"]').exists()).toBe(true)

    await wrapper.get('[data-test="risk-center-tab-distill"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.tab).toBe('distill')
    expect(wrapper.find('[data-stub="distill"]').exists()).toBe(true)

    await wrapper.get('[data-test="risk-center-tab-behavior"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.tab).toBe('behavior')
    expect(wrapper.find('[data-stub="behavior"]').exists()).toBe(true)

    await wrapper.get('[data-test="risk-center-tab-ip-risk"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-stub="ip-risk-config"]').exists()).toBe(true)

    await wrapper.get('[data-test="risk-center-tab-audit"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-stub="ip-risk-records"]').exists()).toBe(true)

    await wrapper.get('[data-test="risk-audit-sub-sources"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-stub="ip-audit"]').exists()).toBe(true)

    await wrapper.get('[data-test="risk-center-tab-key-risk"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-stub="key-risk"]').exists()).toBe(true)

    wrapper.unmount()
  })
})
