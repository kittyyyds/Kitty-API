import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { ref } from 'vue'
import type { Group } from '@/types'
import { isTopDialog, registerDialog, unregisterDialog } from '@/components/common/dialogStack'
import ApiKeyGroupDialog from '../ApiKeyGroupDialog.vue'

vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key, locale: ref('zh') }),
}))
const makeGroup = (id: number, platform: Group['platform'], description = '') => ({
  id, platform, name: 'group-' + id, description, status: 'active', rate_multiplier: 1, subscription_type: 'standard',
} as Group)
const groups = [makeGroup(1, 'openai', 'Coding pool'), makeGroup(2, 'anthropic', 'Long context'), makeGroup(3, 'gemini'), makeGroup(4, 'deepseek'), makeGroup(5, 'video')]
let wrapper: VueWrapper | null = null
function setup(extra: Record<string, unknown> = {}) {
  wrapper = mount(ApiKeyGroupDialog, { attachTo: document.body, props: { modelValue: null, groups, ...extra }, global: { stubs: {
    GroupBadge: { props: ['name'], template: '<span>{{ name }}</span>' },
    GroupOptionItem: { props: ['name', 'description', 'userRateMultiplier', 'peakRateEnabled'], template: '<span :data-user-rate="userRateMultiplier" :data-peak="peakRateEnabled">{{ name }} {{ description }}</span>' },
    PlatformIcon: { props: ['platform'], template: '<span :data-platform="platform" />' },
    Icon: { props: ['name'], template: '<span :data-icon="name" />' },
  } } })
  return wrapper
}
const select = (selector: string) => document.body.querySelector<HTMLElement>(selector)!
async function open() { await wrapper!.get('[data-testid="key-group-dialog-trigger"]').trigger('click'); await flushPromises() }
beforeEach(() => { vi.clearAllMocks() })
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  unregisterDialog('key-editor-test')
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

