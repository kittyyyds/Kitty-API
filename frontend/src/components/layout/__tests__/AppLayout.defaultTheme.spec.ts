import { existsSync, readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { ref } from 'vue'
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import AppLayout from '../AppLayout.vue'

const app = vi.hoisted(() => ({ sidebarCollapsed: false }))
vi.mock('@/stores', () => ({ useAppStore: () => app }))

const route = vi.hoisted(() => ({ path: '/dashboard', meta: {} }))
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: ref('zh-CN') }) }))
vi.mock('@/features/studio-demo/mode', () => ({ studioDemo: false }))

const auth = vi.hoisted(() => ({ isAdmin: false, user: { role: 'user' } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))

vi.mock('@/stores/onboarding', () => ({
  useOnboardingStore: () => ({ setReplayCallback: vi.fn() })
}))

vi.mock('@/composables/useOnboardingTour', () => ({
  useOnboardingTour: () => ({ replayTour: vi.fn() })
}))

vi.mock('../AppSidebar.vue', () => ({
  default: { template: '<aside data-testid="sidebar" />' }
}))

vi.mock('../AppHeader.vue', () => ({
  default: { template: '<header data-testid="header" />' }
}))

vi.mock('../CustomerPageTabs.vue', () => ({
  default: { template: '<nav data-testid="page-tabs" />' }
}))

const directory = dirname(fileURLToPath(import.meta.url))
const sourceRoot = resolve(directory, '../../..')
const appSource = readFileSync(resolve(sourceRoot, 'App.vue'), 'utf8')
const layoutSource = readFileSync(resolve(directory, '../AppLayout.vue'), 'utf8')
const styleSource = readFileSync(resolve(sourceRoot, 'style.css'), 'utf8')
const consoleThemePath = resolve(sourceRoot, 'styles/console-theme.css')

afterEach(() => {
  document.body.className = ''
})

beforeEach(() => { auth.isAdmin = false; route.path = '/dashboard'; app.sidebarCollapsed = false })

describe('Editorial application layout', () => {
  it('uses the standard shell for an ordinary customer without mutating the body theme', () => {
    document.body.classList.add('existing-body-class')

    const wrapper = mount(AppLayout, {
      slots: { default: '<section data-testid="content">content</section>' }
    })

    expect(wrapper.classes()).toEqual(
      expect.arrayContaining(['min-h-screen', 'kitty-console-shell', 'kitty-studio-shell', 'kitty-customer-shell'])
    )
    expect(wrapper.classes()).not.toContain('customer-console-shell')
    expect(wrapper.find('.bg-mesh-gradient').exists()).toBe(false)
    expect(wrapper.get('[data-testid="content"]').text()).toBe('content')
    expect(document.body.className).toBe('existing-body-class')

    wrapper.unmount()
    expect(document.body.className).toBe('existing-body-class')
  })

  it('puts the related-page tabs above customer content and leaves them out for administrators', () => {
    const customer = mount(AppLayout, {
      slots: { default: '<section data-testid="content">content</section>' }
    })
    expect(customer.get('[aria-current="page"]').text()).toBe('nav.dashboard')
    expect(customer.get('time').attributes('datetime')).toMatch(/^\d{4}-\d{2}-\d{2}$/)
    expect(Array.from(customer.get('main').element.children).slice(-2).map(child => child.getAttribute('data-testid'))).toEqual(['page-tabs', 'content'])
    customer.unmount()

    auth.isAdmin = true
    route.path = '/admin/dashboard'
    const admin = mount(AppLayout, {
      slots: { default: '<section data-testid="content">content</section>' }
    })
    expect(admin.find('[data-testid="page-tabs"]').exists()).toBe(false)
    admin.unmount()
  })

  it('scopes the homepage-matched console theme without mutating the body', () => {
    document.body.classList.add('existing-body-class')

    const wrapper = mount(AppLayout, {
      slots: { default: '<section data-testid="content">content</section>' }
    })

    expect(wrapper.attributes('data-console-shell')).toBe('true')
    expect(wrapper.classes()).toContain('kitty-console-shell')
    expect(layoutSource).toContain("import '@/styles/console-theme.css'")
    expect(existsSync(consoleThemePath)).toBe(true)
    expect(document.body.className).toBe('existing-body-class')
    wrapper.unmount()
  })

  it('preserves administrator dimensions while sharing the customer theme with portaled controls', () => {
    auth.isAdmin = true
    route.path = '/admin/dashboard'
    const wrapper = mount(AppLayout)
    expect(wrapper.classes()).toContain('kitty-admin-shell')
    expect(wrapper.classes()).not.toContain('kitty-customer-shell')
    expect(wrapper.get('.kitty-console-main').classes()).toContain('lg:ml-[230px]')
    expect(wrapper.get('main').classes()).toContain('is-admin-content')
    expect(wrapper.find('.bg-mesh-gradient').exists()).toBe(false)
    expect(document.documentElement.classList.contains('kitty-console-theme')).toBe(true)
    wrapper.unmount()
    expect(document.documentElement.classList.contains('kitty-console-theme')).toBe(false)
  })

  it('uses the customer workspace for administrators visiting customer routes', () => {
    auth.isAdmin = true
    const wrapper = mount(AppLayout)
    expect(wrapper.classes()).toContain('kitty-customer-shell')
    expect(wrapper.find('[data-testid="page-tabs"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('places the full-window header outside the sidebar-offset main column', () => {
    const wrapper = mount(AppLayout)
    const header = wrapper.get('[data-testid="header"]').element
    expect(header.parentElement).toBe(wrapper.element)
    expect(wrapper.get('[data-testid="sidebar"]').element.parentElement).toBe(wrapper.element)
    expect(wrapper.get('.kitty-console-main').find('header').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shares a collapse marker between the sidebar width and content offset', () => {
    app.sidebarCollapsed = true
    const wrapper = mount(AppLayout)
    expect(wrapper.classes()).toContain('is-sidebar-collapsed')
    expect(wrapper.get('.kitty-console-main').classes()).toContain('lg:ml-[72px]')
    wrapper.unmount()
  })

  it('keeps contained workspaces below the header without a second viewport-height column', () => {
    const wrapper = mount(AppLayout, { props: { contained: true } })
    expect(wrapper.classes()).toEqual(expect.arrayContaining(['app-layout-contained', 'h-dvh', 'flex', 'flex-col']))
    expect(wrapper.get('.kitty-console-main').classes()).toContain('flex-1')
    expect(wrapper.get('.kitty-console-main').classes()).not.toContain('h-full')
    wrapper.unmount()
  })

  it('removes the centered customer width cap while keeping overrides scoped to page wrappers', () => {
    const css = readFileSync(resolve(sourceRoot, 'styles/kitty-studio.css'), 'utf8')
    expect(css).not.toContain('max-width: 1580px')
    expect(css).toContain('.kitty-console-content:is(.is-customer-content, .is-admin-content)')
    expect(css).toContain('.kitty-console-content > :where(div, section, article)')
    expect(css).toContain('margin-inline-start: calc(var(--studio-sidebar-width) + var(--studio-window-gutter)) !important')
    expect(css).toContain('.kitty-console-sidebar[data-mobile-open="false"]')
  })

  it('keeps the retired customer scene and theme out of the application sources', () => {
    for (const marker of [
      'CustomerConsoleScene',
      'VITE_KITTY_SCENE_VARIANT',
      'CUSTOMER_CONSOLE_VARIANT_CLASS',
      'customer-console-theme',
      'customer-console-variant'
    ]) {
      expect(appSource).not.toContain(marker)
      expect(layoutSource).not.toContain(marker)
      expect(styleSource).not.toContain(marker)
    }
  })
})
