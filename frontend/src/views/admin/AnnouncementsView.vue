<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="space-y-4">
          <!-- Stats summary strip -->
          <div class="grid grid-cols-2 gap-3 sm:grid-cols-4" data-testid="announcement-stats">
            <div class="card px-4 py-3">
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.announcements.stats.total') }}</p>
              <p class="mt-1 text-xl font-bold tabular-nums text-gray-900 dark:text-white">{{ stats.total }}</p>
            </div>
            <div class="card px-4 py-3">
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.announcements.stats.active') }}</p>
              <p class="mt-1 text-xl font-bold tabular-nums text-emerald-600 dark:text-emerald-400">{{ stats.active }}</p>
            </div>
            <div class="card px-4 py-3">
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.announcements.stats.globalPinned') }}</p>
              <p class="mt-1 text-xl font-bold tabular-nums text-primary-600 dark:text-primary-400">{{ stats.global_pinned }}</p>
            </div>
            <div class="card px-4 py-3">
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.announcements.stats.categoryPinned') }}</p>
              <p class="mt-1 text-xl font-bold tabular-nums text-amber-600 dark:text-amber-400">{{ stats.category_pinned }}</p>
            </div>
          </div>

          <!-- Category pills + Search + Status + Actions -->
          <div class="flex flex-wrap items-center gap-3">
            <div class="segment-group shrink-0" role="tablist" :aria-label="t('admin.announcements.filterLabel')">
              <button
                v-for="cat in categoryFilterOptions"
                :key="cat.value || 'all'"
                type="button"
                role="tab"
                class="rounded-full px-3 py-1 text-xs font-medium transition-colors"
                :class="filters.category === cat.value ? 'segment-active' : 'segment-idle'"
                :aria-selected="filters.category === cat.value"
                :data-testid="`category-filter-${cat.value || 'all'}`"
                @click="selectCategoryFilter(cat.value)"
              >
                {{ cat.label }}
              </button>
            </div>

            <!-- Search + Status -->
            <div class="flex-1 min-w-48 sm:max-w-64">
              <input
                v-model="searchQuery"
                type="text"
                :placeholder="t('admin.announcements.searchAnnouncements')"
                class="input"
                @input="handleSearch"
              />
            </div>
            <Select
              v-model="filters.status"
              :options="statusFilterOptions"
              class="w-36"
              @change="handleStatusChange"
            />

            <!-- Action buttons -->
            <div class="flex flex-1 flex-wrap items-center justify-end gap-2">
              <button
                @click="refreshAnnouncements"
                :disabled="loading"
                class="btn btn-secondary"
                :title="t('common.refresh')"
              >
                <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
              </button>
              <button @click="openCreateDialog" class="btn btn-primary">
                <Icon name="plus" size="md" class="mr-1" />
                {{ t('admin.announcements.createAnnouncement') }}
              </button>
            </div>
          </div>
        </div>
      </template>

      <template #table>
        <DataTable
          :columns="columns"
          :data="announcements"
          :loading="loading"
          :server-side-sort="true"
          default-sort-key="created_at"
          default-sort-order="desc"
          @sort="handleSort"
        >
          <template #cell-title="{ value, row }">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="truncate font-medium text-gray-900 dark:text-white">{{ value }}</span>
                <span v-if="row.is_pinned" class="badge badge-primary text-[11px]">
                  {{ t('admin.announcements.pinnedGlobal') }}
                </span>
                <span v-if="row.is_category_pinned" class="badge badge-warning text-[11px]">
                  {{ t('admin.announcements.pinnedCategory') }}
                </span>
              </div>
              <div class="mt-1 flex flex-wrap items-center gap-2 text-xs text-gray-500 dark:text-dark-400">
                <span>#{{ row.id }}</span>
                <span class="text-gray-300 dark:text-dark-700">·</span>
                <span>{{ formatDateTime(row.created_at) }}</span>
                <template v-if="row.updated_at">
                  <span class="text-gray-300 dark:text-dark-700">·</span>
                  <span>{{ t('admin.announcements.updatedAt', { time: formatRelativeTime(row.updated_at) }) }}</span>
                </template>
              </div>
            </div>
          </template>

          <template #cell-category="{ value }">
            <span class="badge" :class="categoryBadgeClass(value)">
              {{ categoryLabel(value) }}
            </span>
          </template>

          <template #cell-status="{ value }">
            <span
              :class="[
                'badge',
                value === 'active'
                  ? 'badge-success'
                  : value === 'draft'
                    ? 'badge-gray'
                    : 'badge-warning'
              ]"
            >
              {{ statusLabel(value) }}
            </span>
          </template>

          <template #cell-notify_mode="{ row }">
            <span
              :class="[
                'badge',
                row.notify_mode === 'popup'
                  ? 'badge-warning'
                  : 'badge-gray'
              ]"
            >
              {{ row.notify_mode === 'popup' ? t('admin.announcements.notifyModeLabels.popup') : t('admin.announcements.notifyModeLabels.silent') }}
            </span>
          </template>

          <template #cell-read_count="{ row }">
            <button
              type="button"
              class="text-sm font-medium tabular-nums text-primary-600 hover:underline dark:text-primary-400"
              @click="openReadStatus(row)"
            >
              {{ t('admin.announcements.readCountShort', { count: row.read_count ?? 0 }) }}
            </button>
          </template>

          <template #cell-targeting="{ row }">
            <span class="text-sm text-gray-600 dark:text-gray-300">
              {{ targetingSummary(row.targeting) }}
            </span>
          </template>

          <template #cell-timeRange="{ row }">
            <div class="text-sm text-gray-600 dark:text-gray-300">
              <div>
                <span class="font-medium">{{ t('admin.announcements.form.startsAt') }}:</span>
                <span class="ml-1">{{ row.starts_at ? formatDateTime(row.starts_at) : t('admin.announcements.timeImmediate') }}</span>
              </div>
              <div class="mt-0.5">
                <span class="font-medium">{{ t('admin.announcements.form.endsAt') }}:</span>
                <span class="ml-1">{{ row.ends_at ? formatDateTime(row.ends_at) : t('admin.announcements.timeNever') }}</span>
              </div>
            </div>
          </template>

          <template #cell-created_at="{ value }">
            <span class="text-sm text-gray-500 dark:text-dark-400">{{ formatDateTime(value) }}</span>
          </template>

          <template #cell-actions="{ row }">
            <div class="flex flex-wrap items-center gap-1">
              <button
                type="button"
                @click="handleTogglePin(row)"
                :disabled="pinningId === row.id"
                class="rounded-lg px-2 py-1 text-xs font-medium transition-colors"
                :class="row.is_pinned ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300' : 'text-gray-500 hover:bg-gray-100 dark:hover:bg-dark-600'"
                :title="row.is_pinned ? t('admin.announcements.unpinGlobal') : t('admin.announcements.pinGlobal')"
              >
                {{ row.is_pinned ? t('admin.announcements.unpinGlobal') : t('admin.announcements.pinGlobal') }}
              </button>
              <button
                type="button"
                @click="handleToggleCategoryPin(row)"
                :disabled="pinningId === row.id"
                class="rounded-lg px-2 py-1 text-xs font-medium transition-colors"
                :class="row.is_category_pinned ? 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300' : 'text-gray-500 hover:bg-gray-100 dark:hover:bg-dark-600'"
                :title="row.is_category_pinned ? t('admin.announcements.unpinCategory') : t('admin.announcements.pinCategory')"
              >
                {{ row.is_category_pinned ? t('admin.announcements.unpinCategory') : t('admin.announcements.pinCategory') }}
              </button>
              <button
                @click="openPreview(row)"
                class="flex flex-col items-center gap-0.5 rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-blue-50 hover:text-blue-600 dark:hover:bg-blue-900/20 dark:hover:text-blue-400"
                :title="t('admin.announcements.preview')"
              >
                <Icon name="eye" size="sm" />
              </button>
              <button
                @click="openReadStatus(row)"
                class="flex flex-col items-center gap-0.5 rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-blue-50 hover:text-blue-600 dark:hover:bg-blue-900/20 dark:hover:text-blue-400"
                :title="t('admin.announcements.readStatus')"
              >
                <Icon name="chartBar" size="sm" />
              </button>
              <button
                @click="openEditDialog(row)"
                class="flex flex-col items-center gap-0.5 rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-600 dark:hover:text-gray-300"
                :title="t('common.edit')"
              >
                <Icon name="edit" size="sm" />
              </button>
              <button
                @click="handleDelete(row)"
                class="flex flex-col items-center gap-0.5 rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-900/20 dark:hover:text-red-400"
                :title="t('common.delete')"
              >
                <Icon name="trash" size="sm" />
              </button>
            </div>
          </template>

          <template #empty>
            <EmptyState
              :title="hasActiveFilters ? t('admin.announcements.noResults') : t('empty.noData')"
              :description="hasActiveFilters ? t('admin.announcements.noResultsHint') : t('admin.announcements.createFirstAnnouncement')"
              :action-text="hasActiveFilters ? undefined : t('admin.announcements.createAnnouncement')"
              @action="openCreateDialog"
            />
          </template>
        </DataTable>
      </template>

      <template #pagination>
        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
      </template>
    </TablePageLayout>

    <!-- Create/Edit Dialog -->
    <BaseDialog
      :show="showEditDialog"
      :title="isEditing ? t('admin.announcements.editAnnouncement') : t('admin.announcements.createAnnouncement')"
      width="wide"
      @close="closeEdit"
    >
      <form id="announcement-form" @submit.prevent="handleSave" class="space-y-4">
        <div>
          <label class="input-label">{{ t('admin.announcements.form.title') }}</label>
          <input
            v-model="form.title"
            type="text"
            class="input"
            :placeholder="t('admin.announcements.form.titlePlaceholder')"
            required
          />
        </div>

        <div>
          <label class="input-label">{{ t('admin.announcements.form.category') }}</label>
          <div class="grid grid-cols-1 gap-2 sm:grid-cols-3">
            <button
              v-for="cat in categoryChoices"
              :key="cat"
              type="button"
              class="rounded-xl border px-3 py-2.5 text-left transition-colors"
              :class="form.category === cat
                ? 'border-primary-500 bg-primary-50/70 text-gray-900 dark:bg-primary-900/20 dark:text-white'
                : 'border-gray-200 hover:bg-gray-50 dark:border-dark-700 dark:hover:bg-dark-800/60'"
              :aria-pressed="form.category === cat"
              @click="form.category = cat"
            >
              <p class="text-sm font-medium">{{ t(`admin.announcements.categories.${cat}`) }}</p>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t(`admin.announcements.categoryHints.${cat}`) }}</p>
            </button>
          </div>
          <p class="input-hint">{{ t('admin.announcements.form.categoryHint') }}</p>
        </div>

        <div>
          <div class="mb-1.5 flex flex-wrap items-center justify-between gap-2">
            <label class="input-label mb-0">{{ t('admin.announcements.form.content') }}</label>
            <div class="flex items-center gap-2">
              <span class="text-xs tabular-nums text-gray-400">{{ t('admin.announcements.form.charCount', { count: form.content.length }) }}</span>
              <div class="segment-group" role="tablist">
                <button
                  type="button"
                  role="tab"
                  class="rounded-full px-2.5 py-0.5 text-xs font-medium transition-colors"
                  :class="editorMode === 'write' ? 'segment-active' : 'segment-idle'"
                  :aria-selected="editorMode === 'write'"
                  @click="editorMode = 'write'"
                >
                  {{ t('admin.announcements.form.write') }}
                </button>
                <button
                  type="button"
                  role="tab"
                  class="rounded-full px-2.5 py-0.5 text-xs font-medium transition-colors"
                  :class="editorMode === 'preview' ? 'segment-active' : 'segment-idle'"
                  :aria-selected="editorMode === 'preview'"
                  @click="editorMode = 'preview'"
                >
                  {{ t('admin.announcements.form.preview') }}
                </button>
              </div>
            </div>
          </div>

          <template v-if="editorMode === 'write'">
            <div class="mb-2 flex flex-wrap items-center gap-1 rounded-lg border border-gray-200 bg-gray-50 p-1.5 dark:border-dark-700 dark:bg-dark-800/60" data-testid="markdown-toolbar">
              <button
                v-for="tool in markdownTools"
                :key="tool.key"
                type="button"
                class="rounded px-2 py-1 text-xs font-medium text-gray-600 transition-colors hover:bg-white hover:text-gray-900 dark:text-gray-300 dark:hover:bg-dark-700 dark:hover:text-white"
                :title="t(`admin.announcements.form.${tool.key}`)"
                @click="applyMarkdownTool(tool.key)"
              >
                {{ t(`admin.announcements.form.${tool.key}`) }}
              </button>
            </div>
            <textarea
              ref="contentTextareaRef"
              v-model="form.content"
              rows="8"
              class="input font-mono text-sm"
              :placeholder="t('admin.announcements.form.contentPlaceholder')"
              required
            ></textarea>
            <p class="input-hint">{{ t('admin.announcements.form.markdownTools') }}</p>
          </template>
          <div
            v-else
            class="min-h-40 rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-900/40"
            data-testid="markdown-editor-preview"
          >
            <AnnouncementContent
              v-if="form.content.trim()"
              :announcement="{
                content: form.content,
                created_at: editingAnnouncement?.created_at || new Date().toISOString(),
                category: form.category,
                is_pinned: form.is_pinned,
                is_category_pinned: form.is_category_pinned
              }"
            />
            <p v-else class="py-10 text-center text-sm text-gray-400">{{ t('admin.announcements.form.previewEmpty') }}</p>
          </div>
        </div>

        <div class="rounded-xl border border-gray-200 p-3 dark:border-dark-700">
          <p class="text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.announcements.form.pins') }}</p>
          <div class="mt-2 grid grid-cols-1 gap-3 sm:grid-cols-2">
            <label class="flex cursor-pointer items-start gap-2.5 rounded-lg p-2 hover:bg-gray-50 dark:hover:bg-dark-800/50">
              <input v-model="form.is_pinned" type="checkbox" class="mt-0.5 rounded border-gray-300" />
              <span>
                <span class="block text-sm font-medium text-gray-800 dark:text-gray-200">{{ t('admin.announcements.pinGlobal') }}</span>
                <span class="block text-xs text-gray-500 dark:text-gray-400">{{ t('admin.announcements.pinGlobalHint') }}</span>
              </span>
            </label>
            <label class="flex cursor-pointer items-start gap-2.5 rounded-lg p-2 hover:bg-gray-50 dark:hover:bg-dark-800/50">
              <input v-model="form.is_category_pinned" type="checkbox" class="mt-0.5 rounded border-gray-300" />
              <span>
                <span class="block text-sm font-medium text-gray-800 dark:text-gray-200">{{ t('admin.announcements.pinCategory') }}</span>
                <span class="block text-xs text-gray-500 dark:text-gray-400">{{ t('admin.announcements.pinCategoryHint') }}</span>
              </span>
            </label>
          </div>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.announcements.pinScopeHint') }}</p>
        </div>

        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div>
            <label class="input-label">{{ t('admin.announcements.form.status') }}</label>
            <Select v-model="form.status" :options="statusOptions" />
          </div>
          <div>
            <label class="input-label">{{ t('admin.announcements.form.notifyMode') }}</label>
            <Select v-model="form.notify_mode" :options="notifyModeOptions" />
            <p class="input-hint">{{ t('admin.announcements.form.notifyModeHint') }}</p>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div>
            <label class="input-label">{{ t('admin.announcements.form.startsAt') }}</label>
            <input v-model="form.starts_at_str" type="datetime-local" max="9999-12-31T23:59" class="input" />
            <p class="input-hint">{{ t('admin.announcements.form.startsAtHint') }}</p>
          </div>
          <div>
            <label class="input-label">{{ t('admin.announcements.form.endsAt') }}</label>
            <input v-model="form.ends_at_str" type="datetime-local" max="9999-12-31T23:59" class="input" />
            <p class="input-hint">{{ t('admin.announcements.form.endsAtHint') }}</p>
          </div>
        </div>

        <AnnouncementTargetingEditor
          v-model="form.targeting"
          :groups="subscriptionGroups"
        />
      </form>

      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" @click="closeEdit" class="btn btn-secondary">
            {{ t('common.cancel') }}
          </button>
          <button type="submit" form="announcement-form" :disabled="saving" class="btn btn-primary">
            {{ saving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Delete Confirmation -->
    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('admin.announcements.deleteAnnouncement')"
      :message="deleteConfirmMessage"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDelete"
      @cancel="showDeleteDialog = false"
    />

    <!-- Read Status Dialog -->
    <AnnouncementReadStatusDialog
      :show="showReadStatusDialog"
      :announcement-id="readStatusAnnouncementId"
      @close="showReadStatusDialog = false"
    />

    <AnnouncementPopup
      :announcement="previewAnnouncement"
      preview
      @close="previewAnnouncement = null"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { adminAPI } from '@/api/admin'
import { formatDateTime, formatDateTimeLocalInput, formatRelativeTime, parseDateTimeLocalInput } from '@/utils/format'
import type { AdminGroup, Announcement, AnnouncementCategory, AnnouncementStats, AnnouncementTargeting } from '@/types'
import type { Column } from '@/components/common/types'

import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'

import AnnouncementTargetingEditor from '@/components/admin/announcements/AnnouncementTargetingEditor.vue'
import AnnouncementReadStatusDialog from '@/components/admin/announcements/AnnouncementReadStatusDialog.vue'
import AnnouncementPopup from '@/components/common/AnnouncementPopup.vue'
import AnnouncementContent from '@/components/common/AnnouncementContent.vue'
import { hasEmptyUserCondition, onlyTargetsSpecificUsers, targetingUserIds } from '@/utils/announcementTargeting'

const { t } = useI18n()
const appStore = useAppStore()

const announcements = ref<Announcement[]>([])
const loading = ref(false)
const pinningId = ref<number | null>(null)
const stats = ref<AnnouncementStats>({
  total: 0,
  active: 0,
  global_pinned: 0,
  category_pinned: 0
})

const filters = reactive({
  status: '',
  category: ''
})
const searchQuery = ref('')

const hasActiveFilters = computed(() =>
  Boolean(filters.status || filters.category || searchQuery.value.trim())
)

const categoryChoices: AnnouncementCategory[] = ['system', 'pricing', 'model']

const categoryFilterOptions = computed(() => [
  { value: '', label: t('admin.announcements.categories.all') },
  { value: 'system', label: t('admin.announcements.categories.system') },
  { value: 'pricing', label: t('admin.announcements.categories.pricing') },
  { value: 'model', label: t('admin.announcements.categories.model') }
])

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})

