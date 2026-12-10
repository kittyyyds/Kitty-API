<template>
  <AppLayout>
    <div class="dashboard-space">
      <DashboardWelcomeCard :name="displayName" />
      <LowBalanceNotice v-if="!authStore.isSimpleMode" :balance="user?.balance ?? 0" :recharge-enabled="rechargeEnabled" />

      <div v-if="statsError && !stats" class="home-state" role="alert">
        <p>{{ t('dashboard.home.statsError') }}</p>
        <button type="button" class="btn btn-secondary btn-sm" @click="loadStats">{{ t('common.retry') }}</button>
      </div>
      <div v-else-if="loading && !stats" class="home-loading"><LoadingSpinner size="lg" /></div>

      <template v-else-if="stats">
        <span v-if="updatedAt" class="sr-only" role="status">{{ t('dashboard.home.updatedAt', { time: updatedAt }) }} · 每分钟自动更新</span>
        <DashboardOverview
          :stats="stats"
          :balance="user?.balance ?? 0"
          :is-simple="authStore.isSimpleMode"
          :recharge-enabled="rechargeEnabled"
        />
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useAnnouncementStore } from '@/stores/announcements'
import { usageAPI, type UserDashboardStats } from '@/api/usage'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import AppLayout from '@/components/layout/AppLayout.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { useVisiblePolling } from '@/composables/useVisiblePolling'
import DashboardOverview from '@/components/user/dashboard/DashboardOverview.vue'
import DashboardWelcomeCard from '@/components/user/dashboard/DashboardWelcomeCard.vue'
import LowBalanceNotice from '@/components/user/dashboard/LowBalanceNotice.vue'
import '@/styles/dashboard-home.css'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const announcements = useAnnouncementStore()
const user = computed(() => authStore.user)
const displayName = computed(() => user.value?.username || user.value?.email?.split('@')[0] || '')
const rechargeEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.payment) && !appStore.cachedPublicSettings?.payment_balance_disabled)
const stats = ref<UserDashboardStats | null>(null)
const loading = ref(false)
const refreshing = ref(false)
const statsError = ref(false)
const updatedAt = ref('')
let disposed = false

async function loadStats() {
  if (loading.value) return
  loading.value = true
  try {
    await authStore.refreshUser()
    const result = await usageAPI.getDashboardStats()
    if (disposed) return
    stats.value = result
    statsError.value = false
    updatedAt.value = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  } catch (error) {
    if (!disposed) statsError.value = true
    console.error('Failed to load dashboard stats:', error)
  } finally {
    if (!disposed) loading.value = false
  }
}

async function refreshAll() {
  if (refreshing.value) return
  refreshing.value = true
  try { await Promise.all([loadStats(), announcements.fetchAnnouncements(true)]) }
  finally { if (!disposed) refreshing.value = false }
}

useVisiblePolling(refreshAll, 60_000)

onMounted(() => {
  void loadStats()
  void announcements.fetchAnnouncements()
})
onBeforeUnmount(() => { disposed = true })
</script>
