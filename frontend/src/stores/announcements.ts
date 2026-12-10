import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { announcementsAPI } from '@/api'
import type { UserAnnouncement } from '@/types'

const THROTTLE_MS = 20 * 60 * 1000

export const useAnnouncementStore = defineStore('announcements', () => {
  const announcements = ref<UserAnnouncement[]>([])
  const fetching = ref(false)
  const markingAll = ref(false)
  const loading = computed(() => fetching.value || markingAll.value)
  const fetchError = ref(false)
  const lastFetchTime = ref(0)
  // Changes only on reset/logout, not on an ordinary list refresh.
  const sessionVersion = ref(0)
  const popupSession = ref<UserAnnouncement[]>([])
  const popupIndex = ref(0)
  const popupMarking = ref(false)
  const popupReadError = ref(false)
  const currentPopup = computed(() => popupSession.value[popupIndex.value] ?? null)
  const popupTotal = computed(() => popupSession.value.length)
  const popupPosition = computed(() => currentPopup.value ? popupIndex.value + 1 : 0)
  const unreadCount = computed(() => announcements.value.filter(a => !a.read_at).length)

  let shownPopupIds = new Set<number>()
  let fetchGeneration = 0
  let popupGeneration = 0
  const confirmedReads = new Map<number, string>()
  const readRequests = new Map<number, Promise<boolean>>()
  let markAllRequest: Promise<void> | undefined

  async function fetchAnnouncements(force = false) {
    const now = Date.now()
    if (!force && lastFetchTime.value > 0 && now - lastFetchTime.value < THROTTLE_MS) return
    lastFetchTime.value = now
    const generation = ++fetchGeneration
    try {
      fetching.value = true
      fetchError.value = false
      const all = await announcementsAPI.list(false)
      if (generation !== fetchGeneration) return
      // An older list response must not resurrect a successfully confirmed unread state.
      announcements.value = all.map(a => ({ ...a, read_at: a.read_at || confirmedReads.get(a.id) }))
      if (currentPopup.value) {
        const available = new Set(all.map(a => a.id))
        // Stop displaying notices removed from the viewer's authorized list.
        if (popupSession.value.some(a => !available.has(a.id))) dismissPopup()
        return // Keep the snapshot, including its already-read pages and position.
      }
      const batch = announcements.value.filter(a =>
        a.notify_mode === 'popup' && !a.read_at && !shownPopupIds.has(a.id),
      )
      if (!batch.length) return
      ++popupGeneration
      popupIndex.value = 0
      popupReadError.value = false
      // No twenty-item cap: silent/read notices must not hide older eligible popups.
      const ids = new Set<number>()
      popupSession.value = batch.filter(a => {
        if (ids.has(a.id)) return false
        ids.add(a.id)
        return true
      }).map(a => ({ ...a }))
      // Consume the batch's popup eligibility for this login, not its unread state.
      for (const a of popupSession.value) shownPopupIds.add(a.id)
    } catch (err) {
      if (generation !== fetchGeneration) return
      lastFetchTime.value = 0
      fetchError.value = true
      console.error('Failed to fetch announcements:', err)
    } finally {
      if (generation === fetchGeneration) fetching.value = false
    }
  }

  /** Close the whole batch without marking any further notices as read. */
  function dismissPopup() {
    ++popupGeneration
    popupSession.value = []
    popupIndex.value = 0
    popupMarking.value = false
    popupReadError.value = false
  }

  function previousPopup(): boolean {
    if (popupMarking.value || popupIndex.value <= 0) return false
    --popupIndex.value
    popupReadError.value = false
    return true
  }

  function persistRead(id: number): Promise<boolean> {
    const notice = announcements.value.find(a => a.id === id)
    if (!notice) return Promise.resolve(false)
    if (notice.read_at) return Promise.resolve(true)
    const existing = readRequests.get(id)
    if (existing) return existing
    const version = sessionVersion.value
    const request = (async () => {
      await announcementsAPI.markRead(id)
      if (version !== sessionVersion.value) return false
      const current = announcements.value.find(a => a.id === id)
      if (!current) return false
      const at = new Date().toISOString()
      confirmedReads.set(id, at)
      current.read_at = at
      for (const page of popupSession.value) if (page.id === id) page.read_at = at
      return true
    })().finally(() => {
      if (readRequests.get(id) === request) readRequests.delete(id)
    })
    readRequests.set(id, request)
    return request
  }

  async function markAsRead(id: number): Promise<boolean> {
    try {
      return await persistRead(id)
    } catch (err) {
      console.error('Failed to mark announcement as read:', err)
      return false
    }
  }

  /** Confirm this page, then advance (or finish). Failed confirmations are retryable. */
  async function nextPopup(): Promise<boolean> {
    const notice = currentPopup.value
    if (!notice || popupMarking.value) return false
    const generation = popupGeneration
    popupMarking.value = true
    popupReadError.value = false
    try {
      const saved = await markAsRead(notice.id)
      if (generation !== popupGeneration || currentPopup.value?.id !== notice.id) return false
      if (!saved) {
        popupReadError.value = true
        return false
      }
      if (popupIndex.value + 1 < popupTotal.value) ++popupIndex.value
      else dismissPopup()
      return true
    } finally {
      if (generation === popupGeneration) popupMarking.value = false
    }
  }

  function markAllAsRead(): Promise<void> {
    if (markAllRequest) return markAllRequest
    const version = sessionVersion.value
    const unread = announcements.value.filter(a => !a.read_at).map(a => a.id)
    if (!unread.length) return Promise.resolve()
    markingAll.value = true
    const request = (async () => {
      let failure: PromiseRejectedResult | undefined
      for (let offset = 0; offset < unread.length; offset += 5) {
        if (version !== sessionVersion.value) return
        const results = await Promise.allSettled(unread.slice(offset, offset + 5).map(persistRead))
        if (version !== sessionVersion.value) return
        failure ??= results.find((result): result is PromiseRejectedResult => result.status === 'rejected')
      }
      if (failure) throw failure.reason
    })().finally(() => {
      if (markAllRequest === request) {
        markAllRequest = undefined
        markingAll.value = false
      }
    })
    markAllRequest = request
    return request
  }

  function reset() {
    ++sessionVersion.value
    ++fetchGeneration
    dismissPopup()
    announcements.value = []
    lastFetchTime.value = 0
    shownPopupIds = new Set()
    confirmedReads.clear()
    readRequests.clear()
    markAllRequest = undefined
    fetching.value = false
    markingAll.value = false
    fetchError.value = false
  }

  return {
    announcements, loading, fetchError, sessionVersion, currentPopup,
    popupTotal, popupPosition, popupMarking, popupReadError, unreadCount,
    fetchAnnouncements, dismissPopup, previousPopup, nextPopup, markAsRead, markAllAsRead, reset,
  }
})