const sortState = reactive({
  sort_by: 'created_at',
  sort_order: 'desc' as 'asc' | 'desc'
})

const statusFilterOptions = computed(() => [
  { value: '', label: t('admin.announcements.allStatus') },
  { value: 'draft', label: t('admin.announcements.statusLabels.draft') },
  { value: 'active', label: t('admin.announcements.statusLabels.active') },
  { value: 'archived', label: t('admin.announcements.statusLabels.archived') }
])

const statusOptions = computed(() => [
  { value: 'draft', label: t('admin.announcements.statusLabels.draft') },
  { value: 'active', label: t('admin.announcements.statusLabels.active') },
  { value: 'archived', label: t('admin.announcements.statusLabels.archived') }
])

const notifyModeOptions = computed(() => [
  { value: 'silent', label: t('admin.announcements.notifyModeLabels.silent') },
  { value: 'popup', label: t('admin.announcements.notifyModeLabels.popup') }
])

const columns = computed<Column[]>(() => [
  { key: 'title', label: t('admin.announcements.columns.title'), sortable: true },
  { key: 'category', label: t('admin.announcements.columns.category'), sortable: true },
  { key: 'status', label: t('admin.announcements.columns.status'), sortable: true },
  { key: 'notify_mode', label: t('admin.announcements.columns.notifyMode'), sortable: true },
  { key: 'read_count', label: t('admin.announcements.columns.readCount') },
  { key: 'targeting', label: t('admin.announcements.columns.targeting') },
  { key: 'timeRange', label: t('admin.announcements.columns.timeRange') },
  { key: 'created_at', label: t('admin.announcements.columns.createdAt'), sortable: true },
  { key: 'actions', label: t('admin.announcements.columns.actions') }
])

