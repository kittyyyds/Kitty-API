<template>
 <BaseDialog :show="true" :title="t(key + 'title')" width="wide" @close="$emit('close')">
  <form class="space-y-4" @submit.prevent="save">
   <div class="flex flex-wrap items-center justify-between gap-2">
    <p class="font-semibold text-gray-900 dark:text-white">#{{ account.id }} · {{ account.name }}</p>
    <span
     v-if="saved?.auto_paused_by_intelligence"
     class="inline-flex items-center gap-1.5 rounded-full bg-amber-100 px-2.5 py-0.5 text-xs font-medium text-amber-800 dark:bg-amber-900/40 dark:text-amber-200"
    >
     <span class="h-1.5 w-1.5 rounded-full bg-amber-500" />
     {{ t('admin.accounts.intelligenceSummary.autoPausedBadge', { correct: saved.consecutive_correct ?? 0, threshold: saved.resume_threshold || 4 }) }}
    </span>
   </div>
   <p class="text-xs leading-relaxed text-gray-500 dark:text-gray-400">{{ t(key + 'hint') }}</p>
   <p v-if="loading" role="status" class="text-sm text-gray-500 dark:text-gray-400">{{ t('common.loading') }}</p>
   <template v-else-if="loaded">
    <!-- 状态与倒计时卡片 -->
    <div class="rounded-xl border border-gray-200/80 bg-gray-50/80 p-3.5 text-sm dark:border-dark-600 dark:bg-dark-800/80" role="status">
     <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="min-w-0 flex-1 space-y-1">
       <div class="flex flex-wrap items-center gap-2 font-medium text-gray-900 dark:text-white">
        <span
         class="h-2 w-2 shrink-0 rounded-full"
         :class="saved?.enabled ? 'animate-pulse bg-emerald-500' : 'bg-gray-400 dark:bg-dark-500'"
        />
        <span>{{ t(key + (saved?.enabled ? 'active' : 'paused')) }}</span>
        <span v-if="saved?.enabled && saved?.next_run_at" class="tabular-nums text-primary-600 dark:text-primary-400">
         · {{ nextCountdownText }}
        </span>
       </div>
       <div class="flex flex-wrap gap-x-4 gap-y-0.5 text-xs text-gray-500 dark:text-gray-400">
        <span v-if="saved?.next_run_at">{{ t(key + 'next') }} {{ date(saved.next_run_at) }}</span>
        <span v-if="saved?.last_attempt_at">{{ t(key + 'last') }} {{ date(saved.last_attempt_at) }}</span>
        <span v-if="saved?.timezone">{{ t(key + 'timezone') }} {{ saved.timezone }}</span>
       </div>
       <p v-if="saved?.last_error" class="text-xs text-red-600 dark:text-red-400">{{ saved.last_error }}</p>
      </div>
      <label class="inline-flex shrink-0 cursor-pointer items-center gap-2 select-none">
       <input v-model="form.enabled" data-testid="schedule-enabled" type="checkbox" class="peer sr-only" />
       <span class="relative inline-flex h-5 w-9 items-center rounded-full bg-gray-300 transition-colors peer-checked:bg-primary-500 peer-focus-visible:ring-2 peer-focus-visible:ring-primary-500 peer-focus-visible:ring-offset-2 dark:bg-dark-600 dark:peer-focus-visible:ring-offset-dark-800 after:absolute after:left-0.5 after:top-0.5 after:h-4 after:w-4 after:rounded-full after:bg-white after:shadow after:transition-transform peer-checked:after:translate-x-4" />
       <span class="text-xs font-medium text-gray-700 dark:text-gray-200">{{ t(key + 'enable') }}</span>
      </label>
     </div>
     <div
      v-if="saved?.auto_paused_by_intelligence"
      data-testid="schedule-auto-paused-banner"
      class="mt-2.5 rounded-lg border border-amber-300/70 bg-amber-50 px-3 py-2 text-xs text-amber-800 dark:border-amber-700/50 dark:bg-amber-900/20 dark:text-amber-200"
     >
      {{ t(key + 'autoPausedBanner', { correct: saved.consecutive_correct ?? 0, threshold: saved.resume_threshold || 4 }) }}
     </div>
    </div>

    <!-- 主配置网格 -->
    <div class="grid gap-3.5 sm:grid-cols-2">
     <label class="block text-sm">
      <span class="mb-1 block font-medium text-gray-700 dark:text-gray-200">{{ t(iq + 'question') }}</span>
      <select v-model="form.kind" data-testid="schedule-kind" class="input w-full">
       <option value="candy">{{ t(iq + 'candy') }}</option>
       <option value="custom">{{ t(iq + 'custom') }}</option>
      </select>
     </label>
     <div class="block text-sm">
      <span class="mb-1 block font-medium text-gray-700 dark:text-gray-200">{{ t(iq + 'model') }}</span>
      <Select
       v-model="form.model"
       :options="modelSelectOptions"
       searchable
       creatable
       :loading="modelsLoading"
       :placeholder="t(key + 'modelPlaceholder')"
       :aria-label="t(iq + 'model')"
       data-testid="schedule-model-select"
      />
     </div>
     <label class="block text-sm">
      <span class="mb-1 block font-medium text-gray-700 dark:text-gray-200">{{ t(iq + 'reasoning') }}</span>
      <select v-model="form.reasoning_effort" class="input w-full">
       <option value="">{{ t(iq + 'default') }}</option>
       <option v-for="level in ['none','minimal','low','medium','high','xhigh','max','ultra']" :key="level" :value="level">{{ level }}</option>
      </select>
     </label>
     <label class="block text-sm">
      <span class="mb-1 block font-medium text-gray-700 dark:text-gray-200">{{ t(key + 'period') }}</span>
      <select v-model="period" data-testid="schedule-period" class="input w-full">
       <option v-for="preset in presets" :key="preset.value" :value="preset.value">{{ t(key + preset.label) }}</option>
       <option value="custom">{{ t(key + 'customCron') }}</option>
      </select>
     </label>
     <label v-if="period === 'custom'" class="block text-sm">
      <span class="mb-1 block font-medium text-gray-700 dark:text-gray-200">{{ t(key + 'cron') }}</span>
      <input v-model="form.cron_expression" data-testid="schedule-cron" class="input w-full font-mono" placeholder="*/30 * * * *" maxlength="100" />
      <span class="mt-1 block text-xs text-gray-500">{{ t(key + 'cronHint') }}</span>
     </label>
     <label class="block text-sm">
      <span class="mb-1 block font-medium text-gray-700 dark:text-gray-200">{{ t(key + 'keep') }}</span>
      <input v-model.number="form.max_results" data-testid="schedule-keep" type="number" min="1" max="1000" class="input w-full" required />
      <span class="mt-1 block text-xs text-gray-500">{{ t(key + 'keepHint') }}</span>
     </label>
    </div>

    <label v-if="form.kind === 'custom'" class="block text-sm">
     <span class="mb-1 block font-medium text-gray-700 dark:text-gray-200">{{ t(iq + 'prompt') }}</span>
     <textarea v-model="form.prompt" class="input w-full" rows="3" maxlength="16000" required />
    </label>

    <!-- 自动熔断与恢复卡片 -->
    <div class="rounded-xl border border-gray-200/80 bg-gray-50/50 p-3.5 dark:border-dark-600 dark:bg-dark-800/40">
     <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="min-w-0 flex-1 space-y-1">
       <p class="text-sm font-medium text-gray-900 dark:text-white">{{ t(key + 'autoPauseTitle') }}</p>
       <p class="text-xs leading-relaxed text-gray-500 dark:text-gray-400">
        {{ form.kind === 'candy' ? t(key + 'autoPauseHint') : t(key + 'autoPauseCustomOnly') }}
       </p>
      </div>
      <label class="inline-flex shrink-0 cursor-pointer items-center gap-2 select-none" :class="{ 'cursor-not-allowed opacity-50': form.kind !== 'candy' }">
       <input
        v-model="form.auto_pause_enabled"
        data-testid="schedule-auto-pause-enabled"
        type="checkbox"
        class="peer sr-only"
        :disabled="form.kind !== 'candy'"
       />
       <span class="relative inline-flex h-5 w-9 items-center rounded-full bg-gray-300 transition-colors peer-checked:bg-amber-500 peer-focus-visible:ring-2 peer-focus-visible:ring-amber-500 peer-focus-visible:ring-offset-2 dark:bg-dark-600 dark:peer-focus-visible:ring-offset-dark-800 after:absolute after:left-0.5 after:top-0.5 after:h-4 after:w-4 after:rounded-full after:bg-white after:shadow after:transition-transform peer-checked:after:translate-x-4" />
      </label>
     </div>
     <div v-if="form.auto_pause_enabled && form.kind === 'candy'" class="mt-3 space-y-2.5 border-t border-gray-200/70 pt-3 dark:border-dark-600/70">
      <div class="grid gap-3 sm:grid-cols-2">
       <label class="block text-xs">
        <span class="mb-1 block font-medium text-gray-700 dark:text-gray-200">{{ t(key + 'pauseThreshold') }}</span>
        <div class="flex items-center gap-2">
         <input
          v-model.number="form.pause_threshold"
          data-testid="schedule-pause-threshold"
          type="number"
          min="1"
          max="20"
          class="input w-24 tabular-nums"
          required
         />
         <span class="text-gray-500 dark:text-gray-400">{{ t(key + 'timesToPause') }}</span>
        </div>
       </label>
       <label class="block text-xs">
        <span class="mb-1 block font-medium text-gray-700 dark:text-gray-200">{{ t(key + 'resumeThreshold') }}</span>
        <div class="flex items-center gap-2">
         <input
          v-model.number="form.resume_threshold"
          data-testid="schedule-resume-threshold"
          type="number"
          min="1"
          max="20"
          class="input w-24 tabular-nums"
          required
         />
         <span class="text-gray-500 dark:text-gray-400">{{ t(key + 'timesToResume') }}</span>
        </div>
       </label>
      </div>
      <div v-if="saved?.auto_pause_enabled" class="flex flex-wrap gap-x-4 gap-y-1 text-xs text-gray-500 dark:text-gray-400">
       <span>{{ t(key + 'streakStatus', { incorrect: saved.consecutive_incorrect ?? 0, pause: saved.pause_threshold || 4, correct: saved.consecutive_correct ?? 0, resume: saved.resume_threshold || 4 }) }}</span>
       <span v-if="saved.auto_paused_at">{{ t(key + 'lastAutoPaused') }} {{ date(saved.auto_paused_at) }}</span>
       <span v-if="saved.auto_resumed_at">{{ t(key + 'lastAutoResumed') }} {{ date(saved.auto_resumed_at) }}</span>
      </div>
     </div>
    </div>

    <p v-if="noticeMessage" role="status" class="text-sm text-emerald-600 dark:text-emerald-400">{{ noticeMessage }}</p>
   </template>
   <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>

   <!-- 底部操作栏 -->
   <div class="flex flex-wrap items-center justify-between gap-3 border-t border-gray-200/70 pt-3 dark:border-dark-600/70">
    <label class="inline-flex cursor-pointer items-center gap-2 text-sm text-gray-700 dark:text-gray-200" :class="{ 'cursor-not-allowed opacity-50': !form.enabled }">
     <input v-model="runNow" data-testid="schedule-run-now" type="checkbox" :disabled="!form.enabled || saving || loading" />
     <span>{{ t(key + 'runNowOnSave') }}</span>
    </label>
    <div class="flex flex-wrap items-center gap-2">
     <button type="button" class="btn btn-secondary" :disabled="saving || loading" @click="load">{{ t('common.refresh') }}</button>
     <button
      type="button"
      data-testid="schedule-run-once"
      class="btn btn-secondary"
      :disabled="!loaded || loading || saving || runningOnce || !form.model.trim() || (form.kind === 'custom' && !form.prompt.trim())"
      @click="runOnceNow"
     >
      {{ t(key + 'runOnceNow') }}
     </button>
     <button type="submit" data-testid="schedule-save" class="btn btn-primary" :disabled="!loaded || loading || saving">
      {{ saving ? t('common.saving') : t(form.enabled && runNow ? key + 'saveAndRun' : 'common.save') }}
     </button>
    </div>
   </div>
  </form>
 </BaseDialog>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import type { AccountListItem } from '@/types'
