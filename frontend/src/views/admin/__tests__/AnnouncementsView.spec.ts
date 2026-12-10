import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import AnnouncementsView from '../AnnouncementsView.vue'

const { list, stats, togglePin, toggleCategoryPin, create, showSuccess, showError } = vi.hoisted(() => ({
  list: vi.fn(),
  stats: vi.fn(),
  togglePin: vi.fn(),
  toggleCategoryPin: vi.fn(),
  create: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    announcements: {
      list,
      stats,
      togglePin,
      toggleCategoryPin,
      create,
      update: vi.fn(),
      delete: vi.fn(),
      getReadStatus: vi.fn()
    },
    groups: {
      getAll: vi.fn().mockResolvedValue([])
    }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess,
    showError
  })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key
    })
  }
})

vi.mock('@/composables/usePersistedPageSize', () => ({
  getPersistedPageSize: () => 20
}))

enableAutoUnmount(afterEach)

const announcementRow = {
  id: 1,
  title: 'System Maintenance',
  content: 'Body',
  category: 'system' as const,
  status: 'active' as const,
  notify_mode: 'silent' as const,
  is_pinned: false,
  is_category_pinned: false,
  read_count: 5,
  targeting: { any_of: [] },
  created_at: '2026-10-01T00:00:00Z',
  updated_at: '2026-10-01T00:00:00Z'
}

const mountView = () =>
  mount(AnnouncementsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>' },
        DataTable: {
          props: ['columns', 'data'],
          template: `<div><div v-for="row in data" :key="row.id" :data-row-id="row.id"><slot name="cell-title" :value="row.title" :row="row" /><slot name="cell-category" :value="row.category" :row="row" /><slot name="cell-read_count" :value="row.read_count" :row="row" /><slot name="cell-actions" :row="row" /></div></div>`
        },
        BaseDialog: {
          props: ['show'],
          template: '<div v-if="show"><slot /><slot name="footer" /></div>'
        },
        ConfirmDialog: true,
        Select: true,
        EmptyState: true,
        Pagination: true,
        Icon: true,
        AnnouncementTargetingEditor: { template: '<div data-testid="targeting-editor" />' },
        AnnouncementReadStatusDialog: true,
        AnnouncementPopup: true,
        AnnouncementContent: true
      }
    }
  })

describe('admin AnnouncementsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    list.mockResolvedValue({ items: [announcementRow], total: 1, page: 1, pages: 1, page_size: 20 })
    stats.mockResolvedValue({ total: 4, active: 2, global_pinned: 1, category_pinned: 2 })
    togglePin.mockResolvedValue({
      announcement: { ...announcementRow, is_pinned: true },
      replaced_announcement_id: 9
    })
    toggleCategoryPin.mockResolvedValue({
      announcement: { ...announcementRow, is_category_pinned: true }
    })
  })

  it('loads stats, filters by category, and toggles global/category pins', async () => {
    const wrapper = mountView()
    await flushPromises()

    const statsGrid = wrapper.get('[data-testid="announcement-stats"]')
    expect(statsGrid.text()).toContain('4')
    expect(wrapper.get('[data-row-id="1"]').text()).toContain('admin.announcements.readCountShort')

    await wrapper.get('[data-testid="category-filter-pricing"]').trigger('click')
    await flushPromises()
    expect(list).toHaveBeenLastCalledWith(
      1,
      20,
      expect.objectContaining({ category: 'pricing' }),
      expect.any(Object)
    )

    await wrapper.findAll('button').find((b) => b.text() === 'admin.announcements.pinGlobal')!.trigger('click')
    await flushPromises()
    expect(togglePin).toHaveBeenCalledWith(1)
    expect(showSuccess).toHaveBeenCalledWith('admin.announcements.pinGlobalReplaced')
  })

  it('supports Markdown toolbar insertion and preserves targeting in editor modal', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.findAll('button').find((b) => b.text().includes('admin.announcements.createAnnouncement'))!.trigger('click')
    expect(wrapper.find('[data-testid="targeting-editor"]').exists()).toBe(true)

    const boldBtn = wrapper.get('[data-testid="markdown-toolbar"] button')
    await boldBtn.trigger('click')
    const textarea = wrapper.get('textarea')
    expect((textarea.element as HTMLTextAreaElement).value).toContain('**text**')
  })
})