const categoryLabel = (category?: string) => {
  if (category === 'pricing') return t('admin.announcements.categories.pricing')
  if (category === 'model') return t('admin.announcements.categories.model')
  return t('admin.announcements.categories.system')
}

const categoryBadgeClass = (category?: string) => {
  if (category === 'pricing') return 'badge-warning'
  if (category === 'model') return 'badge-success'
  return 'badge-gray'
}

const statusLabel = (status: string) => {
  if (status === 'draft') return t('admin.announcements.statusLabels.draft')
  if (status === 'active') return t('admin.announcements.statusLabels.active')
  if (status === 'archived') return t('admin.announcements.statusLabels.archived')
  return status
}

const targetingSummary = (targeting: AnnouncementTargeting) => {
  const anyOf = targeting?.any_of ?? []
  if (!anyOf || anyOf.length === 0) return t('admin.announcements.targetingSummaryAll')
  if (onlyTargetsSpecificUsers(targeting)) {
    return t('admin.announcements.targetingSummaryUsers', { count: targetingUserIds(targeting).length })
  }
  return t('admin.announcements.targetingSummaryCustom', { groups: anyOf.length })
}

// ===== CRUD / list =====
let currentController: AbortController | null = null

async function loadAnnouncements() {
  currentController?.abort()
  const requestController = new AbortController()
  currentController = requestController
  const { signal } = requestController

  try {
    loading.value = true
    const res = await adminAPI.announcements.list(pagination.page, pagination.page_size, {
      status: filters.status || undefined,
      category: filters.category || undefined,
      search: searchQuery.value || undefined,
      sort_by: sortState.sort_by,
      sort_order: sortState.sort_order
    }, { signal })

    if (signal.aborted || currentController !== requestController) return

    announcements.value = res.items
    pagination.total = res.total
    pagination.pages = res.pages
    pagination.page = res.page
    pagination.page_size = res.page_size
  } catch (error: any) {
    if (
      signal.aborted ||
      currentController !== requestController ||
      error?.name === 'AbortError' ||
      error?.code === 'ERR_CANCELED'
    ) {
      return
    }
    console.error('Error loading announcements:', error)
    appStore.showError(error.response?.data?.detail || t('admin.announcements.failedToLoad'))
  } finally {
    if (currentController === requestController) {
      loading.value = false
      currentController = null
    }
  }
}