import { accountIntelligence, type AccountIntelligenceSchedule } from '@/api/admin/accountIntelligence'

const props = defineProps<{
 account: AccountListItem
 modelOptions?: { value: string; label: string }[]
 modelsLoading?: boolean
}>()
const emit = defineEmits<{ close: []; updated: [] }>()
const { t } = useI18n(), key = 'admin.accounts.intelligenceSchedule.', iq = 'admin.accounts.manualIntelligence.'
const defaultCron = '*/30 * * * *'
const presets = [
 { value: '* * * * *', label: 'every1' },
 { value: '*/5 * * * *', label: 'every5' },
 { value: '*/10 * * * *', label: 'every10' },
 { value: '*/15 * * * *', label: 'every15' },
 { value: defaultCron, label: 'every30' },
 { value: '0 * * * *', label: 'hourly' },
 { value: '0 */6 * * *', label: 'every6h' },
 { value: '0 0 * * *', label: 'daily' },
]

const period = ref(defaultCron)
const loading = ref(false), loaded = ref(false), saving = ref(false), runningOnce = ref(false)
const error = ref(''), noticeMessage = ref('')
const runNow = ref(false)
const now = ref(Date.now())
const saved = ref<AccountIntelligenceSchedule | null>(null)
const form = reactive<AccountIntelligenceSchedule>({
 account_id: props.account.id,
 revision: 0,
 enabled: false,
 kind: 'candy',
 model: '',
 reasoning_effort: '',
 prompt: '',
 cron_expression: defaultCron,
 max_results: 100,
 timezone: '',
 next_run_at: null,
 last_attempt_at: null,
 last_error: '',
 auto_pause_enabled: false,
 pause_threshold: 4,
 resume_threshold: 4,
})

