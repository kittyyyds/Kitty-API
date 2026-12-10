import { mount, type VueWrapper } from '@vue/test-utils'
import { defineComponent, h, nextTick, ref } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

type Indicator = ReturnType<typeof import('../useSidebarIndicator')['useSidebarIndicator']>

describe('useSidebarIndicator', () => {
  let useSidebarIndicator: typeof import('../useSidebarIndicator')['useSidebarIndicator']
  let frames: Map<number, FrameRequestCallback>
  let sequence: number
  let reduced: boolean
  let visualRect: DOMRect | null
  let wrappers: VueWrapper[]
  let observers: Array<{ callback: ResizeObserverCallback; observe: ReturnType<typeof vi.fn>; unobserve: ReturnType<typeof vi.fn>; disconnect: ReturnType<typeof vi.fn> }>

  const rect = (left: number, top: number, width = 200, height = 40) => ({
    left, top, x: left, y: top, right: left + width, bottom: top + height, width, height, toJSON() {},
  }) as DOMRect

  async function flush() {
    await nextTick()
    await nextTick()
  }
  async function paint() {
    const callbacks = [...frames.values()]
    frames.clear()
    callbacks.forEach(callback => callback(0))
    await flush()
  }
  function harness(key: string | (() => string) = 'customer:expanded', initial = 0) {
    const selected = ref(initial)
    let indicator!: Indicator
    const wrapper = mount(defineComponent({
      setup() {
        const nav = ref<HTMLElement | null>(null)
        indicator = useSidebarIndicator(nav, () => typeof key === 'function' ? key() : key)
        return () => h('nav', { ref: nav, 'data-test-nav': '' }, [
          ...[0, 1, 2].map(index => h('a', {
            'data-index': index,
            class: index === selected.value ? 'sidebar-link-active' : '',
          }, `item ${index}`)),
          h('span', { 'data-sidebar-active-pill': '', style: indicator.indicatorStyle.value }),
        ])
      },
    }), { attachTo: document.body })
    wrappers.push(wrapper)
    return { wrapper, selected, indicator }
  }

  beforeEach(async () => {
    vi.resetModules()
    ;({ useSidebarIndicator } = await import('../useSidebarIndicator'))
    frames = new Map()
    sequence = 0
    reduced = false
    visualRect = null
    wrappers = []
    observers = []
    vi.stubGlobal('requestAnimationFrame', vi.fn((callback: FrameRequestCallback) => {
      frames.set(++sequence, callback)
      return sequence
    }))
    vi.stubGlobal('cancelAnimationFrame', vi.fn((id: number) => frames.delete(id)))
    vi.stubGlobal('matchMedia', vi.fn(() => ({ matches: reduced })))
    vi.stubGlobal('ResizeObserver', class {
      observe = vi.fn()
      unobserve = vi.fn()
      disconnect = vi.fn()
      constructor(public callback: ResizeObserverCallback) { observers.push(this) }
    })
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function () {
      if (this.hasAttribute('data-test-nav')) return rect(20, 100, 240, 600)
      if (this.hasAttribute('data-index')) return rect(40, 140 + Number(this.dataset.index) * 60)
      if (visualRect) return visualRect
      const offsets = /translate3d\(([-.\d]+)px, ([-.\d]+)px/.exec(this.style.transform)
      return rect(20 + Number(offsets?.[1] ?? 0), 100 + Number(offsets?.[2] ?? 0))
    })
  })

  afterEach(() => {
    wrappers.forEach(wrapper => { if (wrapper.exists()) wrapper.unmount() })
    document.body.innerHTML = ''
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
  })

  it('positions the first selection immediately without animating from the top', async () => {
    const { indicator } = harness('customer:expanded', 2)
    await flush()
    expect(indicator.indicatorVisible.value).toBe(true)
    expect(indicator.indicatorReady.value).toBe(false)
    expect(indicator.indicatorStyle.value).toMatchObject({ width: '200px', height: '40px', transform: 'translate3d(20px, 160px, 0)' })
    await paint()
    await paint()
    expect(indicator.indicatorReady.value).toBe(true)
  })

  it('updates the same pill to the new active link after initialization', async () => {
    const { selected, indicator } = harness()
    await flush(); await paint(); await paint()
    selected.value = 1
    await flush()
    await indicator.syncIndicator()
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 100px, 0)')
    expect(indicator.indicatorReady.value).toBe(true)
  })

  it('carries the actual in-flight position across a page-layout remount', async () => {
    const old = harness()
    await flush(); await paint(); await paint()
    visualRect = rect(40, 171)
    old.wrapper.unmount()
    visualRect = null
    const { indicator } = harness('customer:expanded', 2)
    await flush()
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 71px, 0)')
    observers.at(-1)!.callback([], {} as ResizeObserver)
    await flush()
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 71px, 0)')
    await paint()
    expect(indicator.indicatorReady.value).toBe(true)
    await paint()
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 160px, 0)')
  })

  it('uses the latest selection if another click arrives before the first paint', async () => {
    const { selected, indicator } = harness()
    await flush()
    selected.value = 2
    await flush(); await paint(); await paint()
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 160px, 0)')
  })

  it('does not carry a customer selection into the admin sidebar', async () => {
    const old = harness()
    await flush(); await paint(); await paint()
    old.wrapper.unmount()
    const { indicator } = harness('admin:expanded', 2)
    await flush()
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 160px, 0)')
  })

  it('remembers the measured workspace even if the route changes before unmount', async () => {
    let workspace = 'customer:expanded'
    const old = harness(() => workspace)
    await flush(); await paint(); await paint()
    workspace = 'admin:expanded'
    old.wrapper.unmount()
    const { indicator } = harness('admin:expanded', 2)
    await flush()
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 160px, 0)')
  })

  it('discards an expired navigation handoff', async () => {
    const old = harness()
    await flush(); await paint(); await paint()
    old.wrapper.unmount()
    vi.spyOn(Date, 'now').mockReturnValue(Date.now() + 4000)
    const { indicator } = harness('customer:expanded', 1)
    await flush()
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 100px, 0)')
  })

  it('respects reduced motion on route handoff', async () => {
    const old = harness()
    await flush(); await paint(); await paint()
    old.wrapper.unmount()
    reduced = true
    const { indicator } = harness('customer:expanded', 2)
    await flush(); await paint(); await paint()
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 160px, 0)')
    expect(indicator.indicatorReady.value).toBe(false)
  })

  it('hides when no matching item exists and measures a new item when it appears', async () => {
    const { selected, indicator } = harness('customer:expanded', -1)
    await flush()
    expect(indicator.indicatorVisible.value).toBe(false)
    selected.value = 1
    await flush(); await indicator.syncIndicator()
    expect(indicator.indicatorVisible.value).toBe(true)
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 100px, 0)')
    await paint(); await paint()
    selected.value = -1
    await flush(); await indicator.syncIndicator()
    expect(indicator.indicatorVisible.value).toBe(false)
    expect(observers[0].unobserve).toHaveBeenCalled()
  })

  it('includes the scroll offset and releases animation frames and observers', async () => {
    const { wrapper, indicator } = harness()
    await flush(); await paint(); await paint()
    const nav = wrapper.element as HTMLElement
    nav.scrollTop = 120
    await indicator.syncIndicator()
    expect(indicator.indicatorStyle.value.transform).toBe('translate3d(20px, 160px, 0)')
    wrapper.unmount()
    expect(observers[0].disconnect).toHaveBeenCalledOnce()
    expect(cancelAnimationFrame).toHaveBeenCalled()
    expect(frames.size).toBe(0)
  })
})
