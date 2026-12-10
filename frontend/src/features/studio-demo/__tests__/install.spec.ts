import axios, { type InternalAxiosRequestConfig } from 'axios'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { installStudioDemo } from '../install'

const mode = vi.hoisted(() => ({ studioDemo: true }))
vi.mock('../mode', () => mode)

function makeClient() {
  const upstream = vi.fn(async (config: InternalAxiosRequestConfig) => ({ config, status: 200, statusText: 'OK', headers: {}, data: { code: 0, data: { source: 'local-backend', rpm: 0, tpm: 0 } } }))
  const client = axios.create({ adapter: upstream })
  // Same envelope ordering as api/client.ts; installStudioDemo runs after this.
  client.interceptors.response.use(response => {
    if (response.data.code !== 0) return Promise.reject(response.data)
    response.data = response.data.data
    return response
  })
  installStudioDemo(client)
  return { client, upstream }
}

beforeEach(() => { mode.studioDemo = true })
describe('local demo API isolation', () => {
  it('leaves the client untouched when demo mode is off', async () => {
    mode.studioDemo = false
    const { client, upstream } = makeClient()
    const response = await client.get('/payment/coupons')
    expect(upstream).toHaveBeenCalledOnce()
    expect(response.data.source).toBe('local-backend')
  })
  it('serves only the explicit fixture GET endpoints and honors filters', async () => {
    const { client, upstream } = makeClient()
    const { data } = await client.get('/payment/coupons', { params: { status: 'available', page: 1, page_size: 2 } })
    expect(upstream).not.toHaveBeenCalled()
    expect(data.items).toHaveLength(2)
    expect(data.items.every((coupon: { status: string }) => coupon.status === 'available')).toBe(true)
  })
  it('keeps unknown GETs and ordinary account updates on the actual local backend', async () => {
    const { client, upstream } = makeClient()
    await client.get('/admin/not-a-demo-endpoint')
    await client.patch('/user/profile', { username: 'Preview' })
    expect(upstream).toHaveBeenCalledTimes(2)
  })
  it('blocks payment mutations and key probes before an upstream adapter can run', async () => {
    const { client, upstream } = makeClient()
    for (const path of ['/payment/orders', '/admin/payment/coupons', '/keys/1/test', '/keys/1/probe', '/gpt-direct/redeem', '/user/mcp/authorize', '/admin/ops/errors/99001/resolve', '/user/test-results/98031/vote', '/admin/test-plans/901/run']) {
      await expect(client.post(path, {})).rejects.toMatchObject({ code: 400 })
    }
    expect(upstream).not.toHaveBeenCalled()
  })
  it('populates only the explicit live dashboard counters, not account balances or other responses', async () => {
    const { client, upstream } = makeClient()
    for (const path of ['/usage/dashboard/stats', '/admin/dashboard/stats']) {
      const dashboard = await client.get(path)
      expect(dashboard.data).toMatchObject({ rpm: 18, tpm: 236400, source: 'local-backend' })
    }
    const other = await client.get('/user/profile')
    expect(other.data).toMatchObject({ rpm: 0, tpm: 0 })
    expect(upstream).toHaveBeenCalledTimes(3)
  })
})
