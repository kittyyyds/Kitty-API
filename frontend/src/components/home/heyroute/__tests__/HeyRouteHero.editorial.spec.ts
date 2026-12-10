import { mount, RouterLinkStub } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import HeyRouteHero from '../HeyRouteHero.vue'
import { heyRouteCopyByLanguage } from '../heyRouteCopy'

const render = (extra = {}) => mount(HeyRouteHero, {
  props: { copy: heyRouteCopyByLanguage.zh.hero, siteName: 'Kitty', siteLogo: '', isDark: false, ...extra },
  global: { stubs: { RouterLink: RouterLinkStub } },
})

describe('Editorial public homepage hero', () => {
  it('preserves the configured copy and client integrations without starting a decorative WebGL canvas', () => {
    const wrapper = render()
    expect(wrapper.get('h1').text()).toContain(heyRouteCopyByLanguage.zh.hero.line1)
    expect(wrapper.findAll('.hr-tool-list img').length).toBeGreaterThan(0)
    expect(wrapper.find('canvas').exists()).toBe(false)
    expect(wrapper.find('.hr-hero-sketch svg').exists()).toBe(true)
    wrapper.unmount()
  })
  it('links to the authorized workspace and exposes model pricing only when enabled', () => {
    const wrapper = render({ dashboardPath: '/admin/dashboard', modelPlazaEnabled: true, actionLabel: 'Dashboard' })
    expect(wrapper.findAllComponents(RouterLinkStub).map(link => link.props('to'))).toEqual(['/admin/dashboard', '/model-plaza'])
    expect(wrapper.get('.hr-hero-primary').text()).toContain('Dashboard')
    wrapper.unmount()
    const visitor = render()
    expect(visitor.findAllComponents(RouterLinkStub).map(link => link.props('to'))).toEqual(['/login'])
    visitor.unmount()
  })
  it('renders configured site names as text rather than markup', () => {
    const wrapper = render({ siteName: '<b>Kitty</b>' })
    expect(wrapper.get('.hr-hero-eyebrow').text()).toContain('<b>Kitty</b>')
    expect(wrapper.find('.hr-hero-eyebrow b').exists()).toBe(false)
    wrapper.unmount()
  })
})
