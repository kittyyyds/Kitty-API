import type { HealthState, MonitorCoverage, MonitorMatrixResponse, MonitorMatrixRow } from '@/api/channelMonitorV2'

type RecentStatus = { row?: MonitorMatrixRow; coverage: MonitorCoverage }
type RecentRow = MonitorMatrixRow & { kitty_recent_status?: RecentStatus | null }
type Reason = 'healthy' | 'warning' | 'critical' | 'no_traffic' | 'insufficient' | 'stale' | 'unavailable'

export const MONITOR_RECENT_RANGE = '90m' as const
const MAX_RESPONSE_AGE_MS = 180_000
const MAX_AGGREGATION_AGE_MS = 300_000
const CLOCK_SKEW_MS = 30_000

/** Attach a separate, permission-scoped request. Historical metrics are never overwritten. */
export function attachMonitorRecentStatus(matrix: MonitorMatrixResponse, recent: MonitorMatrixResponse | null): MonitorMatrixResponse {
  const byGroup = new Map((recent?.items || []).map(row => [groupKey(row), row]))
  return { ...matrix, items: matrix.items.map(row => ({
    ...row,
    kitty_recent_status: recent ? { row: byGroup.get(groupKey(row)), coverage: recent.coverage } : null,
  })) }
}

function groupKey(row: MonitorMatrixRow): string {
  return `${row.platform}:${row.group_id ?? row.group_name ?? ''}`
}

function recentReason(row: MonitorMatrixRow, now: number): Reason {
  const recent = (row as RecentRow).kitty_recent_status
  if (!recent || !Number.isFinite(now)) return 'unavailable'
  const computed = Date.parse(recent.coverage?.computed_at || '')
  const through = Date.parse(recent.coverage?.data_through || '')
  const start = Date.parse(recent.coverage?.requested_start || '')
  const end = Date.parse(recent.coverage?.requested_end || '')
  if (![computed, through, start, end].every(Number.isFinite)
    || Math.abs(end - start - 90 * 60_000) > 60_000
    || now - computed > MAX_RESPONSE_AGE_MS || computed - now > CLOCK_SKEW_MS
    || now - through > MAX_AGGREGATION_AGE_MS || through - now > CLOCK_SKEW_MS) return 'stale'
  const item = recent.row
  if (!item) return 'unavailable'
  // has_samples remains available when absolute traffic counts are redacted.
  const sampled = item.metrics.has_samples === true || item.metrics.request_count > 0
  if (!sampled) return 'no_traffic'
  const state = item.health.overall
  if (state === 'healthy' || state === 'warning' || state === 'critical') return state
  return 'insufficient'
}

export function monitorRecentState(row: MonitorMatrixRow, now: number): HealthState {
  const reason = recentReason(row, now)
  return reason === 'healthy' || reason === 'warning' || reason === 'critical' ? reason : 'unknown'
}

const labels = {
  zh: { healthy: '近期正常', warning: '近期降级', critical: '近期异常', no_traffic: '暂无近期请求', insufficient: '近期样本不足', stale: '近期数据过期', unavailable: '近期状态未获取' },
  en: { healthy: 'Recently healthy', warning: 'Recently degraded', critical: 'Recent failures', no_traffic: 'No recent traffic', insufficient: 'Too few recent samples', stale: 'Recent data is stale', unavailable: 'Recent status unavailable' },
}

export function monitorRecentLabel(row: MonitorMatrixRow, now: number, locale = 'zh'): string {
  return labels[locale.startsWith('zh') ? 'zh' : 'en'][recentReason(row, now)]
}

export function monitorRecentTitle(row: MonitorMatrixRow, now: number, locale = 'zh'): string {
  return locale.startsWith('zh')
    ? `近 90 分钟真实业务状态：${monitorRecentLabel(row, now, locale)}。历史可用率与智商检测分别展示；没有近期请求时不判定为正常。`
    : `Real traffic over the last 90 minutes: ${monitorRecentLabel(row, now, locale)}. Historical availability and intelligence probes are separate. No traffic is not a healthy result.`
}

export function monitorHistoryPeriod(range: string | undefined, locale = 'zh'): string {
  const periods: Record<string, string> = locale.startsWith('zh')
    ? { '90m': '90分钟', '24h': '24小时', '7d': '7天', '30d': '30天' }
    : { '90m': '90m', '24h': '24h', '7d': '7d', '30d': '30d' }
  return periods[range || '24h'] || range || ''
}
