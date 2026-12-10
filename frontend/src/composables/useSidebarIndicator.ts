import { nextTick, onBeforeUnmount, onMounted, ref, type CSSProperties, type Ref } from 'vue'

type PillRect = { x: number; y: number; width: number; height: number }
type Handoff = { key: string; viewport: number; time: number; rect: PillRect }
// Page views own AppLayout, so retain only the departing pill's visual geometry
// across remounts. No route, identity or business data is persisted.
let handoff: Handoff | null = null

export function useSidebarIndicator(nav: Ref<HTMLElement | null>, workspaceKey: () => string) {
  const indicatorStyle = ref<CSSProperties>({ opacity: 0 })
  const indicatorReady = ref(false)
  const indicatorVisible = ref(false)
  let initializing = false
  let mounted = false
  let disposed = false
  let frame = 0
  let observer: ResizeObserver | undefined
  let mutations: MutationObserver | undefined
  let active: HTMLElement | null = null
  let measuredKey = workspaceKey()

  const reducedMotion = () => window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
  const rectOf = (element: HTMLElement): PillRect => {
    const rect = element.getBoundingClientRect()
    return { x: rect.left, y: rect.top, width: rect.width, height: rect.height }
  }
  const applyRect = (rect: PillRect) => {
    const host = nav.value
    if (!host) return
    const bounds = host.getBoundingClientRect()
    indicatorStyle.value = {
      opacity: 1,
      width: `${rect.width}px`,
      height: `${rect.height}px`,
      transform: `translate3d(${rect.x - bounds.left + host.scrollLeft}px, ${rect.y - bounds.top + host.scrollTop}px, 0)`,
    }
  }

  function rememberIndicator() {
    const pill = nav.value?.querySelector<HTMLElement>('[data-sidebar-active-pill]')
    if (!pill || !indicatorVisible.value) return
    handoff = { key: measuredKey, viewport: window.innerWidth, time: Date.now(), rect: rectOf(pill) }
  }

  async function syncIndicator() {
    await nextTick()
    if (!mounted || disposed || !nav.value || initializing) return
    const target = nav.value.querySelector<HTMLElement>('.sidebar-link-active')
    if (!target) {
      indicatorVisible.value = false
      indicatorStyle.value = { opacity: 0 }
      if (active) observer?.unobserve(active)
      active = null
      return
    }
    const rect = rectOf(target)
    if (!rect.width || !rect.height) return
    if (target !== active) {
      if (active) observer?.unobserve(active)
      active = target
      observer?.observe(target)
    }
    measuredKey = workspaceKey()
    const first = !indicatorVisible.value
    indicatorVisible.value = true
    if (first) {
      initializing = true
      const previous = handoff
      handoff = null
      const animate = previous && previous.key === workspaceKey()
        && previous.viewport === window.innerWidth && Date.now() - previous.time < 3000
        && !reducedMotion()
      indicatorReady.value = false
      applyRect(animate ? previous.rect : rect)
      // Two paints keep the starting geometry visible even when a route
      // replaces the whole sidebar. Normal route changes never delay navigation.
      cancelAnimationFrame(frame)
      frame = requestAnimationFrame(() => {
        if (disposed) return
        indicatorReady.value = !reducedMotion()
        frame = requestAnimationFrame(() => {
          initializing = false
          if (!disposed) void syncIndicator()
        })
      })
    } else {
      applyRect(rect)
    }
  }

  onMounted(() => {
    mounted = true
    observer = typeof ResizeObserver === 'undefined' ? undefined : new ResizeObserver(() => { void syncIndicator() })
    if (nav.value) {
      observer?.observe(nav.value)
      mutations = new MutationObserver(records => {
        if (records.some(record => (record.type === 'childList' || record.target !== nav.value)
          && !(record.target as HTMLElement).hasAttribute?.('data-sidebar-active-pill'))) {
          void syncIndicator()
        }
      })
      mutations.observe(nav.value, { subtree: true, childList: true, attributes: true, attributeFilter: ['class'] })
    }
    window.addEventListener('resize', syncIndicator)
    void syncIndicator()
  })
  onBeforeUnmount(() => {
    rememberIndicator()
    disposed = true
    cancelAnimationFrame(frame)
    observer?.disconnect()
    mutations?.disconnect()
    window.removeEventListener('resize', syncIndicator)
  })

  return { indicatorStyle, indicatorReady, indicatorVisible, syncIndicator, rememberIndicator }
}
