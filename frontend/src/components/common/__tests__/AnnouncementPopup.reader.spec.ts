import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import AnnouncementPopup from '../AnnouncementPopup.vue'
import { useAnnouncementStore } from '@/stores/announcements'
import type { UserAnnouncement } from '@/types'

const { list, markRead, locale } = vi.hoisted(() => ({ list: vi.fn(), markRead: vi.fn(), locale: { value: 'zh' } }))
vi.mock('@/api', () => ({ announcementsAPI: { list, markRead } }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale }) }))
vi.mock('@/utils/format', () => ({ formatRelativeWithDateTime: () => 'now' }))
enableAutoUnmount(afterEach)
const notice = (id: number): UserAnnouncement => ({
  id, title: `Title ${id}`, content: `## Content ${id}`, notify_mode: 'popup', created_at: '2026-12-10', updated_at: '2026-12-10',
})
const options = { attachTo: document.body, global: { stubs: { Teleport: true, Transition: true } } }
async function open(ids = [1, 2, 3]) {
  const store = useAnnouncementStore()
  list.mockResolvedValue(ids.map(notice))
  await store.fetchAnnouncements()
  return store
}
beforeEach(() => {
  setActivePinia(createPinia())
  vi.resetAllMocks()
  locale.value = 'zh'
  markRead.mockResolvedValue(undefined)
  vi.spyOn(console, 'error').mockImplementation(() => {})
})
afterEach(() => { vi.restoreAllMocks(); document.body.innerHTML = ''; document.body.style.overflow = '' })