async function loadStats() {
  try {
    stats.value = await adminAPI.announcements.stats()
  } catch (error) {
    console.error('Error loading announcement stats:', error)
  }
}

function refreshAnnouncements() {
  void loadAnnouncements()
  void loadStats()
}

function selectCategoryFilter(category: string) {
  if (filters.category === category) return
  filters.category = category
  pagination.page = 1
  loadAnnouncements()
}

function handlePageChange(page: number) {
  pagination.page = page
  loadAnnouncements()
}

function handlePageSizeChange(pageSize: number) {
  pagination.page_size = pageSize
  pagination.page = 1
  loadAnnouncements()
}

function handleStatusChange() {
  pagination.page = 1
  loadAnnouncements()
}

function handleSort(key: string, order: 'asc' | 'desc') {
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  loadAnnouncements()
}

let searchDebounceTimer: number | null = null
function handleSearch() {
  if (searchDebounceTimer) window.clearTimeout(searchDebounceTimer)
  searchDebounceTimer = window.setTimeout(() => {
    pagination.page = 1
    loadAnnouncements()
  }, 300)
}

// ===== Create/Edit dialog =====
const showEditDialog = ref(false)
const saving = ref(false)
const editingAnnouncement = ref<Announcement | null>(null)

const isEditing = computed(() => !!editingAnnouncement.value)

