import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import { flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import AppHeader from '../AppHeader.vue'
import { setTheme } from '@/composables/useTheme'

const contactSource = readFileSync(resolve(__dirname, '../CustomerContactActions.vue'), 'utf8')
const announcementSource = readFileSync(resolve(__dirname, '../../common/AnnouncementBell.vue'), 'utf8')

const appStore = reactive({
  contactInfo: '',
  docUrl: 'https://docs.example.test',
  cachedPublicSettings: { custom_menu_items: [], model_plaza_enabled: true },
  toggleMobileSidebar: vi.fn()
})

const authStore = reactive<{
  user: null | {
    username: string
    email: string
    role: 'user' | 'admin'
    balance: number
    frozen_balance: number
    avatar_url: string
  }
  isAdmin: boolean
  isSimpleMode: boolean
  logout: ReturnType<typeof vi.fn>
}>({
  user: null,
  isAdmin: false,
  isSimpleMode: false,
  logout: vi.fn()
})

const onboardingStore = { replay: vi.fn() }
const adminSettingsStore = { customMenuItems: [] }

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
  useAuthStore: () => authStore,
  useOnboardingStore: () => onboardingStore
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore
}))

vi.mock('@/stores/adminSettings', () => ({
  useAdminSettingsStore: () => adminSettingsStore
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  const messages: Record<string, string> = {
    'nav.gettingStartedHeader': '新手必看',
    'nav.modelPlaza': '模型价格',
    'nav.customerShortcuts': '快捷功能',
    'home.switchToLight': '切换到浅色模式',
    'home.switchToDark': '切换到深色模式'
  }
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => messages[key] ?? key
    })
  }
})

function createTestRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/dashboard', component: { template: '<div />' } },
      { path: '/admin/dashboard', component: { template: '<div />' } },
      { path: '/keys', component: { template: '<div />' } },
      { path: '/profile', component: { template: '<div />' } },
      { path: '/custom/billing-rules', component: { template: '<div />' } },
      { path: '/custom/docs', component: { template: '<div />' } },
      { path: '/model-plaza', component: { template: '<div />' } }
    ]
  })
}

async function mountHeader(role: 'user' | 'admin' | null, path = '/dashboard') {
  authStore.user = role
    ? {
        username: 'tester',
        email: 'tester@example.test',
        role,
        balance: 10,
        frozen_balance: 0,
        avatar_url: ''
      }
    : null
  authStore.isAdmin = role === 'admin'
  const router = createTestRouter()
  await router.push(path)
  await router.isReady()
  const wrapper = mount(AppHeader, {
    global: {
      plugins: [router],
      mocks: { $t: (key: string) => key },
      stubs: {
        AnnouncementBell: { template: '<button data-testid="announcement-bell" />' },
        CustomerContactActions: { template: '<div data-testid="customer-contact-actions" />' },
        LocaleSwitcher: true,
        SubscriptionProgressMini: true
      }
    }
  })
  return { router, wrapper }
}

beforeEach(() => {
  vi.clearAllMocks()
  authStore.user = null
  authStore.isAdmin = false
  authStore.isSimpleMode = false
  appStore.cachedPublicSettings.model_plaza_enabled = true
})

