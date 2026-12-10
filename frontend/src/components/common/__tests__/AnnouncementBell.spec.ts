import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import AnnouncementBell from '../AnnouncementBell.vue'
import { useAnnouncementStore } from '@/stores/announcements'

const { markRead, showError, showSuccess } = vi.hoisted(() => ({ markRead: vi.fn(), showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/api', () => ({ announcementsAPI: { markRead } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/utils/format', () => ({ formatRelativeTime: () => 'now', formatRelativeWithDateTime: () => 'now' }))
enableAutoUnmount(afterEach)
beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  vi.spyOn(console, 'error').mockImplementation(() => {})
  useAnnouncementStore().announcements = [{ id: 1, title: 'Notice', content: 'Details', notify_mode: 'silent', created_at: '2026-09-30', updated_at: '2026-09-30' }]
})
afterEach(() => { vi.restoreAllMocks(); document.body.style.overflow = '' })

describe('announcement read confirmation', () => {
  it('keeps a failed read confirmation open and only reports success after retry', async () => {
    markRead.mockRejectedValue(new Error('offline'))
    const wrapper = mount(AnnouncementBell, { global: { stubs: { Teleport: true, Transition: true, Icon: true } } })
    await wrapper.get('button').trigger('click')
    await wrapper.get('.announcement-list-item').trigger('click')
    await flushPromises()
    expect(markRead).not.toHaveBeenCalled()
    const confirm = () => wrapper.findAll('button').find(button => button.text() === 'announcements.markRead')!
    await confirm().trigger('click')
    await flushPromises()
    expect(markRead).toHaveBeenCalledTimes(1)
    expect(showSuccess).not.toHaveBeenCalled()
    expect(showError).toHaveBeenCalled()
    expect(wrapper.find('.markdown-body').exists()).toBe(true)
    markRead.mockResolvedValue(undefined)
    await confirm().trigger('click')
    await flushPromises()
    expect(showSuccess).toHaveBeenCalledWith('announcements.markedAsRead')
    expect(wrapper.find('.markdown-body').exists()).toBe(false)
    expect(useAnnouncementStore().unreadCount).toBe(0)
  })

  it('blocks duplicate confirmation and ignores completion after an identity reset', async () => {
    const store = useAnnouncementStore()
    const notice = { ...store.announcements[0] }
    let finish!: () => void
    markRead.mockReturnValueOnce(new Promise<void>(resolve => { finish = resolve }))
    const wrapper = mount(AnnouncementBell, { global: { stubs: { Teleport: true, Transition: true, Icon: true } } })
    const openHistory = () => wrapper.get('.announcement-header-button').trigger('click')
    const openDetail = () => wrapper.get('.announcement-list-item').trigger('click')
    const confirm = () => wrapper.findAll('button').find(button => button.text() === 'announcements.markRead')!

    await openHistory()
    await openDetail()
    await confirm().trigger('click')
    expect(confirm().attributes('disabled')).toBeDefined()
    await confirm().trigger('click')
    expect(markRead).toHaveBeenCalledTimes(1)

    store.reset()
    await wrapper.vm.$nextTick()
    expect(wrapper.findAllComponents({ name: 'BaseDialog' }).map(dialog => dialog.props('show'))).toEqual([false, false])

    store.announcements = [notice]
    await openHistory()
    await openDetail()
    finish()
    await flushPromises()
    expect(confirm().attributes('disabled')).toBeUndefined()
    expect(store.unreadCount).toBe(1)
    expect(showError).not.toHaveBeenCalled()
    expect(showSuccess).not.toHaveBeenCalled()
  })

  it('filters announcements by category and resets empty category filters', async () => {
    useAnnouncementStore().announcements = [
      { id: 1, title: 'Global Note', content: 'Sys', category: 'system', is_pinned: true, notify_mode: 'silent', created_at: '2026-09-30', updated_at: '2026-09-30' },
      { id: 2, title: 'Price Update', content: 'Rate', category: 'pricing', is_category_pinned: true, notify_mode: 'silent', created_at: '2026-09-30', updated_at: '2026-09-30' }
    ]
    const wrapper = mount(AnnouncementBell, { global: { stubs: { Teleport: true, Transition: true, Icon: true } } })
    await wrapper.get('button.announcement-header-button').trigger('click')

    expect(wrapper.findAll('.announcement-list-item')).toHaveLength(2)
    expect(wrapper.text()).toContain('announcements.globalPinned')
    expect(wrapper.text()).toContain('announcements.categoryPinned')

    await wrapper.get('[data-announcement-category="pricing"]').trigger('click')
    expect(wrapper.findAll('.announcement-list-item')).toHaveLength(1)
    expect(wrapper.get('.announcement-list-item').text()).toContain('Price Update')

    await wrapper.get('[data-announcement-category="model"]').trigger('click')
    expect(wrapper.findAll('.announcement-list-item')).toHaveLength(0)
    expect(wrapper.text()).toContain('announcements.emptyCategory')

    await wrapper.findAll('button').find(b => b.text() === 'announcements.showAll')!.trigger('click')
    expect(wrapper.findAll('.announcement-list-item')).toHaveLength(2)
  })
})