const form = reactive({
  title: '',
  content: '',
  category: 'system' as AnnouncementCategory,
  status: 'draft',
  notify_mode: 'silent',
  is_pinned: false,
  is_category_pinned: false,
  starts_at_str: '',
  ends_at_str: '',
  targeting: { any_of: [] } as AnnouncementTargeting
})

const editorMode = ref<'write' | 'preview'>('write')
const contentTextareaRef = ref<HTMLTextAreaElement | null>(null)
const markdownTools = [
  { key: 'bold' },
  { key: 'italic' },
  { key: 'heading' },
  { key: 'quote' },
  { key: 'bulletList' },
  { key: 'numberedList' },
  { key: 'inlineCode' },
  { key: 'codeBlock' },
  { key: 'link' },
  { key: 'table' },
  { key: 'divider' }
] as const

type MarkdownToolKey = (typeof markdownTools)[number]['key']

function applyMarkdownTool(tool: MarkdownToolKey) {
  const el = contentTextareaRef.value
  const current = form.content
  const start = el ? el.selectionStart : current.length
  const end = el ? el.selectionEnd : current.length
  const selected = current.slice(start, end)

  const snippets: Record<MarkdownToolKey, { insert: string; selectOffset: [number, number] }> = {
    bold: { insert: `**${selected || 'text'}**`, selectOffset: [2, (selected || 'text').length] },
    italic: { insert: `*${selected || 'text'}*`, selectOffset: [1, (selected || 'text').length] },
    heading: { insert: `## ${selected || 'Heading'}`, selectOffset: [3, (selected || 'Heading').length] },
    quote: { insert: `> ${selected || 'Quote'}`, selectOffset: [2, (selected || 'Quote').length] },
    bulletList: { insert: `- ${selected || 'Item'}`, selectOffset: [2, (selected || 'Item').length] },
    numberedList: { insert: `1. ${selected || 'Item'}`, selectOffset: [3, (selected || 'Item').length] },
    inlineCode: { insert: `\`${selected || 'code'}\``, selectOffset: [1, (selected || 'code').length] },
    codeBlock: { insert: `\n\`\`\`\n${selected || 'code'}\n\`\`\`\n`, selectOffset: [5, (selected || 'code').length] },
    link: { insert: `[${selected || 'title'}](https://example.com)`, selectOffset: [1, (selected || 'title').length] },
    table: { insert: '\n| Column 1 | Column 2 |\n| --- | --- |\n| Cell 1 | Cell 2 |\n', selectOffset: [3, 8] },
    divider: { insert: '\n---\n', selectOffset: [5, 0] }
  }

  const { insert, selectOffset } = snippets[tool]
  form.content = current.slice(0, start) + insert + current.slice(end)
  void nextTick(() => {
    if (!el) return
    el.focus()
    el.setSelectionRange(start + selectOffset[0], start + selectOffset[0] + selectOffset[1])
  })
}

