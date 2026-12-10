<template>
  <div class="announcement-bell">
    <button type="button" @click="isModalOpen = true" class="announcement-header-button" :class="{ 'announcement-header-button--unread': unreadCount > 0 }" :aria-label="triggerLabel" :title="triggerLabel">
      <StudioIcon name="bell" size="sm" />
      <span class="announcement-header-button__label">{{ t('announcements.title') }}</span>
      <span v-if="unreadCount > 0" class="announcement-header-count" data-testid="announcement-header-count" aria-hidden="true">{{ unreadCount > 99 ? '99+' : unreadCount }}</span>
    </button>

    <BaseDialog :show="isModalOpen" :title="t('announcements.title')" width="wide" content-class="announcement-list-dialog" :close-on-click-outside="true" :z-index="100" @close="isModalOpen = false">
      <div class="announcement-category-tabs" role="tablist" :aria-label="t('announcements.filterLabel')" data-testid="announcement-category-tabs">
        <button
          v-for="cat in categoryTabs"
          :key="cat.key"
          type="button"
          role="tab"
          class="announcement-category-tab"
          :class="{ 'is-active': selectedCategory === cat.key }"
          :aria-selected="selectedCategory === cat.key"
          :data-announcement-category="cat.key"
          @click="selectedCategory = cat.key"
        >
          <span>{{ t(`announcements.categories.${cat.key}`) }}</span>
          <span class="announcement-category-tab__count">{{ cat.count }}</span>
        </button>
      </div>

      <div class="announcement-list-toolbar">
        <div class="announcement-list-summary">
          <span>{{ t('announcements.totalCount', { count: filteredAnnouncements.length }) }}</span>
          <span v-if="unreadCount > 0"> · {{ t('announcements.unreadCount', { count: unreadCount }) }}</span>
        </div>
        <div class="announcement-list-actions">
          <label class="announcement-unread-toggle">
            <input v-model="unreadOnly" type="checkbox" />
            <span>{{ t('announcements.unreadOnly') }}</span>
          </label>
          <button v-if="unreadCount > 0" type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="markAllAsRead">{{ t('announcements.markAllRead') }}</button>
        </div>
      </div>

      <div v-if="loading" class="announcement-empty" role="status"><LoadingSpinner size="md" /><span>{{ t('announcements.loading') }}</span></div>
      <div v-else-if="filteredAnnouncements.length" class="announcement-list">
        <button v-for="item in filteredAnnouncements" :key="item.id" type="button" class="announcement-list-item" :class="{ 'announcement-list-item--unread': !item.read_at }" @click="openDetail(item)">
          <span class="announcement-list-item__icon"><StudioIcon name="bell" size="sm" /></span>
          <span class="announcement-list-item__content">
            <span class="announcement-list-item__head">
              <strong>{{ item.title }}</strong>
              <span v-if="item.category" class="announcement-badge">{{ t(`announcements.categories.${item.category}`) }}</span>
              <span v-if="item.is_pinned" class="announcement-badge announcement-badge--pin">{{ t('announcements.globalPinned') }}</span>
              <span v-if="item.is_category_pinned" class="announcement-badge announcement-badge--board">{{ t('announcements.categoryPinned') }}</span>
            </span>
            <time :datetime="item.created_at">{{ formatRelativeTime(item.created_at) }}</time>
          </span>
          <span v-if="!item.read_at" class="announcement-status-dot" :aria-label="t('announcements.unread')"></span>
          <StudioIcon name="arrowRight" size="sm" />
        </button>
      </div>
      <div v-else-if="announcements.length" class="announcement-empty">
        <StudioIcon name="bell" size="lg" />
        <p>{{ unreadOnly ? t('announcements.emptyUnread') : t('announcements.emptyCategory') }}</p>
        <p class="announcement-empty__hint">{{ t('announcements.emptyCategoryDescription') }}</p>
        <button type="button" class="btn btn-secondary btn-sm" @click="resetFilters">{{ t('announcements.showAll') }}</button>
      </div>
      <div v-else class="announcement-empty"><StudioIcon name="bell" size="lg" /><p>{{ t('announcements.empty') }}</p></div>
      <template #footer><button type="button" class="btn btn-secondary" @click="isModalOpen = false">{{ t('announcements.closeAnnouncement') }}</button></template>
    </BaseDialog>

    <BaseDialog :show="detailModalOpen" :title="selectedAnnouncement?.title || t('announcements.title')" width="wide" content-class="announcement-detail-dialog" :close-on-click-outside="true" :z-index="110" @close="closeDetail">
      <AnnouncementContent v-if="selectedAnnouncement" :announcement="selectedAnnouncement"><template #status><span>{{ selectedAnnouncement.read_at ? t('announcements.read') : t('announcements.unread') }}</span></template></AnnouncementContent>
      <template #footer>
        <span class="announcement-footer-hint">{{ selectedAnnouncement?.read_at ? t('announcements.readStatus') : t('announcements.markReadHint') }}</span>
        <button type="button" class="btn btn-secondary" @click="closeDetail">{{ t('common.close') }}</button>
        <button v-if="selectedAnnouncement && !selectedAnnouncement.read_at" type="button" class="btn btn-primary" :disabled="detailMarking" @click="markAsReadAndClose(selectedAnnouncement.id)">{{ t('announcements.markRead') }}</button>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { storeToRefs } from 'pinia'
