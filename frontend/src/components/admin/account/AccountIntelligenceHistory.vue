<template>
  <div
    v-if="latest || hasScheduleDisplay"
    class="mt-1 flex w-full max-w-[15rem] flex-col items-start gap-0.5 text-xs leading-4"
    data-testid="account-intelligence-summary"
    :aria-label="t(key + 'title')"
  >
    <template v-if="latest">
      <button
        type="button"
        class="max-w-full truncate text-left font-medium focus-visible:rounded focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
        :class="resultColor"
        :title="tooltip(latest)"
        data-testid="intelligence-result"
        @click="$emit('open')"
      >{{ resultLabel }}</button>
      <p
        class="max-w-full truncate tabular-nums text-gray-500 dark:text-gray-400"
        :title="rateHint"
        data-testid="intelligence-match-rate"
      >
        <span v-if="answerPreview">{{ answerPreview }} | </span>{{ rateLabel }}
      </p>
      <p
        class="max-w-full truncate tabular-nums text-gray-500 dark:text-gray-400"
        :title="requestHint"
        data-testid="intelligence-request-summary"
      >{{ requestSummary }}</p>
      <div class="flex max-w-full gap-0.5 py-0.5" :aria-label="t(key + 'recent', { count: recent.length })">
        <button
          v-for="item in chronological"
          :key="item.id"
          type="button"
          class="h-3 w-1.5 min-w-[3px] shrink rounded-[2px] transition-opacity hover:opacity-75 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-1 dark:focus-visible:ring-offset-dark-800"
          :class="intelligenceColor(item.status)"
          :title="tooltip(item)"
          :aria-label="tooltip(item)"
          data-testid="intelligence-history-bar"
          @click="$emit('open')"
        />
      </div>
      <p class="max-w-full truncate text-gray-500 dark:text-gray-400" :title="modelHint" data-testid="intelligence-model">{{ latest.model }} · {{ reasoningHint(latest) }}</p>
      <time
        class="tabular-nums text-gray-500 dark:text-gray-400"
        :datetime="latest.finished_at || latest.created_at"
        :title="t(key + (latest.finished_at ? 'finished' : 'started'))"
        data-testid="intelligence-time"
      >{{ date(latest.finished_at || latest.created_at) }}</time>
    </template>
    <button
      v-if="schedule?.auto_paused_by_intelligence"
      type="button"
      data-testid="intelligence-auto-paused"
      class="mt-0.5 inline-flex max-w-full items-center gap-1 truncate rounded bg-amber-100/90 px-1.5 py-0.5 text-left text-[11px] font-medium text-amber-800 hover:bg-amber-200/80 dark:bg-amber-900/40 dark:text-amber-200 dark:hover:bg-amber-900/60"
      :title="autoPausedTooltip"
      @click="$emit('openSchedule')"
    >
      <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-amber-500" />
      <span class="truncate">{{ t(key + 'autoPausedBadge', { correct: schedule.consecutive_correct ?? 0, threshold: schedule.resume_threshold || 4 }) }}</span>
    </button>
    <button
      v-if="schedule?.enabled"
      type="button"
      data-testid="intelligence-schedule-countdown"
      class="mt-0.5 inline-flex max-w-full items-center gap-1.5 truncate text-left text-[11px] tabular-nums text-primary-600 hover:underline dark:text-primary-400"
      :title="scheduleTooltip"
      @click="$emit('openSchedule')"
    >
      <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500" />
      <span class="truncate">{{ scheduleCountdownText }}</span>
    </button>
    <span
      v-if="streakWarningText"
      data-testid="intelligence-streak-warning"
      class="max-w-full truncate text-[11px] tabular-nums text-amber-700 dark:text-amber-400"
    >{{ streakWarningText }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { intelligenceColor, type AccountIntelligenceSchedule, type AccountIntelligenceTest } from '@/api/admin/accountIntelligence'

const props = defineProps<{ items: AccountIntelligenceTest[]; schedule?: AccountIntelligenceSchedule | null; now?: number }>()
defineEmits<{ open: []; openSchedule: [] }>()
const { t, locale } = useI18n()
const key = 'admin.accounts.intelligenceSummary.'
const manual = 'admin.accounts.manualIntelligence.'

const hasScheduleDisplay = computed(() => Boolean(props.schedule?.enabled || props.schedule?.auto_paused_by_intelligence))
const formatCountdown = (ms: number): string => {
  const totalSec = Math.max(0, Math.ceil(ms / 1000))
  const hours = Math.floor(totalSec / 3600)
  const mins = Math.floor((totalSec % 3600) / 60)
  const secs = totalSec % 60
  const pad = (n: number) => String(n).padStart(2, '0')
  if (hours > 0) return `${hours}:${pad(mins)}:${pad(secs)}`
  return `${pad(mins)}:${pad(secs)}`
}
const scheduleCountdownText = computed(() => {
  const sched = props.schedule
  if (!sched?.enabled) return ''
  if (!sched.next_run_at) return t(key + 'scheduledDue')
  const target = Date.parse(sched.next_run_at)
  if (Number.isNaN(target)) return t(key + 'scheduledDue')
  const diff = target - (props.now ?? Date.now())
  if (diff <= 0) return t(key + 'scheduledDue')
  return t(key + 'scheduledIn', { countdown: formatCountdown(diff) })
})
const streakWarningText = computed(() => {
  const sched = props.schedule
  if (!sched?.enabled || !sched.auto_pause_enabled || sched.auto_paused_by_intelligence) return ''
  const count = sched.consecutive_incorrect ?? 0
  if (count <= 0) return ''
  return t(key + 'streakWarning', { count, threshold: sched.pause_threshold || 4 })
})
const autoPausedTooltip = computed(() => {
  const sched = props.schedule
  if (!sched?.auto_paused_by_intelligence) return ''
  return [
    t('admin.accounts.intelligenceSchedule.autoPausedBanner', { correct: sched.consecutive_correct ?? 0, threshold: sched.resume_threshold || 4 }),
    sched.auto_paused_at ? `${t('admin.accounts.intelligenceSchedule.lastAutoPaused')}${date(sched.auto_paused_at)}` : '',
  ].filter(Boolean).join('\n')
})
const scheduleTooltip = computed(() => {
  const sched = props.schedule
  if (!sched?.enabled) return ''
  return [
    sched.next_run_at ? `${t('admin.accounts.intelligenceSchedule.next')}${date(sched.next_run_at)}` : '',
    `${sched.model} · ${sched.cron_expression}`,
    sched.auto_pause_enabled ? t('admin.accounts.intelligenceSchedule.streakStatus', {
      incorrect: sched.consecutive_incorrect ?? 0,
      pause: sched.pause_threshold || 4,
      correct: sched.consecutive_correct ?? 0,
      resume: sched.resume_threshold || 4,
    }) : '',
  ].filter(Boolean).join('\n')
})

const recent = computed(() => [...props.items]
  .sort((a, b) => Date.parse(b.created_at) - Date.parse(a.created_at) || b.id.localeCompare(a.id))
  .slice(0, 20))
const chronological = computed(() => [...recent.value].reverse())
const latest = computed(() => recent.value[0])
const graded = computed(() => {
  const current = latest.value
  if (!current?.expected_answer || current.kind !== 'candy') return []
  return recent.value.filter(item =>
    item.kind === current.kind && item.model === current.model &&
    item.reasoning_effort === current.reasoning_effort && item.prompt === current.prompt &&
    item.scoring_version === current.scoring_version && item.expected_answer === current.expected_answer &&
    (item.status === 'correct' || item.status === 'incorrect'))
})
const rateLabel = computed(() => {
  if (latest.value?.kind === 'custom') return t(key + 'unscored')
  if (!graded.value.length) return t(key + 'noScoredResults')
  const rate = (graded.value.filter(item => item.status === 'correct').length / graded.value.length * 100).toFixed(1)
  return t(key + 'matchRate', { rate, count: graded.value.length })
})
// Match rate measures answers, not request reliability. Keep all real history
// bars, and make the excluded request failures visible without a hover.
const requestCounts = computed(() => ({
  completed: recent.value.filter(item => ['correct', 'incorrect', 'completed'].includes(item.status)).length,
  errors: recent.value.filter(item => item.status === 'error').length,
  running: recent.value.filter(item => item.status === 'running').length,
}))
const requestSummary = computed(() => {
  const { completed, errors, running } = requestCounts.value
  return locale.value.startsWith('zh')
    ? `请求完成 ${completed}/${completed + errors} · 异常 ${errors}${running ? ` · 检测中 ${running}` : ''}`
    : `Completed ${completed}/${completed + errors} · Errors ${errors}${running ? ` · Running ${running}` : ''}`
})
const requestHint = computed(() => locale.value.startsWith('zh')
  ? `最近 ${recent.value.length} 条全部检测记录（含手动、自动及不同题目）；请求异常不计入答案匹配率，红条不表示答案错误。`
  : `All ${recent.value.length} recent tests, including manual, scheduled and different questions. Request errors are excluded from answer match rate; red bars do not mean incorrect answers.`)
const rateHint = computed(() => `${t(key + 'rateHint', { count: recent.value.length })} ${requestSummary.value}`)
const resultLabel = computed(() => {
  const item = latest.value
  if (!item) return ''
  if (item.status === 'correct' || item.status === 'incorrect') {
    return t(key + item.status, { answer: item.expected_answer || '—' })
  }
  return t(key + 'result', { status: t(manual + item.status) })
})
const resultColor = computed(() => ({
  correct: 'text-emerald-600 dark:text-emerald-400',
  incorrect: 'text-amber-700 dark:text-amber-400',
  error: 'text-red-600 dark:text-red-400',
  running: 'text-blue-600 dark:text-blue-400',
  completed: 'text-gray-600 dark:text-gray-400',
}[latest.value?.status || 'completed']))
const answerPreview = computed(() => {
  const item = latest.value
  if (!item || !['correct', 'incorrect'].includes(item.status)) return ''
  const text = item.response.trim().replace(/\s+/g, ' ')
  return text.length <= 12 ? text : ''
})
const reasoningHint = (item: AccountIntelligenceTest) => {
  const effective = item.reasoning_effort || (locale.value.startsWith('zh') ? '默认' : 'default')
  const requested = item.requested_reasoning_effort
  return requested && requested !== item.reasoning_effort
    ? (locale.value.startsWith('zh') ? `思考强度 ${requested} → ${effective}（模型兼容）` : `Reasoning ${requested} → ${effective} (model compatibility)`)
    : (locale.value.startsWith('zh') ? `思考强度 ${effective}` : `Reasoning ${effective}`)
}
const modelHint = computed(() => {
  const item = latest.value
  return item ? [item.model, reasoningHint(item), item.upstream_model && item.upstream_model !== item.model ? item.upstream_model : ''].filter(Boolean).join(' · ') : ''
})
const date = (value: string) => {
  const at = new Date(value)
  return Number.isNaN(at.getTime()) ? '—' : at.toLocaleString(locale.value === 'zh' ? 'zh-CN' : 'en-GB', { hour12: false })
}
const tooltip = (item: AccountIntelligenceTest) => [
  `${date(item.finished_at || item.created_at)} · ${item.model} · ${t('admin.accounts.intelligenceSchedule.' + (item.source === 'scheduled' ? 'automatic' : 'manual'))} · ${t(manual + item.status)}`,
  reasoningHint(item),
  item.expected_answer ? `${t(manual + 'expected')}：${item.expected_answer}` : '',
  `${t(manual + 'question')}：${item.prompt}`,
  item.response ? `${t(manual + 'answer')}：${item.response}` : '',
  item.error ? `${t(manual + 'answer')}：${item.error}` : '',
  !item.response && !item.error ? `${t(manual + 'answer')}：…` : '',
].filter(Boolean).join('\n')
</script>
