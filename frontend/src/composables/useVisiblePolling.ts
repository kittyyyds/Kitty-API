import { onBeforeUnmount, onMounted } from 'vue'

/** Poll only a visible page, without overlapping requests or keeping timers after unmount. */
export function useVisiblePolling(refresh: () => Promise<unknown>, intervalMs = 60_000) {
  let timer: ReturnType<typeof setInterval> | undefined
  let disposed = false
  let pending = false
  async function run() {
    if (disposed || document.hidden || pending) return
    pending = true
    try { await refresh() }
    catch (error) { console.error('Background refresh failed:', error) }
    finally { pending = false }
  }
  function onVisible() { if (!document.hidden) void run() }
  onMounted(() => {
    timer = setInterval(() => { void run() }, intervalMs)
    document.addEventListener('visibilitychange', onVisible)
    window.addEventListener('focus', onVisible)
  })
  onBeforeUnmount(() => {
    disposed = true
    if (timer !== undefined) clearInterval(timer)
    document.removeEventListener('visibilitychange', onVisible)
    window.removeEventListener('focus', onVisible)
  })
}
