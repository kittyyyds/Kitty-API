import { computed, onMounted, onScopeDispose, readonly, ref, shallowRef, watch, type Ref } from 'vue'

export const ZUCHENGCHEN_RELEASES_URL = 'https://github.com/zuchengchen/sub2api/releases'
export const ZUCHENGCHEN_RELEASE_API = 'https://api.github.com/repos/zuchengchen/sub2api/releases/latest'
// Last public release reviewed on 2026-12-10. This reminder watermark does not
// claim that the site's selected upstream changes fully integrate that release.
export const ZUCHENGCHEN_REMINDER_BASELINE = {
  tag_name: 'czc-v2026.12.07.2', published_at: '2026-12-07T15:55:36Z',
}
interface PublicRelease {
  id: number
  tag_name: string
  name: string
  published_at: string
  html_url: string
  draft: boolean
  prerelease: boolean
}
const interval = 15 * 60_000
const release = shallowRef<PublicRelease | null>(null)
const checking = ref(false)
const failed = ref(false)
let checkedAt: number | null = null
let pending: Promise<void> | null = null

export function isNewZuchengchenRelease(value: Pick<PublicRelease, 'id' | 'tag_name' | 'published_at' | 'draft' | 'prerelease'> | null): boolean {
  if (!value || value.draft || value.prerelease || !value.tag_name || value.tag_name === ZUCHENGCHEN_REMINDER_BASELINE.tag_name) return false
  const published = Date.parse(value.published_at)
  const followed = Date.parse(ZUCHENGCHEN_REMINDER_BASELINE.published_at)
  return Number.isFinite(published) && published > followed
}
function validRelease(value: unknown): value is PublicRelease {
  if (!value || typeof value !== 'object') return false
  const data = value as Partial<PublicRelease>
  if (typeof data.tag_name !== 'string' || !data.tag_name || typeof data.published_at !== 'string'
    || !Number.isFinite(Date.parse(data.published_at)) || !Number.isSafeInteger(data.id)
    || data.draft || data.prerelease || typeof data.html_url !== 'string') return false
  try {
    const url = new URL(data.html_url)
    return url.origin === 'https://github.com' && url.pathname.startsWith('/zuchengchen/sub2api/releases/tag/')
  } catch { return false }
}
async function readLatest(): Promise<void> {
  if (pending) return pending
  if (checkedAt !== null && Date.now() - checkedAt < (failed.value ? 60_000 : interval)) return
  checking.value = true
  pending = (async () => {
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(), 12_000)
    try {
      const response = await fetch(ZUCHENGCHEN_RELEASE_API, {
        method: 'GET', credentials: 'omit', referrerPolicy: 'no-referrer', cache: 'no-cache',
        headers: { Accept: 'application/vnd.github+json' }, signal: controller.signal,
      })
      if (!response.ok) throw new Error('Release check failed')
      const next: unknown = await response.json()
      if (!validRelease(next)) throw new Error('Invalid public release')
      release.value = next
      failed.value = false
    } catch {
      failed.value = true
    } finally {
      clearTimeout(timeout)
      checkedAt = Date.now()
      checking.value = false
      pending = null
    }
  })()
  return pending
}

/** Public release reminder only; native updater state and site version are not inputs. */
export function useZuchengchenReleaseReminder(enabled: Readonly<Ref<boolean>>) {
  let timer: ReturnType<typeof setInterval> | undefined
  let mounted = false
  const whenVisible = () => {
    if (enabled.value && document.visibilityState !== 'hidden') void readLatest()
  }
  function stop() {
    if (timer) clearInterval(timer)
    timer = undefined
    window.removeEventListener('focus', whenVisible)
    document.removeEventListener('visibilitychange', whenVisible)
  }
  function start() {
    stop()
    if (!mounted || !enabled.value) return
    void readLatest()
    timer = setInterval(whenVisible, interval)
    window.addEventListener('focus', whenVisible)
    document.addEventListener('visibilitychange', whenVisible)
  }
  watch(enabled, start)
  onMounted(() => { mounted = true; start() })
  onScopeDispose(() => { mounted = false; stop() })
  return { release: readonly(release), checking: readonly(checking), failed: readonly(failed),
    hasUpdate: computed(() => enabled.value && isNewZuchengchenRelease(release.value)) }
}

