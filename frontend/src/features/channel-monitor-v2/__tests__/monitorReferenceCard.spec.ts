import { describe, expect, it } from 'vitest'
import type { MonitorCoverage, MonitorMatrixBucket, MonitorMatrixRow, MonitorMetric } from '@/api/channelMonitorV2'
import { monitorCreateKeyHref, referenceMonitorMetrics, referenceMonitorTimeline } from '../monitorReferenceCard'

type Metric = MonitorMetric & { success_rate?: number | null }
const HOUR = 3_600_000
const start = Date.parse('2026-12-09T04:00:00+08:00')
const coverage: MonitorCoverage = {
  requested_start: new Date(start).toISOString(),
  requested_end: new Date(start + 24 * HOUR).toISOString(),
  coverage_start: new Date(start + 3 * HOUR).toISOString(),
  data_through: new Date(start + 23.5 * HOUR).toISOString(),
  computed_at: new Date(start + 23.6 * HOUR).toISOString(),
  aggregation_lag_seconds: 60,
  coverage_complete: false,
  bucket_seconds: 3600,
}

function metric(patch: Partial<Metric> = {}): Metric {
  return {
    has_samples: false, request_count: 100, success_requests: 80, error_requests: 20,
    token_count: 1000, rpm: 1, tpm: 10, error_rate: 0.01, cache_rate: 0.4,
    cache_rate_numerator: 40, cache_rate_denominator: 100,
    ttft: { sample_count: 100, p50_ms: 100, p95_ms: 300, avg_ms: 200 },
    duration: { sample_count: 100, p50_ms: 500, p95_ms: 2000, avg_ms: 1200 },
    ...patch,
  }
}

function row(metrics = metric(), buckets: MonitorMatrixBucket[] = []): MonitorMatrixRow {
  return {
    platform: 'openai', group_id: 7, metrics,
    health: { overall: 'healthy', error_rate: 'healthy', ttft: 'healthy', minimum_sample: 50 },
    buckets,
  }
}

function bucket(hour: number, patch: Partial<Metric> = {}): MonitorMatrixBucket {
  const item = row(metric(patch))
  return { bucket_start: new Date(start + hour * HOUR).toISOString(), metrics: item.metrics, health: item.health }
}

function redacted(patch: Partial<Metric> = {}): Metric {
  return metric({
    has_samples: true, request_count: 0, success_requests: 0, error_requests: 0,
    cache_rate_numerator: 0, cache_rate_denominator: 0,
    duration: { sample_count: 0, p50_ms: 500, p95_ms: 2000, avg_ms: 1200 },
    ...patch,
  })
}

describe('referenceMonitorMetrics uses real 24h matrix metrics', () => {
  it('uses duration average and raw success counts for admins even with has_samples=false', () => {
    expect(referenceMonitorMetrics(row())).toEqual({ averageLatencyMs: 1200, successRate: 0.8, cacheHitRate: 0.4 })
  })

  it('prefers success_rate over counts and never complements the filtered error_rate', () => {
    expect(referenceMonitorMetrics(row(metric({ success_rate: 0.7 }))).successRate).toBe(0.7)
    expect(referenceMonitorMetrics(row(redacted({ error_rate: 0 }))).successRate).toBeNull()
    expect(referenceMonitorMetrics(row(metric({ success_rate: null }))).successRate).toBe(0.8)
  })

  it('retains averages, success rate and sampled 0% cache in redacted user payloads', () => {
    expect(referenceMonitorMetrics(row(redacted({ success_rate: 0, has_cache_samples: true, cache_rate: 0 }))))
      .toEqual({ averageLatencyMs: 1200, successRate: 0, cacheHitRate: 0 })
  })

  it('returns unknown latency when only TTFT and duration percentiles exist', () => {
    const metrics = metric({ duration: { sample_count: 100, avg_ms: null, p50_ms: 500, p95_ms: 2000 } })
    expect(referenceMonitorMetrics(row(metrics)).averageLatencyMs).toBeNull()
  })

  it('requires evidence of traffic for latency and success, preserving genuine zero latency', () => {
    const empty = redacted({ has_samples: false, success_rate: 1, cache_rate: 0 })
    expect(referenceMonitorMetrics(row(empty))).toEqual({ averageLatencyMs: null, successRate: null, cacheHitRate: null })
    expect(referenceMonitorMetrics(row(metric({ duration: { ...empty.duration, avg_ms: 0 } }))).averageLatencyMs).toBe(0)
  })

  it.each([
    { has_cache_samples: true, cache_rate_numerator: 0, cache_rate_denominator: 0 },
    { has_cache_samples: false, cache_rate_numerator: 0, cache_rate_denominator: 10 },
    { has_cache_samples: undefined, cache_rate_numerator: 10, cache_rate_denominator: 0 },
  ])('accepts independent cache sampling evidence: %j', patch => {
    expect(referenceMonitorMetrics(row(redacted({ ...patch, cache_rate: 0 }))).cacheHitRate).toBe(0)
  })

  it('does not infer cache sampling from traffic or the cache percentage', () => {
    expect(referenceMonitorMetrics(row(redacted({ cache_rate: 0.7 }))).cacheHitRate).toBeNull()
    expect(referenceMonitorMetrics(row(metric({
      has_cache_samples: false, cache_rate_numerator: Number.NaN, cache_rate_denominator: Number.POSITIVE_INFINITY,
    }))).cacheHitRate).toBeNull()
  })

  it.each([Number.NaN, Number.POSITIVE_INFINITY, Number.NEGATIVE_INFINITY, -1])('rejects invalid average latency %s', value => {
    expect(referenceMonitorMetrics(row(metric({ duration: { ...metric().duration, avg_ms: value } }))).averageLatencyMs).toBeNull()
  })

  it.each([Number.NaN, Number.POSITIVE_INFINITY, Number.NEGATIVE_INFINITY, -0.01, 1.01])('rejects invalid rates %s without falling back', value => {
    const result = referenceMonitorMetrics(row(metric({ success_rate: value, cache_rate: value, has_cache_samples: true })))
    expect(result.successRate).toBeNull()
    expect(result.cacheHitRate).toBeNull()
  })

  it.each([
    { request_count: 0, success_requests: 0 },
    { request_count: -10, success_requests: 0 },
    { request_count: Number.NaN, success_requests: 0 },
    { request_count: Number.POSITIVE_INFINITY, success_requests: 80 },
    { request_count: Number.MAX_SAFE_INTEGER + 1, success_requests: 80 },
    { request_count: 10.5, success_requests: 10 },
    { request_count: 10, success_requests: -1 },
    { request_count: 10, success_requests: 11 },
    { request_count: 10, success_requests: Number.NaN },
    { request_count: 10, success_requests: 1.5 },
  ])('requires reliable counts for the fallback: %j', patch => {
    expect(referenceMonitorMetrics(row(metric(patch))).successRate).toBeNull()
  })
})