import { useAppStore } from '@/stores/app'
import { useAnnouncementStore } from '@/stores/announcements'
import { formatRelativeTime } from '@/utils/format'
import type { AnnouncementCategory, UserAnnouncement } from '@/types'
import StudioIcon from '@/components/icons/StudioIcon.vue'
import BaseDialog from './BaseDialog.vue'
import AnnouncementContent from './AnnouncementContent.vue'
import LoadingSpinner from './LoadingSpinner.vue'

type CategoryTabKey = 'all' | AnnouncementCategory

const { t } = useI18n()
const appStore = useAppStore()
const announcementStore = useAnnouncementStore()
const { announcements, loading } = storeToRefs(announcementStore)
const unreadCount = computed(() => announcementStore.unreadCount)
const triggerLabel = computed(() => `${t('announcements.title')} · ${t('announcements.unread')} ${unreadCount.value}`)
const isModalOpen = ref(false)
const detailModalOpen = ref(false)
const selectedAnnouncement = ref<UserAnnouncement | null>(null)
const selectedCategory = ref<CategoryTabKey>('all')
const unreadOnly = ref(false)
const detailMarking = ref(false)
let detailGeneration = 0

watch(() => announcementStore.sessionVersion, () => {
  closeDetail()
  isModalOpen.value = false
  selectedAnnouncement.value = null
}, { flush: 'sync' })

const categoryTabs = computed(() => {
  const counts: Record<CategoryTabKey, number> = {
    all: announcements.value.length,
    system: 0,
    pricing: 0,
    model: 0
  }
  for (const item of announcements.value) {
    const cat = (item.category || 'system') as AnnouncementCategory
    if (cat in counts) counts[cat]++
  }
  return (['all', 'system', 'pricing', 'model'] as const).map((key) => ({
    key,
    count: counts[key]
  }))
})

const filteredAnnouncements = computed(() =>
  announcements.value.filter((item) => {
    if (unreadOnly.value && item.read_at) return false
    if (selectedCategory.value !== 'all' && (item.category || 'system') !== selectedCategory.value) return false
    return true
  })
)

function resetFilters() {
  selectedCategory.value = 'all'
  unreadOnly.value = false
}

function openDetail(announcement: UserAnnouncement) {
  ++detailGeneration
  detailMarking.value = false
  selectedAnnouncement.value = announcement
  detailModalOpen.value = true
}
function closeDetail() {
  ++detailGeneration
  detailMarking.value = false
  detailModalOpen.value = false
}
async function markAsReadAndClose(id: number) {
  if (detailMarking.value) return
  const generation = detailGeneration
  detailMarking.value = true
  try {
    const marked = await announcementStore.markAsRead(id)
    if (generation !== detailGeneration) return
    if (!marked) {
      appStore.showError(t('common.unknownError'))
      return
    }
    appStore.showSuccess(t('announcements.markedAsRead'))
    closeDetail()
  } catch (err) {
    if (generation === detailGeneration) {
      appStore.showError((err instanceof Error && err.message) || t('common.unknownError'))
    }
  } finally {
    if (generation === detailGeneration) detailMarking.value = false
  }
}
async function markAllAsRead() {
  const version = announcementStore.sessionVersion
  try {
    await announcementStore.markAllAsRead()
    if (version === announcementStore.sessionVersion) appStore.showSuccess(t('announcements.allMarkedAsRead'))
  } catch (err) {
    if (version === announcementStore.sessionVersion) {
      appStore.showError((err instanceof Error && err.message) || t('common.unknownError'))
    }
  }
}
</script>