describe('ApiKeyGroupDialog', () => {
  it('opens one centered dialog with every authorized group, search and real platform counts', async () => {
    setup({ modelValue: 2 }); await open()
    expect(select('[role="dialog"]')).toBeTruthy()
    expect(document.querySelectorAll('[role="option"]')).toHaveLength(5)
    expect(document.querySelectorAll('[role="option"][aria-selected="true"]')).toHaveLength(1)
    expect(select('[role="option"][aria-selected="true"]').dataset.groupId).toBe('2')
    expect(select('[data-category="all"]').textContent).toContain('5')
    expect(select('[data-category="openai"]').textContent).toContain('1')
    expect((select('[data-category="grok"]') as HTMLButtonElement).disabled).toBe(true)
    expect(document.activeElement).toBe(select('input[type="search"]'))
  })
  it('searches names and descriptions and combines search with a platform filter', async () => {
    setup(); await open(); const search = select('input') as HTMLInputElement
    search.value = ' LONG context '; search.dispatchEvent(new Event('input', { bubbles: true })); await flushPromises()
    expect(document.querySelectorAll('[role="option"]')).toHaveLength(1)
    expect(select('[role="option"]').dataset.groupId).toBe('2')
    select('[data-category="all"]').click(); await flushPromises()
    search.value = ''; search.dispatchEvent(new Event('input', { bubbles: true })); await flushPromises()
    select('[data-category="video"]').click(); await flushPromises()
    expect(select('[role="option"]').dataset.groupId).toBe('5')
  })
  it('selects only one group id and returns focus without submitting the parent form', async () => {
    setup({ userRates: { 2: .7 } }); await open()
    const submitted = vi.fn(); document.addEventListener('submit', submitted, { once: true })
    select('[data-group-id="2"]').click(); await flushPromises()
    expect(wrapper!.emitted('update:modelValue')).toEqual([[2]])
    expect(document.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(wrapper!.get('button').element)
    expect(submitted).not.toHaveBeenCalled()
    document.removeEventListener('submit', submitted)
  })
  it('Escape closes the child dialog while preserving the parent scroll lock', async () => {
    registerDialog('key-editor-test', 50)
    setup(); const parentEscape = vi.fn()
    document.addEventListener('keydown', parentEscape)
    await open(); select('input').dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises(); expect(document.querySelector('[role="dialog"]')).toBeNull()
    expect(document.body.classList.contains('modal-open')).toBe(true)
    expect(isTopDialog('key-editor-test')).toBe(true)
    expect(parentEscape).not.toHaveBeenCalled()
    expect(wrapper!.emitted('update:modelValue')).toBeUndefined(); document.removeEventListener('keydown', parentEscape)
  })
  it('traps Tab inside the nested picker instead of letting the parent form steal focus', async () => {
    setup(); const parentTab = vi.fn(); document.addEventListener('keydown', parentTab); await open()
    const first = select('[data-testid="key-group-dialog-close"]'); first.focus()
    first.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, bubbles: true, cancelable: true }))
    expect(document.activeElement?.getAttribute('data-group-id')).toBe('5')
    expect(parentTab).not.toHaveBeenCalled(); document.removeEventListener('keydown', parentTab)
  })
  it('supports arrow selection and does not treat IME confirmation as a group choice', async () => {
    setup(); await open(); const input = select('input')
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true }))
    expect(wrapper!.emitted('update:modelValue')).toBeUndefined()
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true, cancelable: true }))
    expect(document.activeElement?.getAttribute('data-group-id')).toBe('1')
  })
  it('keeps the overlay within the visible mobile viewport when the keyboard takes space', async () => {
    const viewport = Object.assign(new EventTarget(), { offsetTop: 0, offsetLeft: 0, width: 390, height: 844 })
    vi.stubGlobal('visualViewport', viewport)
    setup(); await open()
    const overlay = select('[data-testid="key-group-dialog-overlay"]')
    expect(overlay.style.height).toBe('844px')

    Object.assign(viewport, { offsetTop: 72, height: 432 })
    viewport.dispatchEvent(new Event('resize'))
    await flushPromises()
    expect(overlay.style.top).toBe('72px')
    expect(overlay.style.height).toBe('432px')
    expect(overlay.style.width).toBe('390px')
  })
  it('closes the entire picker via × or its backdrop without changing the form', async () => {
    setup(); await open(); select('[data-testid="key-group-dialog-close"]').click(); await flushPromises()
    await open(); select('[data-testid="key-group-dialog-overlay"]').click(); await flushPromises()
    expect(document.querySelector('[role="dialog"]')).toBeNull(); expect(wrapper!.emitted('update:modelValue')).toBeUndefined()
  })
  it('keeps an existing display-only group visible in the field without adding it to selectable permissions', async () => {
    setup({ modelValue: 99, displayGroup: makeGroup(99, 'openai') }); expect(wrapper!.text()).toContain('group-99'); await open()
    expect(document.querySelector('[data-group-id="99"]')).toBeNull()
    await wrapper!.setProps({ groups: [] }); await flushPromises()
    expect(document.querySelectorAll('[role="option"]')).toHaveLength(0)
  })
  it('preserves user-specific and peak-rate metadata on group rows and excludes inactive groups', async () => {
    setup({ groups: [{ ...groups[0], peak_rate_enabled: true }, { ...groups[1], status: 'inactive' }], userRates: { 1: .15 } }); await open()
    expect(select('[data-user-rate]').getAttribute('data-user-rate')).toBe('0.15')
    expect(select('[data-peak]').getAttribute('data-peak')).toBe('true')
    expect(document.querySelector('[data-group-id="2"]')).toBeNull()
  })
  it('releases its own scroll lock when unmounted while open', async () => {
    setup(); await open(); expect(document.body.classList.contains('modal-open')).toBe(true)
    wrapper!.unmount(); wrapper = null; expect(document.body.classList.contains('modal-open')).toBe(false)
  })
})
