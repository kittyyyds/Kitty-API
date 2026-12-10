<template>
  <section class="space-y-4" data-testid="group-anti-distillation-panel">
    <div class="card p-4 sm:p-6">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
              {{ t('admin.riskDistill.center.behaviorPanel.title') }}
            </h2>
            <NewFeatureBadge
              v-if="adminId != null"
              :notice-id="NEW_FEATURE_NOTICES.groupNonStreamAntiDistillation"
              :user-id="adminId"
            />
          </div>
          <p class="text-sm text-gray-500 dark:text-gray-400">
            {{ t('admin.riskDistill.center.behaviorPanel.subtitle') }}
          </p>
        </div>
        <button
          type="button"
          class="btn btn-secondary btn-sm shrink-0"
          :disabled="loading"
          @click="load"
        >
          {{ loading ? t('common.loading') : t('admin.riskDistill.center.behaviorPanel.refresh') }}
        </button>
      </div>

      <div class="mt-4 space-y-2 rounded-lg border border-amber-200/80 bg-amber-50/70 p-3 text-xs text-amber-900 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-200">
        <p>{{ t('admin.groups.antiDistillation.rule') }}</p>
        <p class="font-medium">{{ t('admin.groups.antiDistillation.signalHint') }}</p>
        <p class="text-amber-800/90 dark:text-amber-300/90">{{ t('admin.groups.antiDistillation.scopeHint') }}</p>
      </div>

      <div class="mt-4 flex flex-wrap items-center justify-between gap-3">
        <input
          v-model="search"
          type="search"
          class="input w-full max-w-xs"
          :placeholder="t('admin.riskDistill.center.behaviorPanel.searchPlaceholder')"
        />
        <div class="flex flex-wrap items-center gap-3 text-xs text-gray-600 dark:text-gray-400">
          <span>{{ t('admin.riskDistill.center.behaviorPanel.totalGroups', { count: rows.length }) }}</span>
          <span class="rounded-full bg-emerald-100 px-2.5 py-0.5 font-medium text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300">
            {{ t('admin.riskDistill.center.behaviorPanel.enabledGroups', { count: enabledCount }) }}
          </span>
        </div>
      </div>

      <p v-if="loadError" class="mt-4 text-sm text-red-600 dark:text-red-400" role="alert">
        {{ t('admin.riskDistill.center.behaviorPanel.loadFailed') }}
      </p>

      <div v-else-if="loading && rows.length === 0" class="py-10 text-center text-sm text-gray-500">
        {{ t('common.loading') }}
      </div>

      <div v-else-if="filteredRows.length === 0" class="py-10 text-center text-sm text-gray-500 dark:text-gray-400">
        {{ t('admin.riskDistill.center.behaviorPanel.empty') }}
      </div>

      <div v-else class="mt-4 overflow-x-auto">
        <table class="w-full min-w-[640px] border-collapse text-left text-sm">
          <thead>
            <tr class="border-b border-gray-200 text-xs uppercase text-gray-500 dark:border-dark-700 dark:text-gray-400">
              <th class="py-2.5 pr-4 font-medium">{{ t('admin.riskDistill.center.behaviorPanel.groupColumn') }}</th>
              <th class="py-2.5 pr-4 font-medium">{{ t('admin.riskDistill.center.behaviorPanel.platformColumn') }}</th>
              <th class="py-2.5 pr-4 font-medium">{{ t('admin.riskDistill.center.behaviorPanel.statusColumn') }}</th>
              <th class="py-2.5 pr-4 font-medium">{{ t('admin.riskDistill.center.behaviorPanel.pauseColumn') }}</th>
              <th class="py-2.5 text-right font-medium">{{ t('admin.riskDistill.center.behaviorPanel.actionColumn') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
            <tr v-for="row in filteredRows" :key="row.id" :data-testid="`behavior-group-row-${row.id}`">
              <td class="py-3 pr-4">
                <div class="font-medium text-gray-900 dark:text-gray-100">{{ row.name }}</div>
                <div class="text-xs text-gray-400">#{{ row.id }}</div>
              </td>
              <td class="py-3 pr-4">
                <span class="inline-flex items-center rounded-md bg-gray-100 px-2 py-0.5 text-xs font-medium uppercase text-gray-700 dark:bg-dark-800 dark:text-gray-300">
                  {{ row.platform }}
                </span>
              </td>
              <td class="py-3 pr-4">
                <div class="flex items-center gap-2">
                  <Toggle
                    v-model="row.draftEnabled"
                    :disabled="row.saving"
                    :aria-label="`${row.name} ${t('admin.riskDistill.center.behaviorPanel.statusColumn')}`"
                  />
                  <span
                    class="text-xs font-medium"
                    :class="row.draftEnabled ? 'text-emerald-600 dark:text-emerald-400' : 'text-gray-400'"
                  >
                    {{ row.draftEnabled ? t('admin.riskDistill.center.behaviorPanel.enabledBadge') : t('admin.riskDistill.center.behaviorPanel.disabledBadge') }}
                  </span>
                </div>
              </td>
              <td class="py-3 pr-4">
                <div class="flex items-center gap-2">
                  <input
                    v-model="row.draftMinutes"
                    type="text"
                    inputmode="numeric"
                    class="input w-28 py-1 text-sm"
                    :disabled="row.saving || !row.draftEnabled"
                    :aria-invalid="row.draftEnabled && !isValidMinutes(row.draftMinutes)"
                    @keydown.enter.prevent="saveRow(row)"
                  />
                  <span v-if="row.draftEnabled && !isValidMinutes(row.draftMinutes)" class="text-xs text-red-600 dark:text-red-400">
                    1–1440
                  </span>
                </div>
              </td>
              <td class="py-3 text-right">
                <button
                  type="button"
                  class="btn btn-sm"
                  :class="isDirty(row) ? 'btn-primary' : 'btn-secondary'"
                  :disabled="row.saving || (row.draftEnabled && !isValidMinutes(row.draftMinutes))"
                  @click="saveRow(row)"
                >
                  {{ row.saving ? t('admin.riskDistill.center.behaviorPanel.saving') : t('admin.riskDistill.center.behaviorPanel.save') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { groupsAPI, type GroupAntiDistillationItem } from '@/api/admin/groups'
import Toggle from '@/components/common/Toggle.vue'
import NewFeatureBadge from '@/components/common/NewFeatureBadge.vue'
import { NEW_FEATURE_NOTICES } from '@/constants/newFeatureNotices'
import { useAppStore } from '@/stores/app'

withDefaults(defineProps<{ adminId?: number | null }>(), { adminId: null })

interface EditableGroupRow extends GroupAntiDistillationItem {
  draftEnabled: boolean
  draftMinutes: string
  saving: boolean
}

const { t } = useI18n()
const appStore = useAppStore()
const loading = ref(false)
const loadError = ref(false)
const search = ref('')
const rows = ref<EditableGroupRow[]>([])

const enabledCount = computed(() => rows.value.filter(r => r.enabled).length)
const filteredRows = computed(() => {
  const q = search.value.trim().toLowerCase()
  if (!q) return rows.value
  return rows.value.filter(
    r =>
      r.name.toLowerCase().includes(q) ||
      r.platform.toLowerCase().includes(q) ||
      String(r.id).includes(q)
  )
})

function isValidMinutes(raw: string): boolean {
  return /^\d+$/.test(raw) && Number(raw) >= 1 && Number(raw) <= 1440
}

function isDirty(row: EditableGroupRow): boolean {
  return row.draftEnabled !== row.enabled || Number(row.draftMinutes) !== row.pause_minutes
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = false
  try {
    const items = await groupsAPI.listAntiDistillation()
    rows.value = items.map(item => ({
      ...item,
      draftEnabled: item.enabled,
      draftMinutes: String(item.pause_minutes || 5),
      saving: false,
    }))
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

async function saveRow(row: EditableGroupRow): Promise<void> {
  if (row.saving) return
  if (row.draftEnabled && !isValidMinutes(row.draftMinutes)) return
  row.saving = true
  try {
    const saved = await groupsAPI.saveAntiDistillation(row.id, {
      enabled: row.draftEnabled,
      pause_minutes: isValidMinutes(row.draftMinutes) ? Number(row.draftMinutes) : 5,
    })
    row.enabled = saved.enabled
    row.pause_minutes = saved.pause_minutes
    row.draftEnabled = saved.enabled
    row.draftMinutes = String(saved.pause_minutes)
    appStore.showSuccess(t('admin.riskDistill.center.behaviorPanel.saved', { name: row.name }))
  } catch {
    appStore.showError(t('admin.riskDistill.center.behaviorPanel.saveFailed'))
  } finally {
    row.saving = false
  }
}

onMounted(() => {
  void load()
})
</script>
