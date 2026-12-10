import type { AxiosInstance, InternalAxiosRequestConfig } from 'axios'
import { studioDemo } from './mode'
import { createModuleFixtures } from './modules'
import { createCouponFixtures, paginate } from './fixtures'

export function installStudioDemo(client: AxiosInstance): void {
  if (!studioDemo) return
  // The seeded ledger is historical; live preview counters deliberately stay populated.
  client.interceptors.response.use(response => {
    if (['/usage/dashboard/stats', '/admin/dashboard/stats'].includes(response.config.url || '') && response.data) {
      response.data = { ...response.data, rpm: 18, tpm: 236400 }
    }
    return response
  })
  const data = createCouponFixtures()
  const readModule = createModuleFixtures()
  client.interceptors.request.use((config: InternalAxiosRequestConfig) => {
    const path = String(config.url || '').split('?')[0]
    const method = config.method?.toLowerCase() || 'get'
    const params = config.params || {}
    let result: unknown
    let handled = false
    const userCoupons = path === '/payment/coupons'
    const adminCoupons = path === '/admin/payment/coupons'
    if (method === 'get' && (userCoupons || adminCoupons)) {
      const search = String(params.search || '').toLowerCase()
      result = paginate(data.coupons.filter(c => (!params.status || c.status === params.status)
        && (!search || (c.snapshot.name + c.user_email).toLowerCase().includes(search))), params)
      handled = true
    } else if (method === 'get' && ['/payment/coupons/usage', '/admin/payment/coupons/usage'].includes(path)) {
      const search = String(params.search || '').toLowerCase()
      result = paginate(data.usage.filter(r => (!params.status || r.status === params.status)
        && (!search || (r.name + r.user_email).toLowerCase().includes(search))), params)
      handled = true
    } else if (method === 'get' && path === '/admin/payment/coupons/templates') {
      result = data.templates
      handled = true
    }
    if (!handled && method === 'get') {
      result = readModule(path, params)
      handled = result !== undefined
    }
    // Never silently fabricate arbitrary backend responses or allow a demo checkout to reach a payment provider.
    const blocked = method !== 'get' && (/^\/(?:admin\/)?payment(?:\/|$)/.test(path)
      || /^\/(?:gpt-direct|user\/mcp|admin\/ops\/errors)(?:\/|$)/.test(path)
      || /^\/(?:user\/test-results\/[^/]+\/vote|admin\/test-results|admin\/test-plans\/[^/]+\/run)(?:\/|$)/.test(path)
      || /^\/keys(?:\/|$)/.test(path) && /\/(test|probe)$/.test(path))
    if (handled || blocked) {
      config.adapter = async cfg => ({ config: cfg, status: 200, statusText: 'OK', headers: {},
        data: blocked ? { code: 400, message: '本地演示环境：此操作未连接真实支付、授权或上游服务。' }
          : { code: 0, message: 'Local Studio Demo', data: result } })
    }
    return config
  })
}