const fallbackModel = computed(() => (props.account.platform === 'anthropic' ? 'claude-sonnet-4-6' : 'gpt-6-astra'))
const models = computed(() => {
 const options = props.modelOptions?.length
  ? props.modelOptions
  : Object.keys(props.account.credentials?.model_mapping || {}).filter(v => !v.includes('*')).map(value => ({ value, label: value }))
 return options.filter(v => !/image|video|audio|tts|whisper/i.test(v.value))
})
const modelSelectOptions = computed(() => {
 const list = [...models.value]
 const cur = form.model.trim()
 if (cur && !list.some(item => item.value === cur)) {
  list.unshift({ value: cur, label: cur })
 }
 if (!list.length) {
  list.push({ value: fallbackModel.value, label: fallbackModel.value })
 }
 return list
})

watch(() => props.modelOptions, (next) => {
 if (!loaded.value) return
 if (!saved.value?.model && !form.model.trim() && next?.length) {
  const first = models.value[0]?.value
  if (first) form.model = first
 }
})

watch(() => form.enabled, (enabled, prev) => {
 if (enabled && !prev) {
  runNow.value = true
 } else if (!enabled) {
  runNow.value = false
 }
})

watch(() => form.kind, (kind) => {
 if (kind !== 'candy') {
  form.auto_pause_enabled = false
 }
})

