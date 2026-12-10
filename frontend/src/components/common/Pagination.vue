<template>
  <div
    class="studio-pagination"
  >
    <div class="flex flex-1 items-center justify-between sm:hidden">
      <!-- Mobile pagination -->
      <button
        @click="goToPage(page - 1)"
        :disabled="page <= 1"
        class="studio-pagination__button"
      >
        {{ t('pagination.previous') }}
      </button>
      <PagePicker v-if="showJump" :page="page" :pages="totalPages" :exact="totalExact" @select="goToPage" />
      <span v-else class="text-sm text-gray-700 dark:text-gray-300">{{ t(totalExact ? 'pagination.pageOf' : 'optimizations.pagesAtLeast', { page, total: totalPages }) }}</span>
      <button
        @click="goToPage(page + 1)"
        :disabled="page >= totalPages"
        class="studio-pagination__button"
      >
        {{ t('pagination.next') }}
      </button>
    </div>

    <div class="hidden gap-3 sm:flex sm:flex-1 sm:flex-wrap sm:items-center sm:justify-between">
      <!-- Desktop pagination info -->
      <div class="flex flex-wrap items-center gap-4">
        <p class="text-sm text-gray-700 dark:text-gray-300">
          {{ t('pagination.showing') }}
          <span class="font-medium">{{ fromItem }}</span>
          {{ t('pagination.to') }}
          <span class="font-medium">{{ toItem }}</span>
          {{ t('pagination.of') }}
          <span v-if="!totalExact">{{ t('optimizations.atLeast') }} </span><span class="font-medium">{{ total }}</span>
          {{ t('pagination.results') }}
        </p>

        <!-- Page size selector -->
        <div v-if="showPageSizeSelector" class="flex items-center space-x-2">
          <span class="text-sm text-gray-700 dark:text-gray-300"
            >{{ t('pagination.perPage') }}:</span
          >
          <div class="page-size-select w-20">
            <Select
              :model-value="pageSize"
              :options="pageSizeSelectOptions"
              @update:model-value="handlePageSizeChange"
            />
          </div>
        </div>

        <PagePicker v-if="showJump" :page="page" :pages="totalPages" :exact="totalExact" @select="goToPage" />
      </div>

      <!-- Desktop pagination buttons -->
      <nav
        class="studio-pagination__pages"
        aria-label="Pagination"
      >
        <!-- Previous button -->
        <button
          @click="goToPage(page - 1)"
          :disabled="page <= 1"
          class="studio-pagination__button"
          :aria-label="t('pagination.previous')"
        >
          <Icon name="chevronLeft" size="md" />
        </button>

        <!-- Page numbers -->
        <button
          v-for="(pageNum, index) in visiblePages"
          :key="`${pageNum}-${index}`"
          @click="typeof pageNum === 'number' && goToPage(pageNum)"
          :disabled="typeof pageNum !== 'number'"
          :class="['studio-pagination__button', { 'is-current': pageNum === page, 'is-ellipsis': typeof pageNum !== 'number' }]"
          :aria-label="
            typeof pageNum === 'number' ? t('pagination.goToPage', { page: pageNum }) : undefined
          "
          :aria-current="pageNum === page ? 'page' : undefined"
        >
          {{ pageNum }}
        </button>

        <!-- Next button -->
        <button
          @click="goToPage(page + 1)"
          :disabled="page >= totalPages"
          class="studio-pagination__button"
          :aria-label="t('pagination.next')"
        >
          <Icon name="chevronRight" size="md" />
        </button>
      </nav>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import Select from './Select.vue'
import PagePicker from './PagePicker.vue'
import { getConfiguredTablePageSizeOptions, normalizeTablePageSize } from '@/utils/tablePreferences'
import { setPersistedPageSize } from '@/composables/usePersistedPageSize'

const { t } = useI18n()

interface Props {
  total: number
  totalExact?: boolean
  page: number
  pageSize: number
  pageSizeOptions?: number[]
  showPageSizeSelector?: boolean
  showJump?: boolean
}

interface Emits {
  (e: 'update:page', page: number): void
  (e: 'update:pageSize', pageSize: number): void
}

const props = withDefaults(defineProps<Props>(), {
  pageSizeOptions: () => getConfiguredTablePageSizeOptions(),
  showPageSizeSelector: true,
  showJump: false,
  totalExact: true
})

const emit = defineEmits<Emits>()

const totalPages = computed(() => Math.max(1, Math.ceil(Math.max(0, props.total) / Math.max(1, props.pageSize))))

const fromItem = computed(() => {
  if (props.total === 0) return 0
  return (props.page - 1) * props.pageSize + 1
})

const toItem = computed(() => {
  const to = props.page * props.pageSize
  return to > props.total ? props.total : to
})

const pageSizeSelectOptions = computed(() => {
  const options = Array.from(
    new Set([
      ...getConfiguredTablePageSizeOptions(),
      normalizeTablePageSize(props.pageSize)
    ])
  ).sort((a, b) => a - b)

  return options.map((size) => ({
    value: size,
    label: String(size)
  }))
})


const visiblePages = computed(() => {
  const pages: (number | string)[] = []
  const maxVisible = 7
  const total = totalPages.value

  if (total <= maxVisible) {
    // Show all pages if total is small
    for (let i = 1; i <= total; i++) {
      pages.push(i)
    }
  } else {
    // Always show first page
    pages.push(1)

    const start = Math.max(2, props.page - 2)
    const end = Math.min(total - 1, props.page + 2)

    // Add ellipsis before if needed
    if (start > 2) {
      pages.push('...')
    }

    // Add middle pages
    for (let i = start; i <= end; i++) {
      pages.push(i)
    }

    // Add ellipsis after if needed
    if (end < total - 1) {
      pages.push('...')
    }

    // Always show last page
    pages.push(total)
  }

  return pages
})

const goToPage = (newPage: number) => {
  if (Number.isSafeInteger(newPage) && newPage >= 1 && newPage <= totalPages.value && newPage !== props.page) {
    emit('update:page', newPage)
  }
}

const handlePageSizeChange = (value: string | number | boolean | null) => {
  if (value === null || typeof value === 'boolean') return
  const newPageSize = normalizeTablePageSize(typeof value === 'string' ? parseInt(value, 10) : value)
  setPersistedPageSize(newPageSize)
  emit('update:pageSize', newPageSize)
}

</script>

<style scoped>
.studio-pagination { display:flex; align-items:center; justify-content:space-between; gap:16px; padding:16px; border-top:1px solid var(--studio-line); background:var(--studio-surface); color:var(--studio-ink-secondary); }
.studio-pagination__pages { display:inline-flex; flex-wrap:wrap; gap:6px; }
.studio-pagination__button { display:inline-flex; min-width:34px; min-height:34px; align-items:center; justify-content:center; padding:5px 11px; border:1px solid var(--studio-line-strong); border-radius:999px; background:var(--studio-surface); color:var(--studio-ink-secondary); font:500 13px/1.5 var(--studio-font-sans); font-variant-numeric:tabular-nums; transition:background .15s,color .15s; }
.studio-pagination__button:not(:disabled):hover { background:var(--studio-soft-hover); color:var(--studio-ink); }
.studio-pagination__button.is-current { border-color:var(--studio-ink); background:var(--studio-ink); color:var(--studio-on-ink); }
.studio-pagination__button:disabled { opacity:.4; cursor:not-allowed; }
.studio-pagination__button.is-ellipsis { border-color:transparent; opacity:1; cursor:default; }

.page-size-select :deep(.select-trigger) {
  @apply px-3 py-1.5 text-sm;
}
</style>