describe('AppHeader customer shortcuts', () => {
  it('keeps announcements in the header and billing rules in the user menu', async () => {
    const { router, wrapper } = await mountHeader('user')
    expect(wrapper.find('[data-customer-header-toolbar]').exists()).toBe(false)
    expect(wrapper.find('[data-header-shortcut]').exists()).toBe(false)
    expect(wrapper.find('[data-customer-header-guide]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="customer-contact-actions"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="announcement-bell"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/custom/billing-rules"]').exists()).toBe(false)
    expect(wrapper.findAll('.console-media-link').map(link => link.attributes('href'))).toEqual([])
    expect(wrapper.find('details').exists()).toBe(false)
    expect(wrapper.find('a[href="/intelligence-test"]').exists()).toBe(false)
    await wrapper.get('button[aria-label="common.userMenu"]').trigger('click')
    const billingRules = wrapper.get('a[href="/custom/billing-rules"]')
    expect(billingRules.find('[data-studio-icon="dollar"]').exists()).toBe(true)
    await billingRules.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/custom/billing-rules')
    wrapper.unmount()
  })

  it('groups the header balance by thousands, matching the dashboard account card', async () => {
    const { wrapper } = await mountHeader('user')
    authStore.user!.balance = 997969.0194
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('$997,969.02')
    expect(wrapper.text()).not.toContain('$997969.02')
    wrapper.unmount()
  })

  it('does not duplicate pricing or documentation links in the customer header', async () => {
    const { wrapper } = await mountHeader('user')
    expect(wrapper.find('a[href="/model-plaza?embedded=1"]').exists()).toBe(false)
    expect(wrapper.find('a[href="/custom/docs"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('does not show customer shortcuts to administrators or visitors', async () => {
    const admin = await mountHeader('admin', '/admin/dashboard')
    expect(admin.wrapper.find('a[href="/custom/docs"]').exists()).toBe(false)
    expect(admin.wrapper.find('[data-header-shortcut]').exists()).toBe(false)
    expect(admin.wrapper.find('[data-testid="customer-contact-actions"]').exists()).toBe(false)
    expect(admin.wrapper.find('[data-testid="announcement-bell"]').exists()).toBe(true)
    const adminPricing = admin.wrapper.get('a[href="/model-plaza?embedded=1"]')
    expect(adminPricing.classes()).toContain('flex')
    expect(adminPricing.classes()).not.toContain('hidden')
    expect(adminPricing.find('[data-studio-icon="grid"]').exists()).toBe(true)
    admin.wrapper.unmount()

    const visitor = await mountHeader(null)
    expect(visitor.wrapper.find('[data-header-shortcut]').exists()).toBe(false)
    expect(visitor.wrapper.find('a[href="/model-plaza?embedded=1"]').exists()).toBe(false)
    visitor.wrapper.unmount()
  })

  it('keeps external docs available in the admin workspace', async () => {
    const customer = await mountHeader('user')
    expect(customer.wrapper.find('a[href="https://docs.example.test/"]').exists()).toBe(false)
    expect(customer.wrapper.find('[data-customer-header-guide]').exists()).toBe(false)
    customer.wrapper.unmount()

    const { wrapper } = await mountHeader('admin', '/admin/dashboard')
    const externalDocs = wrapper.get('a[href="https://docs.example.test/"]')
    expect(externalDocs.attributes('target')).toBe('_blank')
    expect(externalDocs.attributes('rel')).toContain('noopener')
    wrapper.unmount()
  })

  it('never hides customer action labels at narrower desktop widths', () => {
    expect(contactSource).not.toMatch(/customer-contact-action__label\s*\{[^}]*display:\s*none/s)
    expect(announcementSource).not.toMatch(/announcement-header-button__label\s*\{[^}]*display:\s*none/s)
  })

  it('shows the language switcher directly in the customer header', async () => {
    const { wrapper } = await mountHeader('user', '/dashboard')
    expect(wrapper.find('.studio-header-locale').exists()).toBe(true)
    wrapper.unmount()
  })
})


describe('shared header theme labels', () => {
  it.each([
    ['user', '/dashboard'],
    ['admin', '/admin/dashboard']
  ] as const)('keeps translated theme action names consistent for %s', async (role, path) => {
    setTheme('light')
    const { wrapper } = await mountHeader(role, path)
    try {
      const button = wrapper.get('button[title="切换到深色模式"]')
      expect(button.attributes('aria-label')).toBe('切换到深色模式')
      await button.trigger('click')
      expect(wrapper.get('button[title="切换到浅色模式"]').attributes('aria-label')).toBe('切换到浅色模式')
    } finally {
      wrapper.unmount()
      setTheme('light')
    }
  })
})
