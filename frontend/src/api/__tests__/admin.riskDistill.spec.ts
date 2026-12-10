import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, put, post, del } = vi.hoisted(() => ({
  get: vi.fn(),
  put: vi.fn(),
  post: vi.fn(),
  del: vi.fn(),
}))

vi.mock('../client', () => ({
  apiClient: {
    get,
    put,
    post,
    delete: del,
  },
}))

import riskDistillAPI from '../admin/riskDistill'

describe('admin riskDistill API', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('calls standalone distill endpoints under /admin/risk-control/distill', async () => {
    get.mockResolvedValueOnce({ data: { enabled: false, mode: 'enforce' } })
    const cfg = await riskDistillAPI.getConfig()
    expect(get).toHaveBeenCalledWith('/admin/risk-control/distill/config')
    expect(cfg.enabled).toBe(false)

    put.mockResolvedValueOnce({ data: { enabled: true, mode: 'observe' } })
    const updated = await riskDistillAPI.updateConfig({ enabled: true, mode: 'observe' })
    expect(put).toHaveBeenCalledWith('/admin/risk-control/distill/config', {
      enabled: true,
      mode: 'observe',
    })
    expect(updated.mode).toBe('observe')

    get.mockResolvedValueOnce({ data: { evaluated_total: 10, blocked_total: 2 } })
    const status = await riskDistillAPI.getStatus()
    expect(get).toHaveBeenCalledWith('/admin/risk-control/distill/status')
    expect(status.blocked_total).toBe(2)

    post.mockResolvedValueOnce({ data: { parsed: true, matched: true, would_block: true } })
    const testRes = await riskDistillAPI.testPayload({
      protocol: 'anthropic_messages',
      payload: '{"messages":[{"role":"user","content":"jailbreak mode"}]}',
    })
    expect(post).toHaveBeenCalledWith('/admin/risk-control/distill/test', {
      protocol: 'anthropic_messages',
      payload: '{"messages":[{"role":"user","content":"jailbreak mode"}]}',
    })
    expect(testRes.would_block).toBe(true)

    del.mockResolvedValueOnce({ data: { reset: true, user_id: 42 } })
    const reset = await riskDistillAPI.resetUserStrikes(42)
    expect(del).toHaveBeenCalledWith('/admin/risk-control/distill/strikes/42')
    expect(reset.reset).toBe(true)

    get.mockResolvedValueOnce({ data: { items: [{ id: 1, layer: 'policy:nsfw' }], total: 1, page: 1, page_size: 20, pages: 1 } })
    const logs = await riskDistillAPI.listLogs({ page: 1, page_size: 20, action: 'blocked' })
    expect(get).toHaveBeenCalledWith('/admin/risk-control/distill/logs', {
      params: { page: 1, page_size: 20, action: 'blocked' },
    })
    expect(logs.total).toBe(1)
  })
})
