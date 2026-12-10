<template>
  <Teleport to="body">
    <Transition name="popup-fade">
      <div v-if="displayedAnnouncement" class="announcement-reader-overlay">
        <section
          ref="dialog"
          class="announcement-reader bg-white text-gray-900 dark:bg-dark-800 dark:text-gray-100"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="titleId"
          :aria-busy="!preview && announcementStore.popupMarking"
          tabindex="-1"
          @keydown="handleKeydown"
        >
          <header class="announcement-reader-header border-b border-gray-100 dark:border-dark-700">
            <div class="announcement-reader-topline">
              <span class="text-sm font-medium text-gray-500 dark:text-gray-400">{{ t('announcements.title') }}</span>
              <div class="announcement-reader-tools">
                <span v-if="preview" class="text-xs text-gray-500 dark:text-gray-400">{{ copy.preview }}</span>
                <span v-else class="announcement-reader-unread" data-testid="announcement-popup-unread" aria-live="polite">{{ copy.unread }} {{ announcementStore.unreadCount }}</span>
                <button type="button" class="announcement-reader-close" :aria-label="copy.close" data-testid="announcement-popup-close" @click="handleClose">
                  <span aria-hidden="true">×</span>
                </button>
              </div>
            </div>
            <h2 :id="titleId" class="announcement-reader-title text-2xl font-bold">{{ displayedAnnouncement.title }}</h2>
            <time class="text-xs text-gray-500 dark:text-gray-400">{{ formatRelativeWithDateTime(displayedAnnouncement.created_at) }}</time>
          </header>
          <div ref="body" class="announcement-reader-body" tabindex="0">
            <div class="markdown-body prose prose-sm max-w-none dark:prose-invert" v-html="renderedContent"></div>
          </div>
          <div v-if="!preview && announcementStore.popupReadError" class="announcement-reader-error" role="alert" data-testid="announcement-popup-error">{{ copy.failed }}</div>
          <footer class="announcement-reader-footer border-t border-gray-100 dark:border-dark-700">
            <span class="text-xs text-gray-500 dark:text-gray-400" role="status" aria-live="polite" data-testid="announcement-popup-position">{{ copy.position(position, total) }}</span>
            <div class="announcement-reader-actions">
              <button v-if="!preview" type="button" class="announcement-reader-button is-secondary" :disabled="position <= 1 || announcementStore.popupMarking" data-testid="announcement-popup-previous" @click="handlePrevious">{{ copy.previous }}</button>
              <button type="button" class="announcement-reader-button is-primary" :disabled="!preview && announcementStore.popupMarking" data-testid="announcement-popup-dismiss" @click="handleNext">{{ preview ? t('common.close') : announcementStore.popupMarking ? copy.saving : position === total ? copy.finish : copy.next }}</button>
            </div>
          </footer>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { useAnnouncementStore } from '@/stores/announcements'
import { formatRelativeWithDateTime } from '@/utils/format'
import type { Announcement, UserAnnouncement } from '@/types'
import { useAnnouncementScrollLock } from './announcementScrollLock'
import '@/styles/announcement-markdown.css'

type PreviewAnnouncement = Pick<Announcement | UserAnnouncement, 'title' | 'content' | 'created_at'>
const props = withDefaults(defineProps<{ announcement?: PreviewAnnouncement | null; preview?: boolean }>(), {
  announcement: null, preview: false,
})
const emit = defineEmits<{ close: [] }>()
const { t, locale } = useI18n()
const announcementStore = useAnnouncementStore()
const displayedAnnouncement = computed(() => props.preview ? props.announcement : announcementStore.currentPopup)
const position = computed(() => props.preview ? 1 : announcementStore.popupPosition)
const total = computed(() => props.preview ? 1 : announcementStore.popupTotal)
const copy = computed(() => locale.value === 'zh' ? {
  unread: '未读', close: '关闭本次公告', preview: '预览', previous: '上一条', next: '下一条', finish: '完成', saving: '确认中…',
  failed: '确认未成功，当前公告仍未读。请点击“下一条”或“完成”重试。',
  position: (current: number, count: number) => '第 ' + current + ' 条 / 共 ' + count + ' 条',
} : {
  unread: 'Unread', close: 'Close announcements', preview: 'Preview', previous: 'Previous', next: 'Next', finish: 'Done', saving: 'Confirming…',
  failed: 'Confirmation failed. This announcement is still unread. Select Next or Done to retry.',
  position: (current: number, count: number) => current + ' of ' + count,
})
const dialog = ref<HTMLElement | null>(null)
const body = ref<HTMLElement | null>(null)
const titleId = useId()
let previousFocus: HTMLElement | null = null
let disposed = false

const renderedContent = computed(() => DOMPurify.sanitize(marked.parse(displayedAnnouncement.value?.content || '', {
  async: false, breaks: true, gfm: true,
}) as string))

function handleClose() {
  if (props.preview) emit('close')
  else announcementStore.dismissPopup()
}

function handlePrevious(event: MouseEvent) {
  if (announcementStore.previousPopup() && position.value === 1 && document.activeElement === event.currentTarget) {
    dialog.value?.focus({ preventScroll: true })
  }
}

