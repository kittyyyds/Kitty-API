<template>
  <div class="auth-studio-shell relative flex min-h-screen items-center justify-center overflow-hidden p-4 sm:p-6">
    <div class="absolute right-5 top-5 z-20 flex items-center gap-2">
      <button type="button" class="studio-btn-secondary !h-9 !px-3" @click="toggleTheme">
        {{ isDark ? '浅色纸感' : '深色炭墨' }}
      </button>
      <LocaleSwitcher />
    </div>

    <div class="relative z-10 w-full max-w-[440px]">
      <div class="mb-7 flex flex-col items-center text-center">
        <div class="mb-3 flex items-center gap-3">
          <BrandWordmark :name="siteName" :logo="siteLogo" size="lg" />
        </div>
        <p class="font-mono text-[11px] uppercase tracking-[0.14em] text-[var(--studio-ink-muted)]">
          {{ siteSubtitle }}
        </p>
      </div>

      <div class="auth-studio-card relative p-7 sm:p-8">
        <div class="pointer-events-none absolute -top-[61px] right-5 hidden sm:block">
          <KittyMascotSvg variant="coffee" :size="82" />
        </div>
        <slot />
      </div>

      <div class="mt-5 text-center text-sm text-[var(--studio-ink-muted)]">
        <slot name="footer" />
      </div>

      <div class="mt-7 text-center font-mono text-[11px] tracking-[0.08em] text-[var(--studio-ink-faint)]">
        &copy; {{ currentYear }} {{ siteName }} · EDITORIAL RELAY STUDIO
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { useTheme } from '@/composables/useTheme'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import BrandWordmark from '@/components/common/BrandWordmark.vue'
import KittyMascotSvg from '@/components/common/KittyMascotSvg.vue'

const appStore = useAppStore()
const { isDark, toggleTheme } = useTheme()

const siteName = computed(() => {
  const raw = appStore.siteName || 'Kitty奇妙屋'
  return raw === 'Sub2API' ? 'Kitty奇妙屋' : raw
})
const siteLogo = computed(() => appStore.brandLogoUrl)
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || '中转 · 官方直连 · 极致性价比 · 企业级稳定')
const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.auth-studio-shell {
  background-color: var(--studio-paper, #f1f2ee);
  background-image: radial-gradient(color-mix(in srgb, var(--studio-ink, #20211d) 7%, transparent) 1px, transparent 1px);
  background-size: 24px 24px;
  color: var(--studio-ink, #20211d);
}

.auth-studio-card {
  background: var(--studio-surface, #fffefa);
  border: 1.5px solid var(--studio-ink, #20211d);
  border-radius: 24px;
  box-shadow: var(--studio-pill-shadow, 0 3px 0 #20211d);
}
</style>
