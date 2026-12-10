<template>
  <header class="sticky top-0 z-30 pt-3 px-4 sm:px-6 lg:px-8">
    <div class="mx-auto flex h-14 max-w-[1560px] items-center justify-between gap-4 rounded-full border-[1.6px] border-[var(--studio-ink)] bg-[var(--studio-surface)] px-5 shadow-[var(--studio-pill-shadow)]">
      <RouterLink to="/" class="flex min-w-0 items-center gap-2.5">
        <BrandWordmark :name="siteName" :logo="siteLogo" size="sm" subtitle="MODEL PLAZA" />
      </RouterLink>

      <div class="flex items-center gap-2.5">
        <RouterLink
          v-if="isAuthenticated"
          :to="backTarget"
          class="studio-btn-primary !h-9 !px-4 !text-xs"
        >
          {{ t('modelPlaza.nav.backToDashboard') }} ↗
        </RouterLink>
        <RouterLink
          v-else
          :to="{ path: '/login', query: { redirect: '/model-plaza' } }"
          class="studio-btn-primary !h-9 !px-4 !text-xs"
        >
          {{ t('modelPlaza.nav.login') }}
        </RouterLink>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import BrandWordmark from '@/components/common/BrandWordmark.vue'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => {
  const raw = settings.value?.site_name || 'Kitty奇妙屋'
  return raw === 'Sub2API' ? 'Kitty奇妙屋' : raw
})
const siteLogo = computed(() => appStore.brandLogoUrl)
const isAuthenticated = computed(() => authStore.isAuthenticated)
const backTarget = computed(() => (authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
</script>