async function handleNext(event: MouseEvent) {
  if (props.preview) {
    handleClose()
    return
  }
  if (announcementStore.popupMarking) return
  const button = event.currentTarget as HTMLButtonElement
  const reader = dialog.value
  // Keep Escape working while the focused confirmation button is disabled.
  const focusedButton = document.activeElement === button
  if (focusedButton) reader?.focus({ preventScroll: true })
  await announcementStore.nextPopup()
  await nextTick()
  if (focusedButton && document.activeElement === reader && button.isConnected && !button.disabled) {
    button.focus({ preventScroll: true })
  }
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    handleClose()
  } else if (event.key === 'Tab' && dialog.value) {
    event.stopPropagation()
    const nodes = Array.from(dialog.value.querySelectorAll<HTMLElement>('button:not(:disabled), [tabindex="0"], a[href], input, select, textarea'))
    const first = nodes[0], last = nodes[nodes.length - 1]
    if (event.shiftKey && (document.activeElement === first || document.activeElement === dialog.value)) {
      event.preventDefault(); last?.focus()
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault(); first?.focus()
    }
  }
}

useAnnouncementScrollLock(() => !!displayedAnnouncement.value)
watch(displayedAnnouncement, async (notice, previous) => {
  if (!notice) {
    previousFocus?.focus()
    previousFocus = null
    return
  }
  if (!previous) previousFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
  await nextTick()
  if (disposed || !displayedAnnouncement.value) return
  if (body.value) body.value.scrollTop = 0
  if (!previous) dialog.value?.focus()
}, { immediate: true })
onBeforeUnmount(() => { disposed = true; previousFocus?.focus() })
</script>

<style scoped>
.announcement-reader-overlay {
  position: fixed;
  inset: 0;
  z-index: 120;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: rgba(0, 0, 0, .6);
  backdrop-filter: blur(6px);
}
.announcement-reader {
  display: flex;
  flex-direction: column;
  width: 100%;
  max-width: 680px;
  height: min(680px, calc(100vh - 32px));
  height: min(680px, calc(100dvh - 32px));
  min-width: 0;
  overflow: hidden;
  border-radius: 24px;
  box-shadow: 0 24px 64px rgba(0, 0, 0, .24);
  font-family: inherit;
  background: var(--kc-surface, #fffefa);
  color: var(--kc-ink, #20211d);
  outline: none;
}
.announcement-reader-header { flex: none; padding: 20px 24px; border-color: var(--kc-border, #e5e7eb); }
.announcement-reader-topline, .announcement-reader-tools, .announcement-reader-footer, .announcement-reader-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}
.announcement-reader-topline, .announcement-reader-footer { justify-content: space-between; }
.announcement-reader-tools { flex: none; }
.announcement-reader-title { margin: 12px 0 8px; overflow-wrap: anywhere; color: inherit; }
.announcement-reader-unread {
  color: var(--kc-action, #b86b32);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}
.announcement-reader-close {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: inherit;
  font: inherit;
  font-size: 26px;
  cursor: pointer;
}
.announcement-reader-close:hover { background: rgba(128, 128, 128, .12); }
.announcement-reader-close:focus-visible { outline: 2px solid currentColor; outline-offset: 2px; }
.announcement-reader-body { flex: 1; min-height: 0; overflow: auto; padding: 24px; overflow-wrap: anywhere; }
.announcement-reader-error { flex: none; padding: 8px 24px; color: var(--kc-warning, #b45309); font-size: 13px; }
.announcement-reader-footer { flex: none; flex-wrap: wrap; padding: 16px 24px; border-color: var(--kc-border, #e5e7eb); }
.announcement-reader-actions { margin-left: auto; }
.announcement-reader-button { min-height: 40px; padding: 8px 16px; border: 1px solid var(--kc-border, #d1d5db); border-radius: 999px; font: inherit; font-size: 13px; font-weight: 500; line-height: 1.5; white-space: nowrap; cursor: pointer; }
.announcement-reader-button.is-primary { background: var(--kc-action, #252622); color: var(--kc-on-action, #fffefa); border-color: var(--kc-action, #252622); }
.announcement-reader-button.is-secondary { background: var(--kc-surface, #fffefa); color: var(--kc-ink, #20211d); }
.announcement-reader-button:focus-visible { outline: 2px solid var(--kc-accent, #c45100); outline-offset: 2px; }
.announcement-reader-body :deep(img), .announcement-reader-body :deep(video) { max-width: 100%; height: auto; }
.announcement-reader-body :deep(pre), .announcement-reader-body :deep(table) { max-width: 100%; overflow-x: auto; }
.announcement-reader-actions button:disabled { cursor: wait; opacity: .5; }
.popup-fade-enter-active, .popup-fade-leave-active { transition: opacity .18s ease; }
.popup-fade-enter-from, .popup-fade-leave-to { opacity: 0; }
@media (max-width: 480px) {
  .announcement-reader-overlay { padding: 10px; }
  .announcement-reader { height: calc(100vh - 20px); height: calc(100dvh - 20px); border-radius: 18px; }
  .announcement-reader-header, .announcement-reader-body { padding: 16px; }
  .announcement-reader-footer { gap: 8px; padding: 12px 16px; }
  .announcement-reader-error { padding: 8px 16px; }
}
</style>
