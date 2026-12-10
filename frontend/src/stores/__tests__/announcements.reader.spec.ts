import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useAnnouncementStore } from '../announcements'
import type { UserAnnouncement } from '@/types'

const { list, markRead } = vi.hoisted(() => ({ list: vi.fn(), markRead: vi.fn() }))
vi.mock('@/api', () => ({ announcementsAPI: { list, markRead } }))
const notice = (id: number, patch: Partial<UserAnnouncement> = {}): UserAnnouncement => ({
  id, title: `Notice ${id}`, content: `Content ${id}`, notify_mode: 'popup',
  created_at: '2026-12-10', updated_at: '2026-12-10', ...patch,
})
function deferred<T = void>() {
  let resolve!: (value: T) => void
  let reject!: (reason: Error) => void
  const promise = new Promise<T>((res, rej) => { resolve = res; reject = rej })
  return { promise, resolve, reject }
}
async function open(items = [notice(1), notice(2), notice(3)]) {
  const store = useAnnouncementStore()
  list.mockResolvedValue(items)
  await store.fetchAnnouncements()
  return store
}
beforeEach(() => {
  setActivePinia(createPinia())
  vi.resetAllMocks()
  markRead.mockResolvedValue(undefined)
  vi.spyOn(console, 'error').mockImplementation(() => {})
})
afterEach(() => vi.restoreAllMocks())