describe('stable announcement reader controls', () => {
  it('keeps one dialog while paging, shows position/unread count and finishes the last page', async () => {
    await open()
    const wrapper = mount(AnnouncementPopup, options)
    const dialog = wrapper.get('[role="dialog"]').element
    const body = wrapper.get('.announcement-reader-body').element
    const next = () => wrapper.get('[data-testid="announcement-popup-dismiss"]')
    expect(wrapper.get('[data-testid="announcement-popup-position"]').text()).toBe('第 1 条 / 共 3 条')
    expect(wrapper.get('[data-testid="announcement-popup-unread"]').text()).toBe('未读 3')
    expect(wrapper.get('[data-testid="announcement-popup-previous"]').attributes('disabled')).toBeDefined()
    body.scrollTop = 250
    await next().trigger('click'); await flushPromises()
    expect(wrapper.get('[role="dialog"]').element).toBe(dialog)
    expect(body.scrollTop).toBe(0)
    expect(wrapper.get('h2').text()).toBe('Title 2')
    expect(wrapper.get('[data-testid="announcement-popup-position"]').text()).toBe('第 2 条 / 共 3 条')
    expect(wrapper.get('[data-testid="announcement-popup-unread"]').text()).toBe('未读 2')
    await wrapper.get('[data-testid="announcement-popup-previous"]').trigger('click')
    expect(wrapper.get('h2').text()).toBe('Title 1')
    await next().trigger('click'); await flushPromises()
    expect(markRead.mock.calls).toEqual([[1]])
    await next().trigger('click'); await flushPromises()
    expect(next().text()).toBe('完成')
    await next().trigger('click'); await flushPromises()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    expect(markRead.mock.calls).toEqual([[1], [2], [3]])
  })

  it('disables repeated confirmation, keeps a failed page visible and allows retry', async () => {
    await open([1, 2])
    let reject!: (error: Error) => void
    markRead.mockReturnValueOnce(new Promise<void>((_, rej) => { reject = rej }))
    const wrapper = mount(AnnouncementPopup, options)
    await wrapper.get('[data-testid="announcement-popup-dismiss"]').trigger('click')
    expect(wrapper.get('[data-testid="announcement-popup-dismiss"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-testid="announcement-popup-dismiss"]').trigger('click')
    expect(markRead).toHaveBeenCalledTimes(1)
    reject(new Error('offline')); await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('重试')
    expect(wrapper.get('h2').text()).toBe('Title 1')
    await wrapper.get('[data-testid="announcement-popup-dismiss"]').trigger('click'); await flushPromises()
    expect(wrapper.get('h2').text()).toBe('Title 2')
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
  })

  it('lets × close a pending confirmation without reopening or confirming later pages', async () => {
    const store = await open()
    let finish!: () => void
    markRead.mockReturnValueOnce(new Promise<void>(resolve => { finish = resolve }))
    const wrapper = mount(AnnouncementPopup, options)
    await wrapper.get('[data-testid="announcement-popup-dismiss"]').trigger('click')
    await wrapper.get('[data-testid="announcement-popup-close"]').trigger('click')
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    finish(); await flushPromises()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    expect(store.unreadCount).toBe(2)
    expect(markRead.mock.calls).toEqual([[1]])
  })

  it('treats Escape as whole-reader close and restores focus and body scrolling', async () => {
    await open()
    const trigger = document.createElement('button')
    document.body.append(trigger); trigger.focus()
    document.body.style.overflow = 'scroll'
    const wrapper = mount(AnnouncementPopup, options)
    await flushPromises()
    expect(document.body.style.overflow).toBe('hidden')
    await wrapper.get('[role="dialog"]').trigger('keydown', { key: 'Escape' })
    expect(document.body.style.overflow).toBe('scroll')
    expect(document.activeElement).toBe(trigger)
    expect(markRead).not.toHaveBeenCalled()
  })

  it('keeps Escape available when the focused confirmation button is disabled', async () => {
    const store = await open()
    let finish!: () => void
    markRead.mockReturnValueOnce(new Promise<void>(resolve => { finish = resolve }))
    const wrapper = mount(AnnouncementPopup, options)
    await flushPromises()
    const next = wrapper.get<HTMLButtonElement>('[data-testid="announcement-popup-dismiss"]')
    next.element.focus()
    await next.trigger('click')
    const dialog = wrapper.get('[role="dialog"]')
    expect(document.activeElement).toBe(dialog.element)
    await dialog.trigger('keydown', { key: 'Escape' })
    finish()
    await flushPromises()
    expect(store.currentPopup).toBeNull()
    expect(store.unreadCount).toBe(2)
    expect(markRead.mock.calls).toEqual([[1]])
  })

  it('keeps admin preview isolated from a live reader and releases only its own scroll lock', async () => {
    const store = await open()
    const reader = mount(AnnouncementPopup, options)
    const preview = mount(AnnouncementPopup, { ...options, props: { preview: true, announcement: notice(99) } })
    await preview.get('[data-testid="announcement-popup-dismiss"]').trigger('click')
    expect(preview.emitted('close')).toHaveLength(1)
    expect(store.currentPopup?.id).toBe(1)
    expect(markRead).not.toHaveBeenCalled()
    preview.unmount()
    expect(document.body.style.overflow).toBe('hidden')
    reader.unmount()
    expect(document.body.style.overflow).toBe('')
  })

  it('closes immediately on reset and ignores late read completion', async () => {
    const store = await open()
    let finish!: () => void
    markRead.mockReturnValueOnce(new Promise<void>(resolve => { finish = resolve }))
    const wrapper = mount(AnnouncementPopup, options)
    await wrapper.get('[data-testid="announcement-popup-dismiss"]').trigger('click')
    store.reset(); await wrapper.vm.$nextTick()
    finish(); await flushPromises()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    expect(store.announcements).toEqual([])
  })

  it('provides English navigation without changing locale files', async () => {
    await open([1])
    locale.value = 'en'
    const wrapper = mount(AnnouncementPopup, options)
    expect(wrapper.get('[data-testid="announcement-popup-position"]').text()).toBe('1 of 1')
    expect(wrapper.get('[data-testid="announcement-popup-dismiss"]').text()).toBe('Done')
    expect(wrapper.get('[data-testid="announcement-popup-close"]').attributes('aria-label')).toBe('Close announcements')
  })
})
