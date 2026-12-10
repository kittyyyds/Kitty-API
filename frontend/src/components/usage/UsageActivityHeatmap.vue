<template>
  <div class="usage-activity" :aria-busy="loading">
    <div class="activity-top">
      <div class="activity-stats">
        <span v-for="[label, value] in stats" :key="label">{{ t(`usage.editorial.${label}`) }} <b>{{ value }}</b></span>
      </div>
      <div class="usage-segment">
        <button v-for="m in modes" :key="m" type="button" :aria-pressed="mode === m" @click="mode = m">{{ t(`usage.editorial.${m}`) }}</button>
      </div>
    </div>
    <div v-if="loading" class="activity-wait">{{ t('common.loading') }}</div>
    <div v-else class="activity-scroll" role="region" tabindex="0" :aria-label="t('usage.editorial.activityTitle')">
      <div class="activity-calendar" :style="{ '--weeks': weeks.length }">
        <div class="activity-months"><span v-for="week in weeks" :key="week.key">{{ week.month }}</span></div>
        <div v-if="mode !== 'weekly'" class="activity-days"><small v-for="day in dayNames" :key="day">{{ day }}</small></div>
        <div class="activity-cells" :class="{ 'is-weekly': mode === 'weekly' }">
          <i v-for="cell in painted" :key="cell.key" :data-level="cell.level" :title="cell.hint" />
        </div>
      </div>
    </div>
    <footer>
      <span>{{ start }} — {{ end }}</span>
      <span>{{ t('usage.editorial.outside') }} <i data-level="-1" /> · {{ t('usage.editorial.less') }} <i v-for="n in 5" :key="n" :data-level="n-1" /> {{ t('usage.editorial.more') }}</span>
    </footer>
  </div>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TrendDataPoint } from '@/types'

const props = defineProps<{ trend: TrendDataPoint[]; start: string; end: string; loading: boolean }>()
const { t, locale } = useI18n()
const modes = ['daily', 'weekly', 'cumulative'] as const
const mode = ref<typeof modes[number]>('daily')
const DAY = 86_400_000
const iso = (ms: number) => new Date(ms).toISOString().slice(0, 10)
const inRange = (day: string) => day >= props.start && day <= props.end
const totals = computed(() => {
  const days = new Map<string, { tokens: number; requests: number }>()
  for (const row of props.trend) {
    const key = row.date.slice(0, 10)
    if (!inRange(key)) continue
    const day = days.get(key) ?? { tokens: 0, requests: 0 }
    day.tokens += row.total_tokens || 0
    day.requests += row.requests || 0
    days.set(key, day)
  }
  return days
})
const dayNames = computed(() => {
  const fmt = new Intl.DateTimeFormat(locale.value, { weekday: 'short', timeZone: 'UTC' })
  return Array.from({ length: 7 }, (_, i) => fmt.format(Date.UTC(2024, 0, 1 + i))) // Monday first.
})
const weeks = computed(() => {
  const end = Date.parse(`${props.end}T00:00:00Z`)
  if (!Number.isFinite(end)) return []
  const firstMonday = end - ((new Date(end).getUTCDay() + 6) % 7 + 52 * 7) * DAY
  const month = new Intl.DateTimeFormat(locale.value, { month: 'short', timeZone: 'UTC' })
  return Array.from({ length: 53 }, (_, w) => {
    const days = Array.from({ length: 7 }, (_, i) => iso(firstMonday + (w * 7 + i) * DAY))
    const firstOfMonth = days.find(date => date.endsWith('-01'))
    return { key: days[0], days, month: firstOfMonth ? month.format(Date.parse(firstOfMonth)) : '' }
  })
})
const painted = computed(() => {
  const first = weeks.value[0]?.key ?? props.start
  const tokensFor = (day: string) => totals.value.get(day)?.tokens ?? 0
  let cumulative = [...totals.value].reduce((n, [day, entry]) => day < first ? n + entry.tokens : n, 0)
  const cells = weeks.value.flatMap(week => {
    if (mode.value === 'weekly') {
      const days = week.days.filter(inRange)
      return [{ key: week.key, active: !!days.length, value: days.reduce((n, day) => n + tokensFor(day), 0), date: `${week.key} — ${week.days[6]}` }]
    }
    return week.days.map(day => {
      const value = tokensFor(day)
      cumulative += value
      return { key: day, active: inRange(day), value: mode.value === 'cumulative' ? cumulative : value, date: day }
    })
  })
  const max = Math.max(1, ...cells.filter(c => c.active).map(c => c.value))
  return cells.map(c => ({ key: c.key, level: c.active ? Math.ceil(c.value / max * 4) : -1,
    hint: `${c.date} · ${c.active ? `${c.value.toLocaleString(locale.value)} Token` : t('usage.editorial.outside')}` }))
})
const stats = computed(() => {
  const days = [...totals.value].filter(([, entry]) => entry.requests || entry.tokens)
  const peak = days.reduce<typeof days[number] | undefined>((p, d) => !p || p[1].tokens < d[1].tokens ? d : p, undefined)
  const fmt = new Intl.NumberFormat(locale.value, { notation: 'compact' })
  return [['activeDays', String(days.length)], ['total', fmt.format(days.reduce((n, [, d]) => n + d.tokens, 0))],
    ['requests', fmt.format(days.reduce((n, [, d]) => n + d.requests, 0))], ['peak', peak?.[0] ?? '—']]
})
</script>
