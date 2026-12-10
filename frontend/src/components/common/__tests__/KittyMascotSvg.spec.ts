import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import KittyMascotSvg, { type KittyMascotVariant } from '@/components/common/KittyMascotSvg.vue'
import StudioPageIntro from '@/components/common/StudioPageIntro.vue'
import { CANONICAL_MASCOT_SCENES } from '@/features/mascot/mascotStyle'

describe('KittyMascotSvg (Editorial Ink)', () => {
  it('renders every canonical scene and alias in Editorial Ink style', () => {
    const variants: KittyMascotVariant[] = [
      ...CANONICAL_MASCOT_SCENES.map(s => s.id),
      'analytics',
      'ops',
    ]

    for (const variant of variants) {
      const wrapper = mount(KittyMascotSvg, {
        props: { variant, size: 122 },
      })
      expect(wrapper.element.tagName.toLowerCase()).toBe('svg')
      expect(wrapper.element.classList.contains('kitty-mascot--editorial')).toBe(true)
      expect(wrapper.find('.mascot-figure').exists()).toBe(true)
      expect(wrapper.find('.studio-greeting-art').exists()).toBe(true)
      expect((wrapper.element as SVGElement).style.width).toBe('122px')
      wrapper.unmount()
    }
  })

  it('uses enlarged top-right mascot sizes in StudioPageIntro (compact & regular)', () => {
    const regular = mount(StudioPageIntro, {
      props: { title: '用量与记录', mascot: 'owl' },
    })
    const regularSvg = regular.find('svg.kitty-mascot--editorial').element as SVGElement
    expect(regularSvg.style.width).toBe('136px')
    regular.unmount()

    const compact = mount(StudioPageIntro, {
      props: { title: 'API 密钥管理', mascot: 'key', compact: true },
    })
    const compactSvg = compact.find('svg.kitty-mascot--editorial').element as SVGElement
    expect(compactSvg.style.width).toBe('122px')
    compact.unmount()
  })
})
