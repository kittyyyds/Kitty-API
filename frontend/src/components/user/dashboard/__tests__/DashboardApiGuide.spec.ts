import { mount, RouterLinkStub, flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import DashboardApiGuide from '../DashboardApiGuide.vue'
import { dashboardConnection } from '../dashboardConnection'

const { copyToClipboard } = vi.hoisted(() => ({ copyToClipboard: vi.fn().mockResolvedValue(true) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ cachedPublicSettings: { api_base_url: 'https://gateway.example.com/v1' } }) }))

describe('dashboard connection guide', () => {
  it('offers creation and billing links without including or creating an actual key', async () => {
    const wrapper = mount(DashboardApiGuide, { global: { stubs: { RouterLink: RouterLinkStub, Icon: true } } })
    expect(wrapper.findAllComponents(RouterLinkStub).map(el => el.props('to'))).toEqual(['/keys?create=1', '/usage', '/redeem'])
    expect(wrapper.get('[data-testid="guide-base-url"]').text()).toBe('https://gateway.example.com/v1')
    expect(wrapper.get('[data-testid="guide-curl"]').text()).toContain('Bearer YOUR_API_KEY')
    await wrapper.get('[aria-label="复制 API 地址"]').trigger('click')
    await wrapper.get('.dashboard-api-guide__code button').trigger('click')
    await flushPromises()
    expect(copyToClipboard).toHaveBeenNthCalledWith(1, 'https://gateway.example.com/v1')
    expect(copyToClipboard).toHaveBeenNthCalledWith(2, dashboardConnection({api_base_url:'https://gateway.example.com/v1'}).curl)
    wrapper.unmount()
  })
  it.each([
    ['https://api.example.com', 'https://api.example.com/v1'],
    ['https://api.example.com/v1/', 'https://api.example.com/v1'],
    ['https://api.example.com/gateway', 'https://api.example.com/gateway/v1'],
  ])('normalizes %s without duplicating v1', (configured, expected) => {
    const result = dashboardConnection({api_base_url:configured})
    expect(result.baseUrl).toBe(expected)
    expect(result.curl).toContain(`${expected}/models`)
  })
  it('follows the configured current-host policy and retains the path', () => {
    expect(dashboardConnection({api_base_url:'https://old.example/gateway/v1',api_base_url_follow_host:true}, 'https://current.example').baseUrl).toBe('https://current.example/gateway/v1')
  })
  it('uses local origin as fallback and strips endpoint credentials/query/hash', () => {
    expect(dashboardConnection({}, 'http://localhost:3005').baseUrl).toBe('http://localhost:3005/v1')
    const {baseUrl,curl}=dashboardConnection({api_base_url:'https://name:secret@api.example/v1?token=secret#private'})
    expect(baseUrl).toBe('https://api.example/v1')
    expect(curl).not.toContain('secret')
    expect(curl).not.toContain('name:')
  })
  it('does not render unsafe endpoint protocols', () => {
    expect(dashboardConnection({api_base_url:'javascript:alert(1)'},'https://safe.example').baseUrl).toBe('https://safe.example/v1')
  })
})
