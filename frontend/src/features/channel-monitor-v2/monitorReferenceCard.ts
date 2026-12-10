import type { MonitorCoverage, MonitorMatrixBucket, MonitorMetric } from '@/api/channelMonitorV2'

// The server already sends success_rate; keep older frontend API types compatible.
type ReferenceMetric = MonitorMetric & { success_rate?: number | null }
type ReferenceBucket = MonitorMatrixBucket & { metrics: ReferenceMetric }
type ReferenceRow = { metrics: ReferenceMetric; buckets: readonly ReferenceBucket[] }
type ReferenceCoverage = Pick<MonitorCoverage, 'requested_start' | 'requested_end' | 'bucket_seconds'>
type ReferenceMetrics = {
  averageLatencyMs: number | null
  successRate: number | null
  cacheHitRate: number | null
}
type ReferenceSlot = {
  start: number
  end: number
  bucket?: MonitorMatrixBucket
  successRate: number | null
  state: 'healthy' | 'warning' | 'critical' | 'unknown'
}

const HOUR_MS = 3_600_000
const SLOT_COUNT = 24

function nonnegativeFinite(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value) && value >= 0
}

function positiveFinite(value: unknown): boolean {
  return nonnegativeFinite(value) && value > 0
}

function rate(value: unknown): number | null {
  return nonnegativeFinite(value) && value <= 1 ? value : null
}

function positiveCount(value: number): boolean {
  return Number.isSafeInteger(value) && value > 0
}

function requestCounts(metric: ReferenceMetric): { requests: number; successes: number } | null {
  const requests = metric.request_count
  const successes = metric.success_requests
  if (!positiveCount(requests) || !Number.isSafeInteger(successes) || successes < 0 || successes > requests) return null
  return { requests, successes }
}

function successRate(metric: ReferenceMetric): number | null {
  if (metric.has_samples !== true && !positiveCount(metric.request_count)) return null
  if (metric.success_rate != null) return rate(metric.success_rate)
  const counts = requestCounts(metric)
  // error_rate excludes ignored errors, so its complement is not success rate.
  return counts ? counts.successes / counts.requests : null
}

/** Metrics from the caller's 24h matrix row, independent of the 90m status. */
export function referenceMonitorMetrics(row: Pick<ReferenceRow, 'metrics'>): ReferenceMetrics {
  const metric = row.metrics
  const sampled = metric.has_samples === true || positiveCount(metric.request_count)
  const average = metric.duration?.avg_ms
  const cacheSampled = metric.has_cache_samples === true
    || positiveFinite(metric.cache_rate_denominator) || positiveFinite(metric.cache_rate_numerator)
  return {
    averageLatencyMs: sampled && nonnegativeFinite(average) ? average : null,
    successRate: successRate(metric),
    cacheHitRate: cacheSampled ? rate(metric.cache_rate) : null,
  }
}

function slotState(success: number | null): ReferenceSlot['state'] {
  if (success === null) return 'unknown'
  if (success >= 0.99) return 'healthy'
  return success >= 0.95 ? 'warning' : 'critical'
}

function mergedSuccessRate(buckets: readonly ReferenceBucket[]): number | null {
  let requests = 0
  let successes = 0
  for (const bucket of buckets) {
    const counts = requestCounts(bucket.metrics)
    // Zeroed privacy counters cannot supply weights, even with has_samples=true.
    if (!counts) return null
    requests += counts.requests
    successes += counts.successes
    if (!Number.isSafeInteger(requests) || !Number.isSafeInteger(successes)) return null
  }
  return requests > 0 ? successes / requests : null
}

/** Invalid coverage has no timeline; valid coverage always has 24 whole hourly slots. */
export function referenceMonitorTimeline(
  row: Pick<ReferenceRow, 'buckets'>,
  coverage: ReferenceCoverage | null | undefined,
): ReferenceSlot[] {
  const start = Date.parse(coverage?.requested_start || '')
  const end = Date.parse(coverage?.requested_end || '')
  if (!Number.isFinite(start) || !Number.isFinite(end)
    || end - start !== SLOT_COUNT * HOUR_MS || coverage?.bucket_seconds !== HOUR_MS / 1000) return []

  const bySlot = Array.from({ length: SLOT_COUNT }, () => [] as ReferenceBucket[])
  // sample_buckets ignores the selected range and must never fill these gaps.
  for (const bucket of row.buckets) {
    const index = (Date.parse(bucket.bucket_start) - start) / HOUR_MS
    if (Number.isInteger(index) && index >= 0 && index < SLOT_COUNT) bySlot[index].push(bucket)
  }

  return bySlot.map((buckets, index) => {
    const bucket = buckets.length === 1 ? buckets[0] : undefined
    const success = bucket ? successRate(bucket.metrics) : mergedSuccessRate(buckets)
    return {
      start: start + index * HOUR_MS,
      end: start + (index + 1) * HOUR_MS,
      // Do not present an arbitrary model's metrics as a merged bucket or average latency.
      ...(bucket ? { bucket } : {}),
      successRate: success,
      state: slotState(success),
    }
  })
}

export function monitorCreateKeyHref(groupId?: number): string {
  return typeof groupId === 'number' && Number.isSafeInteger(groupId) && groupId > 0
    ? `/keys?create=1&group_id=${groupId}`
    : '/keys?create=1'
}