const subscriptionGroups = ref<AdminGroup[]>([])

async function loadSubscriptionGroups() {
  try {
    const all = await adminAPI.groups.getAll()
    subscriptionGroups.value = (all || []).filter((g) => g.subscription_type === 'subscription')
  } catch (error: any) {
    console.error('Error loading groups:', error)
    // not fatal
  }
}

function resetForm() {
  form.title = ''
  form.content = ''
  form.category = 'system'
  form.status = 'draft'
  form.notify_mode = 'silent'
  form.is_pinned = false
  form.is_category_pinned = false
  form.starts_at_str = ''
  form.ends_at_str = ''
  form.targeting = { any_of: [] }
  editorMode.value = 'write'
}

function fillFormFromAnnouncement(a: Announcement) {
  form.title = a.title
  form.content = a.content
  form.category = a.category || 'system'
  form.status = a.status
  form.notify_mode = a.notify_mode || 'silent'
  form.is_pinned = !!a.is_pinned
  form.is_category_pinned = !!a.is_category_pinned

  // Backend returns RFC3339 strings
  form.starts_at_str = a.starts_at ? formatDateTimeLocalInput(Math.floor(new Date(a.starts_at).getTime() / 1000)) : ''
  form.ends_at_str = a.ends_at ? formatDateTimeLocalInput(Math.floor(new Date(a.ends_at).getTime() / 1000)) : ''

  form.targeting = a.targeting ?? { any_of: [] }
  editorMode.value = 'write'
}

