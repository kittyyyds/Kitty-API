<script setup lang="ts">
import BrandWordmark from '@/components/common/BrandWordmark.vue'
import StudioPageIntro from '@/components/common/StudioPageIntro.vue'
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { getPublicGuide, type PublicGuide } from '@/api/guide'
import { buildGuideDocumentFromChapters, splitGuideIntoChapters } from '@/utils/guideMarkdown'
import { getBundledGuideChapters } from '@/utils/guideSections'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'

const app = useAppStore()
const auth = useAuthStore()
const { isDark, toggleTheme } = useTheme()
const guide = ref<PublicGuide | null>(null)
const loading = ref(true)
const failed = ref(false)
const chapters = computed(() => guide.value?.has_custom_content
  ? (guide.value.chapters?.length ? guide.value.chapters : splitGuideIntoChapters(guide.value.content || ''))
  : getBundledGuideChapters())
const document = computed(() => buildGuideDocumentFromChapters(chapters.value))
async function load() {
  loading.value = true
  failed.value = false
  try { guide.value = await getPublicGuide() } catch { failed.value = true } finally { loading.value = false }
}
onMounted(load)
</script>

<template>
  <div class="guide-page" data-testid="guide-view">
    <header class="guide-header">
      <RouterLink to="/home" class="guide-brand"><BrandWordmark :name="app.siteName" :logo="app.brandLogoUrl" /><span>使用教程</span></RouterLink>
      <div class="flex items-center gap-3">
        <button type="button" class="btn btn-secondary btn-sm" @click="toggleTheme">{{ isDark ? '浅色' : '深色' }}</button>
        <RouterLink :to="auth.isAuthenticated ? '/dashboard' : '/login'" class="btn btn-primary btn-sm">{{ auth.isAuthenticated ? '控制台' : '登录' }}</RouterLink>
      </div>
    </header>
    <div class="guide-intro">
      <StudioPageIntro eyebrow="DEVELOPER HANDBOOK · 使用帮助" title="使用教程" description="接入步骤、常见问题与站点使用说明。" mascot="geek" />
      <p v-if="guide?.updated_at" class="text-xs">第 {{ guide.version }} 版 · 更新于 {{ new Date(guide.updated_at).toLocaleString() }}</p>
    </div>
    <main class="guide-layout">
      <p v-if="loading" role="status">正在加载教程…</p>
      <div v-else-if="failed" role="alert" class="card p-6">教程暂时无法加载。<button type="button" class="ml-3 text-primary-600 underline" @click="load">重试</button></div>
      <template v-else>
        <nav class="guide-nav" aria-label="教程目录">
          <span class="text-xs font-semibold text-gray-500">文章目录</span>
          <a v-for="section in document.sections" :key="section.id" :href="`#${section.id}`">{{ section.label }}</a>
        </nav>
        <!-- HTML is sanitized by guideMarkdown before rendering. -->
        <article class="guide-content card" data-testid="guide-content" v-html="document.html"></article>
      </template>
    </main>
  </div>
</template>

<style scoped>
.guide-page { min-height:100vh; background:var(--studio-paper); color:var(--studio-ink); }
.guide-header { display:flex; align-items:center; justify-content:space-between; gap:1rem; border-bottom:1px solid var(--studio-line); padding:1rem 1.25rem; background:var(--studio-surface); }
.guide-brand { display:flex; align-items:center; font-size:1.15rem; font-weight:700; white-space:nowrap; }
.guide-brand span { margin-left:1rem; padding-left:1rem; border-left:1px solid var(--studio-line); color:var(--studio-ink-muted); font-size:.85rem; font-weight:500; }
.guide-intro { max-width:none; margin:auto; padding:2.5rem 1.25rem 1.5rem; }
.guide-intro h1 { font-size:2.3rem; font-weight:750; margin:.4rem 0; }
.guide-intro p { color:var(--studio-ink-muted); margin:.5rem 0; }
.guide-layout { display:grid; grid-template-columns:210px minmax(0,1fr); gap:2rem; max-width:none; margin:auto; padding:0 1.25rem 4rem; align-items:start; }
.guide-nav { position:sticky; top:1.5rem; display:flex; flex-direction:column; gap:.5rem; max-height:80vh; overflow:auto; }
.guide-nav a { padding:.5rem .7rem; border-radius:.5rem; font-size:.9rem; }
.guide-nav a:hover { background:var(--studio-soft-hover); color:var(--studio-ink); }
.guide-content { padding:1.5rem 2rem; min-width:0; overflow-wrap:anywhere; line-height:1.85; }
.guide-content :deep(h2) { font-size:1.5rem; font-weight:700; border-bottom:1px solid var(--studio-line); padding-bottom:.5rem; margin:2rem 0 1rem; scroll-margin-top:1rem; }
.guide-content :deep(h2:first-child) { margin-top:0; }
.guide-content :deep(h3) { font-size:1.15rem; font-weight:650; margin:1rem 0 .5rem; }
.guide-content :deep(p), .guide-content :deep(ul), .guide-content :deep(ol) { margin:.8rem 0; }
.guide-content :deep(ul) { list-style:disc; padding-left:1.5rem; }
.guide-content :deep(ol) { list-style:decimal; padding-left:1.5rem; }
.guide-content :deep(a) { color:var(--studio-ink); text-decoration:underline; text-underline-offset:3px; }
.guide-content :deep(pre) { background:var(--studio-soft); border:1px solid var(--studio-line); padding:1rem; border-radius:.6rem; overflow:auto; line-height:1.6; }
.guide-content :deep(code) { font-size:.87em; }
.guide-content :deep(blockquote) { border-left:3px solid var(--studio-line-strong); padding:.5rem 1rem; color:var(--studio-ink-muted); }
.guide-content :deep(img) { max-width:100%; height:auto; border-radius:.5rem; }
.guide-content :deep(table) { display:block; overflow:auto; border-collapse:collapse; }
.guide-content :deep(th), .guide-content :deep(td) { border:1px solid var(--studio-line); padding:.4rem .7rem; }
@media(max-width:767px) { .guide-layout { grid-template-columns:minmax(0,1fr); gap:1rem; } .guide-nav { position:static; max-height:14rem; border-left:2px solid #dadcd2; padding-left:.5rem; } .guide-content { padding:1.25rem; } .guide-brand span { display:none; } }
</style>
