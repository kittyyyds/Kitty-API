import { describe, expect, it } from 'vitest'
import type { MonitorMatrixResponse, MonitorMatrixRow } from '@/api/channelMonitorV2'
import { attachMonitorRecentStatus, monitorHistoryPeriod, monitorRecentLabel, monitorRecentState } from '../monitorRecentStatus'
import { summarizeMonitorRows } from '../monitorSummary'
import { monitorSignalState } from '../monitorSignal'

const now = Date.parse('2026-12-10T04:30:00+08:00')
function row(state = 'critical', samples = true, id = 44) {
  return { platform: 'openai', group_id: id, group_name: `Group ${id}`, metrics: { has_samples: samples, request_count: samples ? 100 : 0, error_rate: .4 }, health: { overall: state }, buckets: [] } as unknown as MonitorMatrixRow
}
function matrix(items: MonitorMatrixRow[], computed = now, through = now - 60_000) {
  return { items, group_by: 'platform_group', coverage: { computed_at: new Date(computed).toISOString(), data_through: new Date(through).toISOString(), requested_start: new Date(now - 90 * 60_000).toISOString(), requested_end: new Date(now).toISOString() } } as MonitorMatrixResponse
}
const attached = (recent: MonitorMatrixResponse | null, original = row()) => attachMonitorRecentStatus(matrix([original]), recent).items[0]

describe('recent traffic status is independent of historical health and probes', () => {
  it('keeps the summary and signal consistent with recovery, failures and missing recent traffic', () => {
    for (const state of ['healthy', 'warning', 'critical', 'unknown']) {
      const item = attached(matrix([row(state, state !== 'unknown')]))
      const summary = summarizeMonitorRows([item], [row()], now)
      expect(summary.healthy).toBe(state === 'healthy' ? 1 : 0)
      expect(summary.abnormal).toBe(state === 'warning' || state === 'critical' ? 1 : 0)
      expect(summary.unknown).toBe(state === 'unknown' ? 1 : 0)
      expect(summary.availability).toBe(60)
      expect(monitorSignalState([item], row().metrics, now)).toEqual({ active: state !== 'unknown', warning: state === 'warning' || state === 'critical' })
    }
  })
  it('expires the summary and signal with the card badge when polling stops', () => {
    const item = attached(matrix([row('healthy')]))
    expect(summarizeMonitorRows([item], [], now + 181_000).unknown).toBe(1)
    expect(monitorSignalState([item], row().metrics, now + 181_000)).toEqual({ active: false, warning: false })
  })
  it('shows recovery while preserving failed historical metrics and buckets', () => {
    const original = row()
    const result = attached(matrix([row('healthy')]), original)
    expect(monitorRecentState(result, now)).toBe('healthy')
    expect(monitorRecentLabel(result, now)).toBe('近期正常')
    expect(result.health).toBe(original.health)
    expect(result.metrics).toBe(original.metrics)
    expect(original).not.toHaveProperty('kitty_recent_status')
  })
  it('keeps current failures critical even when history and probes are healthy', () => {
    expect(monitorRecentState(attached(matrix([row('critical')]), row('healthy')), now)).toBe('critical')
  })
  it('keeps warnings distinct from failures', () => {
    expect(monitorRecentState(attached(matrix([row('warning')])), now)).toBe('warning')
  })
  it('does not infer health from a correct probe without recent traffic', () => {
    const historical = { ...row(), candy: { results: [{ verdict: 'correct' }] } } as unknown as MonitorMatrixRow
    const result = attached(matrix([row('unknown', false)]), historical)
    expect(monitorRecentState(result, now)).toBe('unknown')
    expect(monitorRecentLabel(result, now)).toBe('暂无近期请求')
  })
  it('handles a group missing from the recent response without using another group', () => {
    expect(monitorRecentLabel(attached(matrix([row('healthy', true, 70)])), now)).toBe('近期状态未获取')
  })
  it('supports privacy-redacted absolute counts', () => {
    const recent = row('critical')
    recent.metrics.request_count = 0
    expect(monitorRecentState(attached(matrix([recent])), now)).toBe('critical')
  })
  it('supports admin responses that retain positive counts and leave has_samples false', () => {
    const recent = row('healthy')
    recent.metrics.has_samples = false
    expect(monitorRecentState(attached(matrix([recent])), now)).toBe('healthy')
  })
  it('shows insufficient samples without claiming a healthy result', () => {
    expect(monitorRecentLabel(attached(matrix([row('unknown')])), now)).toBe('近期样本不足')
  })
  it('does not fall back to old health when the current request fails', () => {
    expect(monitorRecentLabel(attached(null, row('healthy')), now)).toBe('近期状态未获取')
  })
  it('expires a successful response when polling stops', () => {
    const result = attached(matrix([row('healthy')]))
    expect(monitorRecentState(result, now + 181_000)).toBe('unknown')
    expect(monitorRecentLabel(result, now + 181_000)).toBe('近期数据过期')
  })
  it('rejects an aggregation watermark that has stopped advancing', () => {
    expect(monitorRecentLabel(attached(matrix([row('healthy')], now, now - 301_000)), now)).toBe('近期数据过期')
  })
  it('does not accept history fetched with the wrong range as current status', () => {
    const old = matrix([row('healthy')])
    old.coverage.requested_start = new Date(now - 24 * 60 * 60_000).toISOString()
    expect(monitorRecentState(attached(old), now)).toBe('unknown')
  })
  it('provides English labels and explicit historical windows', () => {
    expect(monitorRecentLabel(attached(matrix([row('healthy')])), now, 'en')).toBe('Recently healthy')
    expect(monitorHistoryPeriod('24h')).toBe('24小时')
    expect(monitorHistoryPeriod('7d', 'en')).toBe('7d')
  })
})