function openCreateDialog() {
  editingAnnouncement.value = null
  resetForm()
  showEditDialog.value = true
}

function openEditDialog(row: Announcement) {
  editingAnnouncement.value = row
  fillFormFromAnnouncement(row)
  showEditDialog.value = true
}

function closeEdit() {
  showEditDialog.value = false
  editingAnnouncement.value = null
}

function buildCreatePayload() {
  const startsAt = parseDateTimeLocalInput(form.starts_at_str)
  const endsAt = parseDateTimeLocalInput(form.ends_at_str)

  return {
    title: form.title,
    content: form.content,
    category: form.category,
    status: form.status as any,
    notify_mode: form.notify_mode as any,
    is_pinned: form.is_pinned,
    is_category_pinned: form.is_category_pinned,
    targeting: form.targeting,
    starts_at: startsAt ?? undefined,
    ends_at: endsAt ?? undefined
  }
}

function buildUpdatePayload(original: Announcement) {
  const payload: any = {}

  if (form.title !== original.title) payload.title = form.title
  if (form.content !== original.content) payload.content = form.content
  if (form.category !== (original.category || 'system')) payload.category = form.category
  if (form.status !== original.status) payload.status = form.status
  if (form.notify_mode !== (original.notify_mode || 'silent')) payload.notify_mode = form.notify_mode
  if (form.is_pinned !== !!original.is_pinned) payload.is_pinned = form.is_pinned
  if (form.is_category_pinned !== !!original.is_category_pinned) payload.is_category_pinned = form.is_category_pinned

  // starts_at / ends_at: distinguish unchanged vs clear(0) vs set
  const originalStarts = original.starts_at ? Math.floor(new Date(original.starts_at).getTime() / 1000) : null
  const originalEnds = original.ends_at ? Math.floor(new Date(original.ends_at).getTime() / 1000) : null

  const newStarts = parseDateTimeLocalInput(form.starts_at_str)
  const newEnds = parseDateTimeLocalInput(form.ends_at_str)

  if (newStarts !== originalStarts) {
    payload.starts_at = newStarts === null ? 0 : newStarts
  }
  if (newEnds !== originalEnds) {
    payload.ends_at = newEnds === null ? 0 : newEnds
  }

  // targeting: do shallow compare by JSON
  if (JSON.stringify(form.targeting ?? {}) !== JSON.stringify(original.targeting ?? {})) {
    payload.targeting = form.targeting
  }

  return payload
}

