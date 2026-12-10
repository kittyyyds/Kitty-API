import type { MonitorMatrixRow, MonitorMetric } from '@/api/channelMonitorV2'
import { hasMonitorSamples, monitorCandyHistories } from './monitorCards'

export function monitorSignalState(rows: readonly MonitorMatrixRow[], metric?: MonitorMetric | null) {
  const active = Boolean(metric && hasMonitorSamples(metric)) || rows.some(row =>
    (row.metrics && hasMonitorSamples(row.metrics)) ||
    (row.recent_requests?.length ?? 0) > 0 ||
    [...(row.sample_buckets || []), ...(row.buckets || [])].some(bucket => hasMonitorSamples(bucket.metrics)) ||
    monitorCandyHistories(row).some(history => history.results.length > 0),
  )
  const warning = active && rows.some(row =>
    ['warning', 'critical'].includes(row.health?.overall) ||
    monitorCandyHistories(row).some(history => {
      const latest = history.results.at(-1)
      return latest?.verdict === 'incorrect' || latest?.verdict === 'error'
    }),
  )
  return { active, warning }
}
