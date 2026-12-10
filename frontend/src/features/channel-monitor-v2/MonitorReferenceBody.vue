<template>
<section class="kitty-monitor-card-body" data-testid="reference-monitor-body" style="min-width:0;margin-top:16px">
  <dl class="kitty-monitor-card-metrics" style="display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:6px;margin:0">
    <div v-for="metric in metrics" :key="metric.key" :data-metric="metric.key" style="min-width:0;border:1px solid var(--kc-border,#e5e7eb);border-radius:16px;padding:11px 8px;background:var(--kc-surface-soft,transparent)">
      <dt class="text-[10px] text-gray-500 dark:text-gray-400" :title="metric.description" style="margin:0;display:flex;align-items:center;gap:4px;line-height:1.5">
        <svg v-if="metric.key === 'latency'" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true" style="flex:none"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>
        <svg v-else-if="metric.key === 'success'" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true" style="flex:none"><path d="M2 12h5l3-7 4 14 3-7h5"/></svg>
        <svg v-else width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true" style="flex:none"><ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v7c0 1.7 3.6 3 8 3s8-1.3 8-3V5M4 12v7c0 1.7 3.6 3 8 3s8-1.3 8-3v-7"/></svg>
        <span style="min-width:0">{{ metric.label }}</span>
      </dt>
      <div class="text-[10px] text-gray-400 dark:text-gray-500" style="line-height:1.5;margin-top:1px">{{ metric.period }}</div>
      <dd class="font-mono text-base font-semibold tabular-nums text-gray-800 dark:text-gray-100" :style="{ color: metric.color || undefined }" style="margin:5px 0 0;white-space:nowrap">{{ metric.value }}</dd>
    </div>
  </dl>
  <div class="kitty-monitor-card-history" style="margin-top:13px;padding-top:11px;border-top:1px solid var(--kc-border,#e5e7eb)">
    <div style="display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;margin-bottom:8px">
      <div class="text-[10px] text-gray-500 dark:text-gray-400" style="min-width:0;line-height:1.5">
        <div>{{ copy.history }}</div>
        <time :datetime="updatedAt || undefined">{{ updatedLabel }}</time>
      </div>
      <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap">
        <button type="button" data-testid="reference-view-models" @click="openModels(row)" :aria-label="copy.models + ' · ' + row.group_name" class="text-[10px] font-medium text-gray-700 dark:text-gray-200" style="display:inline-flex;align-items:center;gap:4px;border:1px solid var(--kc-border,#e5e7eb);border-radius:999px;padding:5px 8px;background:transparent;cursor:pointer;white-space:nowrap">
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01"/></svg>
          {{ copy.models }}
        </button>
        <button type="button" data-testid="reference-create-key" @click="createKey(row)" :aria-label="copy.createKey + ' · ' + row.group_name" class="text-[10px] font-medium text-gray-700 dark:text-gray-200" style="display:inline-flex;align-items:center;gap:4px;border:1px solid var(--kc-border,#e5e7eb);border-radius:999px;padding:5px 8px;background:transparent;cursor:pointer;white-space:nowrap">
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><circle cx="8" cy="8" r="5"/><path d="m12 12 8 8m-2-2 2-2m-5-1 2-2"/></svg>
          {{ copy.createKey }}
        </button>
      </div>
    </div>
    <div v-if="slots.length" role="group" :aria-label="copy.timeline" style="display:grid;grid-template-columns:repeat(24,minmax(0,1fr));gap:3px;height:20px" data-testid="reference-24h-timeline">
      <span v-for="slot in slots" :key="slot.start" role="img" tabindex="0" :aria-label="slot.title" :title="slot.title" :data-state="slot.state" :style="{ backgroundColor: slot.color, border: slot.border }" style="display:block;min-width:0;height:20px;border-radius:4px;box-sizing:border-box;cursor:help" />
    </div>
    <p v-else class="text-[10px] text-gray-400 dark:text-gray-500" style="margin:4px 0">{{ copy.noHistory }}</p>
    <div class="text-[10px] text-gray-400 dark:text-gray-500" style="display:flex;justify-content:space-between;gap:8px;line-height:1.5;margin-top:4px">
      <span>{{ copy.past }}</span><span>{{ copy.now }}</span>
    </div>
    <div class="text-[10px] text-gray-500 dark:text-gray-400" data-testid="reference-status-legend" style="display:flex;align-items:center;gap:10px;flex-wrap:wrap;line-height:1.5;margin-top:5px">
      <span v-for="item in legend" :key="item.state" :title="item.title" style="display:inline-flex;align-items:center;gap:4px;white-space:nowrap">
        <i aria-hidden="true" :style="{ backgroundColor: item.color, border: item.border }" style="display:inline-block;box-sizing:border-box;width:7px;height:7px;border-radius:2px;flex:none" />{{ item.label }}
      </span>
    </div>
  </div>