async function handleSave() {
  // Frontend validation for targeting (to avoid ANNOUNCEMENT_INVALID_TARGET)
  const anyOf = form.targeting?.any_of ?? []
  if (anyOf.length > 50) {
    appStore.showError(t('admin.announcements.failedToCreate'))
    return
  }
  for (const g of anyOf) {
    const allOf = g?.all_of ?? []
    if (allOf.length > 50) {
      appStore.showError(t('admin.announcements.failedToCreate'))
      return
    }
  }
  if (hasEmptyUserCondition(form.targeting)) {
    appStore.showError(t('admin.announcements.form.selectUsersRequired'))
    return
  }

  const startsAt = parseDateTimeLocalInput(form.starts_at_str)
  const endsAt = parseDateTimeLocalInput(form.ends_at_str)
  if (startsAt !== null && endsAt !== null && startsAt >= endsAt) {
    appStore.showError(t('admin.announcements.invalidSchedule'))
    return
  }

  saving.value = true
  try {
    if (!editingAnnouncement.value) {
      const payload = buildCreatePayload()
      await adminAPI.announcements.create(payload)
      appStore.showSuccess(t('admin.announcements.created'))
      showEditDialog.value = false
      await Promise.all([loadAnnouncements(), loadStats()])
      return
    }

    const original = editingAnnouncement.value
    const payload = buildUpdatePayload(original)
    await adminAPI.announcements.update(original.id, payload)
    appStore.showSuccess(t('admin.announcements.updated'))
    showEditDialog.value = false
    editingAnnouncement.value = null
    await Promise.all([loadAnnouncements(), loadStats()])
  } catch (error: any) {
    console.error('Failed to save announcement:', error)
    appStore.showError(error.response?.data?.detail || (editingAnnouncement.value ? t('admin.announcements.failedToUpdate') : t('admin.announcements.failedToCreate')))
  } finally {
    saving.value = false
  }
}

async function handleTogglePin(row: Announcement) {
  pinningId.value = row.id
  try {
    const res = await adminAPI.announcements.togglePin(row.id)
    if (!res.announcement.is_pinned) {
      appStore.showSuccess(t('admin.announcements.unpinGlobalSuccess'))
    } else if (res.replaced_announcement_id) {
      appStore.showSuccess(t('admin.announcements.pinGlobalReplaced'))
    } else {
      appStore.showSuccess(t('admin.announcements.pinGlobalSuccess'))
    }
    await Promise.all([loadAnnouncements(), loadStats()])
  } catch (error: any) {
    console.error('Failed to toggle global pin:', error)
    appStore.showError(error.response?.data?.detail || t('admin.announcements.failedToPin'))
  } finally {
    pinningId.value = null
  }
}

async function handleToggleCategoryPin(row: Announcement) {
  pinningId.value = row.id
  try {
    const res = await adminAPI.announcements.toggleCategoryPin(row.id)
    if (!res.announcement.is_category_pinned) {
      appStore.showSuccess(t('admin.announcements.unpinCategorySuccess'))
    } else if (res.replaced_announcement_id) {
      appStore.showSuccess(t('admin.announcements.pinCategoryReplaced'))
    } else {
      appStore.showSuccess(t('admin.announcements.pinCategorySuccess'))
    }
    await Promise.all([loadAnnouncements(), loadStats()])
  } catch (error: any) {
    console.error('Failed to toggle category pin:', error)
    appStore.showError(error.response?.data?.detail || t('admin.announcements.failedToPin'))
  } finally {
    pinningId.value = null
  }
}

// ===== Delete =====
const showDeleteDialog = ref(false)
const deletingAnnouncement = ref<Announcement | null>(null)

const deleteConfirmMessage = computed(() => {
  const base = t('admin.announcements.deleteConfirm')
  const row = deletingAnnouncement.value
  if (row && (row.is_pinned || row.is_category_pinned)) {
    return `${base}\n\n${t('admin.announcements.deletePinWarning')}`
  }
  return base
})

function handleDelete(row: Announcement) {
  deletingAnnouncement.value = row
  showDeleteDialog.value = true
}

async function confirmDelete() {
  if (!deletingAnnouncement.value) return

  try {
    await adminAPI.announcements.delete(deletingAnnouncement.value.id)
    appStore.showSuccess(t('common.success'))
    showDeleteDialog.value = false
    deletingAnnouncement.value = null
    await Promise.all([loadAnnouncements(), loadStats()])
  } catch (error: any) {
    console.error('Failed to delete announcement:', error)
    appStore.showError(error.response?.data?.detail || t('admin.announcements.failedToDelete'))
  }
}

// ===== Read status =====
const showReadStatusDialog = ref(false)
const readStatusAnnouncementId = ref<number | null>(null)
const previewAnnouncement = ref<Announcement | null>(null)

function openPreview(row: Announcement) {
  previewAnnouncement.value = row
}

function openReadStatus(row: Announcement) {
  readStatusAnnouncementId.value = row.id
  showReadStatusDialog.value = true
}

onMounted(async () => {
  await Promise.all([loadSubscriptionGroups(), loadAnnouncements(), loadStats()])
})

onUnmounted(() => {
  if (searchDebounceTimer) window.clearTimeout(searchDebounceTimer)
  currentController?.abort()
})
</script>