let alive = true
let ticker: ReturnType<typeof setInterval> | undefined

const formatCountdown = (ms: number): string => {
 const totalSec = Math.max(0, Math.ceil(ms / 1000))
 const hours = Math.floor(totalSec / 3600)
 const mins = Math.floor((totalSec % 3600) / 60)
 const secs = totalSec % 60
 const pad = (n: number) => String(n).padStart(2, '0')
 if (hours > 0) return `${hours}:${pad(mins)}:${pad(secs)}`
 return `${pad(mins)}:${pad(secs)}`
}

const nextCountdownText = computed(() => {
 if (!saved.value?.enabled || !saved.value.next_run_at) return ''
 const target = Date.parse(saved.value.next_run_at)
 if (Number.isNaN(target)) return ''
 const diff = target - now.value
 if (diff <= 0) return t(key + 'dueNow')
 return t(key + 'countdownIn', { countdown: formatCountdown(diff) })
})

const date = (value: string) => new Date(value).toLocaleString()
const message = (e: any) => e.response?.data?.message || t(key + 'failed')

function applySchedule(result: AccountIntelligenceSchedule) {
 saved.value = { ...result }
 Object.assign(form, {
  ...result,
  pause_threshold: result.pause_threshold || 4,
  resume_threshold: result.resume_threshold || 4,
  auto_pause_enabled: Boolean(result.auto_pause_enabled),
 })
 if (!form.model) form.model = models.value[0]?.value || fallbackModel.value
 period.value = presets.some(preset => preset.value === result.cron_expression) ? result.cron_expression : 'custom'
}