describe('announcement reader snapshot and confirmations', () => {
  it('finds old unread popups after more than twenty read or silent announcements', async () => {
    const prefix = Array.from({ length: 30 }, (_, i) => notice(i + 100, i % 2 ? { notify_mode: 'silent' } : { read_at: 'read' }))
    const store = await open([...prefix, notice(1), notice(2)])
    expect(list).toHaveBeenCalledWith(false)
    expect(store.popupTotal).toBe(2)
    expect(store.currentPopup?.id).toBe(1)
  })

  it('keeps every eligible page in large batches', async () => {
    const store = await open(Array.from({ length: 43 }, (_, i) => notice(i + 1)))
    expect(store.popupTotal).toBe(43)
  })

  it('keeps the denominator stable and revisits confirmed pages without another write', async () => {
    const store = await open()
    expect(await store.nextPopup()).toBe(true)
    expect([store.popupPosition, store.popupTotal, store.unreadCount, store.currentPopup?.id]).toEqual([2, 3, 2, 2])
    expect(store.previousPopup()).toBe(true)
    expect(store.currentPopup?.read_at).toBeTruthy()
    expect(store.currentPopup?.content).toBe('Content 1')
    await store.nextPopup()
    expect(markRead.mock.calls).toEqual([[1]])
    expect(store.currentPopup?.id).toBe(2)
  })

  it('stays on the failed page and permits retry, including on the last page', async () => {
    const store = await open([notice(1)])
    markRead.mockRejectedValueOnce(new Error('offline'))
    expect(await store.nextPopup()).toBe(false)
    expect(store.popupReadError).toBe(true)
    expect(store.popupMarking).toBe(false)
    expect(store.popupPosition).toBe(1)
    expect(store.unreadCount).toBe(1)
    expect(await store.nextPopup()).toBe(true)
    expect(store.currentPopup).toBeNull()
    expect(store.unreadCount).toBe(0)
    expect(markRead.mock.calls).toEqual([[1], [1]])
  })

  it('blocks double confirmation and previous navigation while a request is pending', async () => {
    const store = await open()
    const pending = deferred()
    markRead.mockReturnValueOnce(pending.promise)
    const first = store.nextPopup()
    expect(await store.nextPopup()).toBe(false)
    expect(store.previousPopup()).toBe(false)
    expect(store.popupMarking).toBe(true)
    expect(markRead).toHaveBeenCalledTimes(1)
    pending.resolve()
    await first
    expect(store.popupPosition).toBe(2)
  })

  it('closes the entire batch without any read writes or reopening it on refresh', async () => {
    const store = await open()
    store.dismissPopup()
    await store.fetchAnnouncements(true)
    expect(store.currentPopup).toBeNull()
    expect(store.unreadCount).toBe(3)
    expect(markRead).not.toHaveBeenCalled()
    store.reset()
    await store.fetchAnnouncements()
    expect(store.popupTotal).toBe(3)
  })

  it('does not mark remaining pages when closing after one confirmation', async () => {
    const store = await open()
    await store.nextPopup()
    store.dismissPopup()
    expect(store.unreadCount).toBe(2)
    expect(markRead.mock.calls).toEqual([[1]])
  })

  it('does not advance a new popup session when an old confirmation completes after close', async () => {
    const store = await open([notice(1)])
    const pending = deferred()
    markRead.mockReturnValueOnce(pending.promise)
    const confirmation = store.nextPopup()
    store.dismissPopup()
    list.mockResolvedValue([notice(1), notice(2), notice(3)])
    await store.fetchAnnouncements(true)
    expect(store.currentPopup?.id).toBe(2)
    pending.resolve()
    expect(await confirmation).toBe(false)
    expect(store.currentPopup?.id).toBe(2)
    expect(store.popupPosition).toBe(1)
    expect(store.popupMarking).toBe(false)
    expect(store.unreadCount).toBe(2)
  })

  it('does not apply a former login confirmation to the same ID in a new login', async () => {
    const store = await open([notice(1)])
    const old = deferred(), current = deferred()
    markRead.mockReturnValueOnce(old.promise).mockReturnValueOnce(current.promise)
    const oldNext = store.nextPopup()
    store.reset()
    await store.fetchAnnouncements()
    const newNext = store.nextPopup()
    old.resolve()
    expect(await oldNext).toBe(false)
    expect(store.currentPopup?.id).toBe(1)
    expect(store.unreadCount).toBe(1)
    expect(store.popupMarking).toBe(true)
    current.resolve()
    await newNext
    expect(store.unreadCount).toBe(0)
    expect(store.currentPopup).toBeNull()
  })

  it('allows successful confirmation across an ordinary refresh', async () => {
    const store = await open()
    const pending = deferred()
    markRead.mockReturnValueOnce(pending.promise)
    const confirmation = store.nextPopup()
    await store.fetchAnnouncements(true)
    pending.resolve()
    expect(await confirmation).toBe(true)
    expect(store.popupPosition).toBe(2)
    expect(store.unreadCount).toBe(2)
  })

  it('does not resurrect unread state when a stale list completes after a successful read', async () => {
    const store = await open()
    const pending = deferred<UserAnnouncement[]>()
    list.mockReturnValueOnce(pending.promise)
    const refresh = store.fetchAnnouncements(true)
    await store.nextPopup()
    pending.resolve([notice(1), notice(2), notice(3)])
    await refresh
    expect(store.unreadCount).toBe(2)
    expect(store.announcements[0].read_at).toBeTruthy()
    expect(store.popupPosition).toBe(2)
  })

  it('keeps snapshot content and order while a refresh reorders notices or adds new ones', async () => {
    const store = await open([notice(1), notice(2)])
    await store.nextPopup()
    list.mockResolvedValue([notice(3), notice(2, { content: 'Updated' }), notice(1)])
    await store.fetchAnnouncements(true)
    expect(store.popupTotal).toBe(2)
    expect(store.currentPopup?.id).toBe(2)
    expect(store.currentPopup?.content).toBe('Content 2')
    expect(store.previousPopup()).toBe(true)
    expect(store.currentPopup?.id).toBe(1)
  })

  it('closes a snapshot if a refresh removes a notice from the authorized list', async () => {
    const store = await open()
    list.mockResolvedValue([notice(2), notice(3)])
    await store.fetchAnnouncements(true)
    expect(store.currentPopup).toBeNull()
    expect(markRead).not.toHaveBeenCalled()
  })

  it('never writes for unknown IDs or already-read historical notices', async () => {
    const store = await open([notice(1, { read_at: 'read' })])
    expect(await store.markAsRead(1)).toBe(true)
    expect(await store.markAsRead(999)).toBe(false)
    expect(markRead).not.toHaveBeenCalled()
    expect(store.currentPopup).toBeNull()
  })

  it('shares a single write between popup confirmation and explicit mark-all', async () => {
    const store = await open()
    const pending = deferred()
    markRead.mockReturnValueOnce(pending.promise)
    const confirmation = store.nextPopup()
    const all = store.markAllAsRead()
    expect(markRead.mock.calls).toEqual([[1], [2], [3]])
    pending.resolve()
    await Promise.all([confirmation, all])
    expect(store.unreadCount).toBe(0)
    expect(store.popupTotal).toBe(3)
  })

  it('keeps aggregate loading active when a refresh finishes during mark-all', async () => {
    const store = await open([notice(1)])
    const pending = deferred()
    markRead.mockReturnValueOnce(pending.promise)
    const all = store.markAllAsRead()
    await store.fetchAnnouncements(true)
    expect(store.loading).toBe(true)
    pending.resolve()
    await all
    expect(store.loading).toBe(false)
  })
})
