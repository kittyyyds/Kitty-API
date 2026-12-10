import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { nextTick, reactive, ref } from 'vue'
import AnnouncementBell from '../AnnouncementBell.vue'
import AnnouncementPopup from '../AnnouncementPopup.vue'
import AnnouncementContent from '../AnnouncementContent.vue'

const state = reactive({ announcements: ref<any[]>([]), loading:ref(false), unreadCount:ref(0), currentPopup:ref(null as any), markAsRead:vi.fn(), markAllAsRead:vi.fn(), dismissPopup:vi.fn() })
vi.mock('@/stores/announcements', () => ({ useAnnouncementStore: () => state }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError:vi.fn(), showSuccess:vi.fn() }) }))
vi.mock('vue-i18n', async () => ({ ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'), useI18n: () => ({ t:(key:string) => key, locale: { value: 'zh' } }) }))
vi.mock('@/utils/format', () => ({ formatRelativeTime:(value:string) => value, formatRelativeWithDateTime:(value:string) => value }))
const announcement = { id:1, title:'站点公告', content:'**通知**<script>alert(1)</script><img src=x onerror="alert(2)">', created_at:'2026-11-27T02:00:00Z', read_at:null }
const wrappers: ReturnType<typeof mount>[] = []
afterEach(() => { wrappers.splice(0).forEach(w => w.unmount()); document.body.innerHTML=''; vi.clearAllMocks() })
beforeEach(() => { state.announcements=[{...announcement}]; state.unreadCount=1; state.currentPopup=null; state.markAsRead.mockResolvedValue(true) })

describe('shared announcement surfaces', () => {
  it('uses stacked accessible dialogs and closes only the detail on Escape', async () => {
    const wrapper=mount(AnnouncementBell,{attachTo:document.body}); wrappers.push(wrapper)
    await wrapper.get('.announcement-header-button').trigger('click')
    expect(document.querySelector('.announcement-list-dialog')).not.toBeNull()
    const item=document.querySelector<HTMLButtonElement>('.announcement-list-item')!
    item.click(); await flushPromises()
    expect(document.querySelectorAll('[role=dialog]')).toHaveLength(2)
    expect(document.querySelector('.announcement-detail-dialog .announcement-content')).not.toBeNull()
    document.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape'})); await nextTick()
    expect(wrapper.findAllComponents({name:'BaseDialog'}).map(w=>w.props('show'))).toEqual([true,false])
    expect(document.body.classList.contains('modal-open')).toBe(true)
  })
  it('renders preview and automatic popup in the same reader with separate close actions', async () => {
    const wrapper=mount(AnnouncementPopup,{props:{preview:true,announcement},attachTo:document.body}); wrappers.push(wrapper)
    expect(document.querySelector('.announcement-reader .markdown-body strong')?.textContent).toBe('通知')
    expect(document.querySelector('.announcement-reader .markdown-body script')).toBeNull()
    expect(document.querySelector('.announcement-reader .markdown-body img')?.hasAttribute('onerror')).toBe(false)
    const close = document.querySelector<HTMLButtonElement>('[data-testid="announcement-popup-close"]')!
    close.click()
    expect(wrapper.emitted('close')).toHaveLength(1)
    expect(state.dismissPopup).not.toHaveBeenCalled()
    state.currentPopup=announcement
    await wrapper.setProps({preview:false})
    expect(document.querySelector('[data-testid="announcement-popup-close"]')).toBe(close)
    close.click()
    expect(state.dismissPopup).toHaveBeenCalledTimes(1)
  })
  it('sanitizes announcement HTML in the shared renderer', () => {
    const wrapper=mount(AnnouncementContent,{props:{announcement}}); wrappers.push(wrapper)
    expect(wrapper.html()).toContain('<strong>通知</strong>')
    expect(wrapper.find('script').exists()).toBe(false)
    expect(wrapper.find('img').attributes('onerror')).toBeUndefined()
  })
})