</section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { MonitorCoverage, MonitorMatrixRow } from '@/api/channelMonitorV2'
import { referenceMonitorMetrics, referenceMonitorTimeline } from './monitorReferenceCard'

const props = defineProps<{ row: MonitorMatrixRow; coverage?: MonitorCoverage }>()
const emit = defineEmits<{
  'open-models': [row: MonitorMatrixRow]
  'create-key': [row: MonitorMatrixRow]
}>()
const { locale } = useI18n()
const zh = computed(() => locale.value.startsWith('zh'))
const copy = computed(() => zh.value ? {
  latency: '平均延迟', success: '成功率', cache: '缓存命中率', day: '近 24 小时', cachePeriod: '近 1440 分钟',
  models: '查看模型', createKey: '创建 API 密钥', history: '近 24 小时', timeline: '近 24 小时逐小时成功率',
  past: '过去', now: '现在', noHistory: '暂无历史数据', noSamples: '该小时暂无可用成功率数据',
  noData: '无数据', noDataDescription: '暂无请求或统计数据不足，无法可靠计算该小时成功率',
  latencyDescription: '近 24 小时成功请求的平均总耗时',
  successDescription: '近 24 小时实际成功请求占比', cacheDescription: '近 24 小时符合缓存统计条件的缓存命中率',
} : {
  latency: 'Average latency', success: 'Success rate', cache: 'Cache hit rate', day: 'Last 24 hours', cachePeriod: 'Last 1440 minutes',
  models: 'View models', createKey: 'Create API key', history: 'Last 24 hours', timeline: 'Hourly success rate over the last 24 hours',
  past: 'Past', now: 'Now', noHistory: 'No history available', noSamples: 'No usable success-rate data for this hour',
  noData: 'No data', noDataDescription: 'No requests or insufficient data to calculate a reliable hourly success rate',
  latencyDescription: 'Average total duration of successful requests over 24 hours',
  successDescription: 'Actual successful requests over all requests in the last 24 hours', cacheDescription: 'Cache hit rate for eligible traffic over 24 hours',
})
const colors = { healthy: '#34d399', warning: '#a7f3d0', critical: '#fbbf24', unknown: 'transparent' }
const border = (state: string) => state === 'unknown' ? '1px solid var(--kc-border,#d1d5db)' : '1px solid transparent'
const percent = (value: number | null) => value == null ? '—' : (value * 100).toFixed(2) + '%'
function date(value: number | string) {
  const time = new Date(value)
  return Number.isFinite(time.getTime()) ? time.toLocaleString(zh.value ? 'zh-CN' : 'en-US', {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false,
  }) : ''
}
const slots = computed(() => referenceMonitorTimeline(props.row, props.coverage).map(slot => ({
  ...slot,
  color: colors[slot.state],
  border: border(slot.state),
  title: (props.row.group_name || props.row.platform) + ' · ' + date(slot.start) + ' – ' + date(slot.end)
    + ' · ' + copy.value.success + ': ' + (slot.successRate == null ? copy.value.noSamples : percent(slot.successRate)),
})))
const updatedAt = computed(() => props.coverage?.data_through || '')
const updatedLabel = computed(() => date(updatedAt.value) || copy.value.noHistory)
const legend = computed(() => [
  { state: 'healthy', label: '≥99%', title: undefined },
  { state: 'warning', label: '95–<99%', title: undefined },
  { state: 'critical', label: '<95%', title: undefined },
  { state: 'unknown', label: copy.value.noData, title: copy.value.noDataDescription },
].map(item => ({ ...item, color: colors[item.state as keyof typeof colors], border: border(item.state) })))
const metrics = computed(() => {
  const metric = referenceMonitorMetrics(props.row)
  return [
    { key: 'latency', label: copy.value.latency, period: copy.value.day, value: metric.averageLatencyMs == null ? '—' : (metric.averageLatencyMs / 1000).toFixed(2) + 's', description: copy.value.latencyDescription },
    { key: 'success', label: copy.value.success, period: copy.value.day, value: percent(metric.successRate), description: copy.value.successDescription, color: metric.successRate == null ? undefined : metric.successRate >= .95 ? 'var(--kc-success,#059669)' : 'var(--kc-warning,#b45309)' },
    { key: 'cache', label: copy.value.cache, period: copy.value.cachePeriod, value: percent(metric.cacheHitRate), description: copy.value.cacheDescription },
  ]
})
const openModels = (row: MonitorMatrixRow) => emit('open-models', row)
const createKey = (row: MonitorMatrixRow) => emit('create-key', row)
</script>