async function load() {
 if (loading.value || saving.value) return
 loading.value = true; error.value = ''; noticeMessage.value = ''; loaded.value = false
 try {
  const result = await accountIntelligence.schedule(props.account.id)
  if (!alive) return
  applySchedule(result)
  runNow.value = false
  loaded.value = true
 } catch (e) { if (alive) error.value = message(e) }
 finally { if (alive) loading.value = false }
}

async function save() {
 if (!loaded.value || loading.value || saving.value) return
 error.value = ''; noticeMessage.value = ''
 const cron = (period.value === 'custom' ? form.cron_expression : period.value).trim()
 if (cron.split(/\s+/).length !== 5 || !/^[\d\s*,/\-]+$/.test(cron)) { error.value = t(key + 'invalidCron'); return }
 if (!form.model.trim() || (form.kind === 'custom' && !form.prompt.trim())) { error.value = t(key + 'required'); return }
 if (!Number.isInteger(form.max_results) || form.max_results < 1 || form.max_results > 1000) { error.value = t(key + 'invalidKeep'); return }
 const pauseTh = Number(form.pause_threshold ?? 4)
 const resumeTh = Number(form.resume_threshold ?? 4)
 if (form.auto_pause_enabled && (!Number.isInteger(pauseTh) || pauseTh < 1 || pauseTh > 20 || !Number.isInteger(resumeTh) || resumeTh < 1 || resumeTh > 20)) {
  error.value = t(key + 'invalidThreshold'); return
 }
 const shouldRunNow = Boolean(form.enabled && runNow.value)
 saving.value = true
 try {
  const payload = {
   ...form,
   model: form.model.trim(),
   cron_expression: cron,
   pause_threshold: pauseTh,
   resume_threshold: resumeTh,
   ...(shouldRunNow ? { run_now: true } : {}),
  }
  const result = await accountIntelligence.saveSchedule(props.account.id, payload)
  if (!alive) return
  applySchedule(result)
  runNow.value = false
  noticeMessage.value = t(key + (shouldRunNow ? 'savedAndTriggered' : 'saved'))
  emit('updated')
 } catch (e) { if (alive) error.value = message(e) }
 finally { if (alive) saving.value = false }
}

async function runOnceNow() {
 if (!loaded.value || loading.value || saving.value || runningOnce.value) return
 if (!form.model.trim() || (form.kind === 'custom' && !form.prompt.trim())) { error.value = t(key + 'required'); return }
 runningOnce.value = true; error.value = ''; noticeMessage.value = ''
 try {
  await accountIntelligence.start(props.account.id, {
   request_id: crypto.randomUUID(),
   kind: form.kind,
   model: form.model.trim(),
   reasoning_effort: form.reasoning_effort,
   prompt: form.prompt,
  })
  if (!alive) return
  noticeMessage.value = t(key + 'runOnceTriggered')
  emit('updated')
 } catch (e) { if (alive) error.value = message(e) }
 finally { if (alive) runningOnce.value = false }
}

onMounted(() => {
 load()
 ticker = setInterval(() => { now.value = Date.now() }, 1000)
})
onBeforeUnmount(() => {
 alive = false
 if (ticker) clearInterval(ticker)
})
</script>
