import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import KittyMascotSvg from '@/components/common/KittyMascotSvg.vue'
import StudioIcon from '@/components/icons/StudioIcon.vue'

function pointerEnter() {
  return new Event('pointerenter')
}

afterEach(() => vi.unstubAllGlobals())

describe('studio illustration interaction', () => {
  it('completes the overshoot after a quick exit and allows another greeting at rest', () => {
    vi.stubGlobal('matchMedia', () => ({ matches: true }))
    const wrapper = mount(KittyMascotSvg)
    const art = wrapper.get('.studio-greeting-art').element
    const animation = { playState: 'running', cancel: vi.fn() }
    const animate = vi.fn(() => animation)
    Object.defineProperty(art, 'animate', { value: animate })
    wrapper.element.dispatchEvent(pointerEnter())
    wrapper.element.dispatchEvent(new Event('pointerleave'))
    wrapper.element.dispatchEvent(pointerEnter())
    expect(animate).toHaveBeenCalledTimes(1)
    expect(animation.cancel).not.toHaveBeenCalled()
    expect(animate).toHaveBeenCalledWith(expect.arrayContaining([
      expect.objectContaining({ offset: 0.7, transform: 'rotate(-4deg) scale(1.025)' }),
      expect.objectContaining({ offset: 1, transform: 'rotate(0deg) scale(1)' }),
    ]), { duration: 600 })
    animation.playState = 'finished'
    wrapper.element.dispatchEvent(pointerEnter())
    expect(animate).toHaveBeenCalledTimes(2)
    wrapper.unmount()
    expect(animation.cancel).toHaveBeenCalledTimes(1)
  })

  it('uses the icon button as the hit area and respects reduced motion', () => {
    const media = { matches: false }
    vi.stubGlobal('matchMedia', () => media)
    const wrapper = mount({ components: { StudioIcon }, template: '<button><StudioIcon name="key" /></button>' })
    const animate = vi.fn(() => ({ cancel: vi.fn() }))
    Object.defineProperty(wrapper.get('path').element, 'animate', { value: animate })
    wrapper.element.dispatchEvent(pointerEnter())
    expect(animate).not.toHaveBeenCalled()
    media.matches = true
    wrapper.element.dispatchEvent(pointerEnter())
    expect(animate).toHaveBeenCalledOnce()
    wrapper.unmount()
  })
})