describe('referenceMonitorTimeline preserves the selected 24 hourly intervals', () => {
  it('keeps gaps, requested bounds, bucket identities and chronological order', () => {
    const first = bucket(0, { success_rate: 0.99 })
    const last = bucket(23, { success_rate: 0.94 })
    const items = Object.freeze([Object.freeze(last), Object.freeze(first)])
    const slots = referenceMonitorTimeline({ buckets: items }, Object.freeze({ ...coverage }))
    expect(slots).toHaveLength(24)
    expect(slots.map(slot => [slot.start, slot.end])).toEqual(
      Array.from({ length: 24 }, (_, index) => [start + index * HOUR, start + (index + 1) * HOUR]),
    )
    expect(slots[0]).toMatchObject({ bucket: first, successRate: 0.99, state: 'healthy' })
    expect(slots[0].bucket).toBe(first)
    expect(slots[23]).toMatchObject({ bucket: last, successRate: 0.94, state: 'critical' })
    expect(slots.slice(1, 23).every(slot => slot.successRate === null && slot.state === 'unknown' && !slot.bucket)).toBe(true)
  })

  it('never fills a missing hour from unrestricted sample_buckets or row totals', () => {
    const original = { ...row(), sample_buckets: [bucket(1), bucket(-100), bucket(100)] }
    expect(referenceMonitorTimeline(original, coverage).every(slot => !slot.bucket && slot.successRate === null && slot.state === 'unknown')).toBe(true)
    original.buckets = [bucket(5)]
    const slots = referenceMonitorTimeline(original, coverage)
    expect(slots.filter(slot => slot.bucket)).toHaveLength(1)
    expect(slots[1].state).toBe('unknown')
    expect(slots[5].successRate).toBe(0.8)
  })

  it('ignores out-of-range, exclusive-end, invalid and misaligned buckets', () => {
    const invalid = { ...bucket(0), bucket_start: 'invalid' }
    const slots = referenceMonitorTimeline(row(metric(), [bucket(-1), bucket(24), bucket(25), bucket(0.5), invalid, bucket(2)]), coverage)
    expect(slots.filter(slot => slot.bucket).map(slot => slot.start)).toEqual([start + 2 * HOUR])
  })

  it.each([
    { label: '90m', patch: { requested_end: new Date(start + 1.5 * HOUR).toISOString() } },
    { label: '7d', patch: { requested_end: new Date(start + 7 * 24 * HOUR).toISOString() } },
    { label: 'reversed', patch: { requested_end: new Date(start - HOUR).toISOString() } },
    { label: 'missing end', patch: { requested_end: undefined } },
    { label: 'invalid start', patch: { requested_start: 'invalid' } },
    { label: 'invalid end', patch: { requested_end: 'invalid' } },
    { label: 'wrong bucket size', patch: { bucket_seconds: 300 } },
  ])('rejects $label coverage instead of inventing a 24h window', ({ patch }) => {
    expect(referenceMonitorTimeline(row(metric(), [bucket(0)]), { ...coverage, ...patch })).toEqual([])
  })

  it('does not substitute coverage_start, data_through or wall clock for missing coverage', () => {
    expect(referenceMonitorTimeline(row(), undefined)).toEqual([])
    expect(referenceMonitorTimeline(row(), null)).toEqual([])
    expect(referenceMonitorTimeline(row(), { ...coverage, requested_start: '' })).toEqual([])
  })

  it.each([
    [1, 'healthy'], [0.99, 'healthy'], [0.9899, 'warning'], [0.95, 'warning'],
    [0.9499, 'critical'], [0, 'critical'], [null, 'unknown'], [Number.NaN, 'unknown'],
  ] as const)('colors real success rate %s as %s regardless of health or error_rate', (success_rate, state) => {
    const item = bucket(0, { ...redacted({ success_rate }), error_rate: 0 })
    expect(referenceMonitorTimeline(row(metric(), [item]), coverage)[0].state).toBe(state)
  })

  it('weights multiple models using actual successes and requests without merging latency', () => {
    const many = bucket(4, { request_count: 1000, success_requests: 900, success_rate: 0.9 })
    const few = bucket(4, { request_count: 1, success_requests: 1, success_rate: 1 })
    const result = referenceMonitorTimeline(row(metric(), [many, few]), coverage)[4]
    expect(result.successRate).toBeCloseTo(901 / 1001)
    expect(result.state).toBe('critical')
    expect(result).not.toHaveProperty('bucket')
    expect(many.metrics.duration.avg_ms).toBe(1200)
  })

  it('keeps multiple redacted model buckets unknown even when their percentages agree', () => {
    const model = bucket(6, redacted({ success_rate: 1 }))
    const visible = bucket(6, { request_count: 100, success_requests: 100 })
    for (const models of [[model, { ...model }], [visible, model], [model, visible]]) {
      expect(referenceMonitorTimeline(row(metric(), models), coverage)[6]).toEqual({
        start: start + 6 * HOUR, end: start + 7 * HOUR, successRate: null, state: 'unknown',
      })
    }
  })

  it('rejects invalid or overflowing weights without dropping the uncertain model', () => {
    const visible = bucket(8)
    const invalid = bucket(8, { success_requests: 101 })
    expect(referenceMonitorTimeline(row(metric(), [visible, invalid]), coverage)[8].state).toBe('unknown')
    const huge = bucket(8, { request_count: Number.MAX_SAFE_INTEGER, success_requests: Number.MAX_SAFE_INTEGER })
    expect(referenceMonitorTimeline(row(metric(), [huge, huge]), coverage)[8].successRate).toBeNull()
  })

  it('uses count fallback in a single hourly bucket and leaves unsampled placeholders unknown', () => {
    const slots = referenceMonitorTimeline(row(metric(), [
      bucket(0, { request_count: 100, success_requests: 96, has_samples: false }),
      bucket(1, { request_count: 0, success_requests: 0, has_samples: false, success_rate: 1 }),
    ]), coverage)
    expect(slots[0]).toMatchObject({ successRate: 0.96, state: 'warning' })
    expect(slots[1]).toMatchObject({ successRate: null, state: 'unknown' })
  })

  it('accepts equivalent ISO timezone representations of the requested boundaries', () => {
    const item = { ...bucket(0), bucket_start: '2026-12-09T04:00:00+08:00' }
    expect(referenceMonitorTimeline(row(metric(), [item]), { ...coverage, requested_start: item.bucket_start })[0].bucket).toBe(item)
  })
})

describe('monitorCreateKeyHref', () => {
  it('includes only positive safe integer group IDs', () => {
    expect(monitorCreateKeyHref()).toBe('/keys?create=1')
    expect(monitorCreateKeyHref(1)).toBe('/keys?create=1&group_id=1')
    expect(monitorCreateKeyHref(42)).toBe('/keys?create=1&group_id=42')
    expect(monitorCreateKeyHref(Number.MAX_SAFE_INTEGER)).toBe(`/keys?create=1&group_id=${Number.MAX_SAFE_INTEGER}`)
  })

  it.each([
    0, -0, -1, 1.5, Number.NaN, Number.POSITIVE_INFINITY, Number.NEGATIVE_INFINITY,
    Number.MAX_SAFE_INTEGER + 1, 1e30, null, true, '7', '7&admin=1', '7#fragment',
    '7%26create=0', { toString: () => '7&admin=1' },
  ])('omits invalid or injectable group ID %s', value => {
    expect(monitorCreateKeyHref(value as number)).toBe('/keys?create=1')
  })
})
