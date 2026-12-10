<template>
  <article class="announcement-content">
    <div class="announcement-content__meta">
      <span class="announcement-content__badge">
        <StudioIcon name="bell" size="sm" />
        {{ announcement.category ? t(`announcements.categories.${announcement.category}`) : t('announcements.title') }}
      </span>
      <span v-if="announcement.is_pinned" class="announcement-content__badge announcement-content__badge--pin">
        {{ t('announcements.globalPinned') }}
      </span>
      <span v-if="announcement.is_category_pinned" class="announcement-content__badge announcement-content__badge--board">
        {{ t('announcements.categoryPinned') }}
      </span>
      <time :datetime="announcement.created_at">{{ formatRelativeWithDateTime(announcement.created_at) }}</time>
      <slot name="status" />
    </div>
    <div class="markdown-body announcement-content__markdown" v-html="renderedContent"></div>
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import StudioIcon from '@/components/icons/StudioIcon.vue'
import { formatRelativeWithDateTime } from '@/utils/format'
import type { Announcement, UserAnnouncement } from '@/types'
import '@/styles/announcement-markdown.css'

const props = defineProps<{
  announcement: Pick<Announcement | UserAnnouncement, 'content' | 'created_at'> &
    Partial<Pick<UserAnnouncement, 'category' | 'is_pinned' | 'is_category_pinned'>>
}>()
const { t } = useI18n()
const renderedContent = computed(() => DOMPurify.sanitize(marked.parse(props.announcement.content || '', { breaks: true, gfm: true }) as string))
</script>

<style scoped>
.announcement-content__meta { display:flex; flex-wrap:wrap; align-items:center; gap:10px 16px; margin-bottom:24px; color:var(--studio-ink-muted); font:400 12px/1.6 var(--studio-font-sans); }
.announcement-content__badge { display:inline-flex; align-items:center; gap:6px; padding:4px 10px; border:1px solid var(--studio-line-strong); border-radius:999px; color:var(--studio-ink-secondary); background:var(--studio-soft); }
.announcement-content__badge--pin { border-color:var(--studio-accent); color:var(--studio-accent); }
.announcement-content__badge--board { border-style:dashed; color:var(--studio-ink); }
.announcement-content__markdown { color:var(--studio-ink-secondary); font:400 14px/1.85 var(--studio-font-sans); overflow-wrap:anywhere; }
.announcement-content__markdown :deep(blockquote) { margin:16px 0; padding:12px 18px; border-left:3px solid var(--studio-ink-secondary); border-radius:0 10px 10px 0; background:var(--studio-soft); color:var(--studio-ink-secondary); }
.announcement-content__markdown :deep(:is(h1,h2,h3,h4,strong)) { color:var(--studio-ink); }
.announcement-content__markdown :deep(a) { color:var(--studio-ink); text-decoration:underline; text-underline-offset:3px; }
.announcement-content__markdown :deep(pre) { overflow-x:auto; background:var(--studio-soft); color:var(--studio-ink); border:1px solid var(--studio-line); border-radius:10px; }
.announcement-content__markdown :deep(code) { font-family:var(--studio-font-mono); background:var(--studio-soft); color:var(--studio-ink); }
</style>
