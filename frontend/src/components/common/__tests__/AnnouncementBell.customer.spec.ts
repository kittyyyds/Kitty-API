import { mount } from '@vue/test-utils'
import { reactive, ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'

import AnnouncementBell from '../AnnouncementBell.vue'

const announcementStore = reactive({
  announcements: ref([]),
  loading: ref(false),
  unreadCount: 2,
  markAsRead: vi.fn(),
  markAllAsRead: vi.fn(),
})

const appStore = {
  showError: vi.fn(),
  showSuccess: vi.fn(),
}

vi.mock('@/stores/announcements', () => ({
  useAnnouncementStore: () => announcementStore,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => {
        if (key === 'announcements.title') return '公告'
        if (key === 'announcements.unread') return '未读'
        return key
      },
    }),
  }
})

describe('AnnouncementBell customer trigger', () => {
  it('shows an unread count with a visual cap and an exact accessible label', async () => {
    const wrapper = mount(AnnouncementBell, {
      global: {
        stubs: {
          Teleport: true,
          Transition: false,
        },
      },
    })

    const trigger = wrapper.get('button.announcement-header-button')
    const badge = () => trigger.find('[data-testid="announcement-header-count"]')
    expect(trigger.text()).toContain('公告')
    expect(trigger.attributes('aria-label')).toBe('公告 · 未读 2')
    expect(trigger.classes()).toContain('announcement-header-button--unread')
    expect(trigger.find('[data-studio-icon="bell"]').exists()).toBe(true)
    expect(badge().text()).toBe('2')
    expect(badge().attributes('aria-hidden')).toBe('true')

    announcementStore.unreadCount = 124
    await wrapper.vm.$nextTick()
    expect(badge().text()).toBe('99+')
    expect(trigger.attributes('aria-label')).toBe('公告 · 未读 124')

    announcementStore.unreadCount = 0
    await wrapper.vm.$nextTick()
    expect(badge().exists()).toBe(false)
    expect(trigger.attributes('aria-label')).toBe('公告 · 未读 0')

    wrapper.unmount()
  })
})
