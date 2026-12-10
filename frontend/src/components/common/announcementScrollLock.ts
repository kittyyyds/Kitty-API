import { onScopeDispose, watch } from 'vue'

// Popup, preview and bell history may coexist; each releases only its own lock.
const owners = new Set<symbol>()
let previousOverflow = ''

export function useAnnouncementScrollLock(isOpen: () => boolean) {
  const owner = Symbol('announcement-dialog')
  function release() {
    if (!owners.delete(owner)) return
    if (!owners.size) document.body.style.overflow = previousOverflow
  }
  watch(isOpen, open => {
    if (!open) return release()
    if (!owners.size) previousOverflow = document.body.style.overflow
    owners.add(owner)
    document.body.style.overflow = 'hidden'
  }, { immediate: true, flush: 'sync' })
  onScopeDispose(release)
}