<style scoped>
.announcement-bell { position:relative; }
.announcement-header-button { position:relative; display:inline-flex; align-items:center; justify-content:center; gap:6px; min-height:34px; padding:0 12px; border:1px solid var(--studio-line-strong); border-radius:999px; background:var(--studio-surface); color:var(--studio-ink-secondary); font:500 13px/1.5 var(--studio-font-sans); transition:background .16s,color .16s; }
.announcement-header-button:hover { background:var(--studio-soft-hover); color:var(--studio-ink); }
.announcement-header-button:focus-visible { outline:2px solid var(--studio-ink); outline-offset:3px; }
.announcement-header-count { display:inline-flex; align-items:center; justify-content:center; min-width:20px; height:20px; padding:0 5px; border-radius:999px; background:var(--kc-action,#c45100); color:var(--kc-on-action,#fff); font-size:11px; font-weight:600; line-height:1; font-variant-numeric:tabular-nums; }
.announcement-status-dot { width:6px; height:6px; flex:none; border-radius:50%; background:var(--studio-accent); }
.announcement-category-tabs { display:flex; flex-wrap:wrap; gap:6px; padding-bottom:12px; margin-bottom:12px; border-bottom:1px solid var(--studio-line); }
.announcement-category-tab { display:inline-flex; align-items:center; gap:6px; padding:5px 12px; border:1px solid var(--studio-line); border-radius:999px; background:var(--studio-surface); color:var(--studio-ink-muted); font-size:12px; font-weight:500; transition:all .16s; }
.announcement-category-tab:hover { background:var(--studio-soft-hover); color:var(--studio-ink); }
.announcement-category-tab.is-active { background:var(--studio-ink); border-color:var(--studio-ink); color:var(--studio-surface); }
.announcement-category-tab__count { opacity:.72; font-variant-numeric:tabular-nums; }
.announcement-list-toolbar { display:flex; flex-wrap:wrap; align-items:center; justify-content:space-between; gap:12px; padding-bottom:14px; color:var(--studio-ink-muted); font-size:13px; }
.announcement-list-actions { display:flex; align-items:center; gap:10px; }
.announcement-unread-toggle { display:inline-flex; align-items:center; gap:6px; cursor:pointer; font-size:12px; }
.announcement-list { display:grid; gap:6px; }
.announcement-list-item { display:flex; width:100%; align-items:center; gap:12px; padding:14px 12px; border:1px solid var(--studio-line); border-radius:12px; text-align:left; color:var(--studio-ink-muted); background:var(--studio-surface); transition:background .16s; }
.announcement-list-item:hover,.announcement-list-item:focus-visible { background:var(--studio-soft-hover); color:var(--studio-ink); }
.announcement-list-item--unread { background:var(--studio-soft); }
.announcement-list-item__icon { display:grid; place-items:center; width:34px; height:34px; flex:none; border:1px solid var(--studio-line); border-radius:10px; color:var(--studio-ink-secondary); }
.announcement-list-item__content { display:grid; flex:1; min-width:0; gap:5px; }
.announcement-list-item__head { display:flex; flex-wrap:wrap; align-items:center; gap:6px; }
.announcement-badge { display:inline-flex; align-items:center; padding:1px 7px; border:1px solid var(--studio-line-strong); border-radius:999px; font-size:11px; color:var(--studio-ink-secondary); background:var(--studio-soft); }
.announcement-badge--pin { border-color:var(--studio-accent); color:var(--studio-accent); }
.announcement-badge--board { border-style:dashed; color:var(--studio-ink); }
.announcement-list-item strong { color:var(--studio-ink); font-size:14px; font-weight:500; overflow-wrap:anywhere; }
.announcement-list-item time { font-size:12px; }
.announcement-empty { display:flex; min-height:160px; flex-direction:column; align-items:center; justify-content:center; gap:10px; color:var(--studio-ink-muted); }
.announcement-empty__hint { font-size:12px; opacity:.85; }
.announcement-footer-hint { flex:1; min-width:140px; font-size:12px; color:var(--studio-ink-muted); }
</style>
