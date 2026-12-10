import type { HealthState, MonitorMatrixRow } from '@/api/channelMonitorV2'
import { hasMonitorSamples, monitorCandyHistories } from './monitorCards'
import { monitorRecentState } from './monitorRecentStatus'

export const monitorGroupKey = (row: Pick<MonitorMatrixRow, 'platform'|'group_id'|'group_name'>) => `${row.platform}:${row.group_id ?? row.group_name ?? ''}`
export function monitorRowHealth(row: MonitorMatrixRow): HealthState {
  if (hasMonitorSamples(row.metrics) && row.health.overall !== 'unknown') return row.health.overall
  const buckets = [...(row.sample_buckets || []), ...(row.buckets || [])]
    .filter(bucket => hasMonitorSamples(bucket.metrics) && bucket.health.overall !== 'unknown')
    .sort((a,b) => Date.parse(a.bucket_start) - Date.parse(b.bucket_start))
  const latest = buckets.at(-1)
  if (latest) return latest.health.overall
  const requests = [...(row.recent_requests || [])].sort((a,b) => Date.parse(a.occurred_at) - Date.parse(b.occurred_at))
  const last = requests.at(-1)
  if (last) return last.status === 'success' || last.status === 'slow' ? 'healthy' : 'critical'
  const probes = monitorCandyHistories(row).flatMap(history => history.results).sort((a,b) => Date.parse(a.checked_at)-Date.parse(b.checked_at))
  const probe = probes.at(-1)
  return !probe ? 'unknown' : probe.verdict === 'correct' ? 'healthy' : probe.verdict === 'incorrect' ? 'warning' : 'critical'
}
/** The caller supplies a separate seven-day matrix. Missing rates are not silently treated as 100%. */
export function summarizeMonitorRows(rows: readonly MonitorMatrixRow[], sevenDayRows: readonly MonitorMatrixRow[] = [], now = Date.now()) {
  const states = rows.map(row => Object.prototype.hasOwnProperty.call(row, 'kitty_recent_status') ? monitorRecentState(row, now) : monitorRowHealth(row))
  const availabilityByGroup: Record<string,number|null> = {}
  for (const row of sevenDayRows) {
    const error = row.metrics.error_rate
    availabilityByGroup[monitorGroupKey(row)] = hasMonitorSamples(row.metrics) && Number.isFinite(error) && error >= 0 && error <= 1 ? (1-error)*100 : null
  }
  const values = Object.values(availabilityByGroup).filter((value):value is number => value != null)
  return {total:rows.length,healthy:states.filter(state=>state==='healthy').length,abnormal:states.filter(state=>state==='warning'||state==='critical').length,unknown:states.filter(state=>state==='unknown').length,availability:values.length ? values.reduce((a,b)=>a+b,0)/values.length : null,availabilityByGroup}
}
