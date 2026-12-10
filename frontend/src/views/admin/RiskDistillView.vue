<template>
  <AppLayout>
    <div class="w-full min-w-0 space-y-5 pb-8" data-testid="unified-risk-center">
      <header class="space-y-1">
        <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
          {{ t('admin.riskDistill.center.title') }}
        </h1>
        <p class="text-sm text-gray-500 dark:text-gray-400">
          {{ t('admin.riskDistill.center.subtitle') }}
        </p>
      </header>

      <div
        class="flex flex-wrap gap-1 rounded-xl border border-gray-200/70 bg-white/80 p-1.5 shadow-sm dark:border-dark-700 dark:bg-dark-900"
        role="tablist"
        :aria-label="t('admin.riskDistill.center.title')"
      >
        <div v-for="tab in tabs" :key="tab.id" class="flex items-center gap-1">
          <button
            type="button"
            role="tab"
            class="tab"
            :class="{ 'tab-active': activeTab === tab.id }"
            :aria-selected="activeTab === tab.id"
            :tabindex="activeTab === tab.id ? 0 : -1"
            :data-test="`risk-center-tab-${tab.id}`"
            @click="selectTab(tab.id)"
            @keydown="onTabKeydown($event, tab.id)"
          >
            {{ tab.label }}
          </button>
          <NewFeatureBadge
            v-if="tab.id === 'behavior'"
            :notice-id="NEW_FEATURE_NOTICES.groupNonStreamAntiDistillation"
            :user-id="auth.user?.id"
          />
          <NewFeatureBadge
            v-if="tab.id === 'ip-risk'"
            :notice-id="NEW_FEATURE_NOTICES.ipRiskManagedWhitelist"
            :user-id="auth.user?.id"
          />
          <NewFeatureBadge
            v-if="tab.id === 'audit'"
            :notice-id="NEW_FEATURE_NOTICES.ipRiskAccessRecords"
            :user-id="auth.user?.id"
          />
          <NewFeatureBadge
            v-if="tab.id === 'key-risk'"
            :notice-id="NEW_FEATURE_NOTICES.keyRisk"
            :user-id="auth.user?.id"
          />
        </div>
      </div>

      <div v-if="activeTab === 'audit'" class="flex flex-wrap items-center gap-2" role="tablist">
        <button
          type="button"
          role="tab"
          class="rounded-lg px-3 py-1.5 text-xs font-medium transition-colors"
          :class="auditSubView === 'records'
            ? 'bg-gray-900 text-white dark:bg-gray-100 dark:text-gray-900'
            : 'bg-gray-100 text-gray-600 hover:bg-gray-200 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'"
          :aria-selected="auditSubView === 'records'"
          data-test="risk-audit-sub-records"
          @click="selectAuditView('records')"
        >
          {{ t('admin.riskDistill.center.tabs.auditRecords') }}
        </button>
        <button
          type="button"
          role="tab"
          class="rounded-lg px-3 py-1.5 text-xs font-medium transition-colors"
          :class="auditSubView === 'sources'
            ? 'bg-gray-900 text-white dark:bg-gray-100 dark:text-gray-900'
            : 'bg-gray-100 text-gray-600 hover:bg-gray-200 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'"
          :aria-selected="auditSubView === 'sources'"
          data-test="risk-audit-sub-sources"
          @click="selectAuditView('sources')"
        >
          {{ t('admin.riskDistill.center.tabs.auditSources') }}
        </button>
      </div>

      <KeepAlive>
        <JevModerationPanel v-if="activeTab === 'jev'" />
        <ContentModerationPanel v-else-if="activeTab === 'moderation'" />
        <RiskDistillPanel v-else-if="activeTab === 'distill'" />
        <GroupAntiDistillationPanel v-else-if="activeTab === 'behavior'" :admin-id="auth.user?.id" />
        <IPRiskSettings
          v-else-if="activeTab === 'ip-risk' || (activeTab === 'audit' && auditSubView === 'records')"
          expanded
          :view="activeTab === 'audit' ? 'records' : 'config'"
          :admin-id="auth.user?.id"
        />
        <IPAuditPanel
          v-else-if="activeTab === 'audit' && auditSubView === 'sources'"
          class="card px-4 sm:px-6 lg:px-8"
          @configure="selectTab('ip-risk')"
        />
        <KeyRiskPanel
          v-else
          :admin-id="auth.user?.id"
          @configure="selectTab('ip-risk')"
        />
      </KeepAlive>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import JevModerationPanel from '@/components/admin/JevModerationPanel.vue'
import RiskDistillPanel from '@/components/admin/RiskDistillPanel.vue'
import ContentModerationPanel from '@/components/admin/ContentModerationPanel.vue'
import GroupAntiDistillationPanel from '@/components/admin/GroupAntiDistillationPanel.vue'
import NewFeatureBadge from '@/components/common/NewFeatureBadge.vue'
import { NEW_FEATURE_NOTICES } from '@/constants/newFeatureNotices'
import { useAuthStore } from '@/stores/auth'
import IPRiskSettings from '@/features/ip-risk/IPRiskSettings.vue'
import IPAuditPanel from '@/features/ip-audit/IPAuditPanel.vue'
import KeyRiskPanel from '@/features/ip-audit/KeyRiskPanel.vue'

type RiskCenterTab = 'jev' | 'moderation' | 'distill' | 'behavior' | 'ip-risk' | 'audit' | 'key-risk'
type AuditSubView = 'records' | 'sources'

const { t } = useI18n()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const activeTab = computed<RiskCenterTab>(() => {
  const raw = typeof route.query.tab === 'string' ? route.query.tab : ''
  if (raw === 'moderation' || raw === 'content') return 'moderation'
  if (raw === 'distill') return 'distill'
  if (raw === 'behavior') return 'behavior'
  if (raw === 'ip-risk' || raw === 'config' || route.hash === '#ip-risk-settings') return 'ip-risk'
  if (raw === 'audit' || raw === 'records' || raw === 'sources') return 'audit'
  if (raw === 'key-risk' || raw === 'keys') return 'key-risk'
  return 'jev'
})

const auditSubView = computed<AuditSubView>(() => {
  const rawTab = typeof route.query.tab === 'string' ? route.query.tab : ''
  const rawView = typeof route.query.view === 'string' ? route.query.view : ''
  if (rawTab === 'sources' || rawView === 'sources') return 'sources'
  return 'records'
})

const tabs = computed(() => [
  { id: 'jev' as const, label: t('admin.riskDistill.center.tabs.jev') },
  { id: 'moderation' as const, label: t('admin.riskDistill.center.tabs.moderation') },
  { id: 'distill' as const, label: t('admin.riskDistill.center.tabs.distill') },
  { id: 'behavior' as const, label: t('admin.riskDistill.center.tabs.behavior') },
  { id: 'ip-risk' as const, label: t('admin.riskDistill.center.tabs.ipRisk') },
  { id: 'audit' as const, label: t('admin.riskDistill.center.tabs.audit') },
  { id: 'key-risk' as const, label: t('admin.riskDistill.center.tabs.keyRisk') },
])

function selectTab(tab: RiskCenterTab) {
  const nextQuery: Record<string, string | null | (string | null)[]> = { ...route.query, tab }
  if (tab !== 'audit') {
    delete nextQuery.view
  } else if (!nextQuery.view) {
    nextQuery.view = auditSubView.value
  }
  void router.push({
    query: nextQuery,
    hash: tab === 'ip-risk' ? '#ip-risk-settings' : '',
  })
}

function selectAuditView(view: AuditSubView) {
  void router.push({
    query: { ...route.query, tab: 'audit', view },
    hash: '',
  })
}

function onTabKeydown(event: KeyboardEvent, tab: RiskCenterTab) {
  const index = tabs.value.findIndex(item => item.id === tab)
  const offset = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0
  if (!offset && event.key !== 'Home' && event.key !== 'End') return
  event.preventDefault()
  const next =
    event.key === 'Home'
      ? 0
      : event.key === 'End'
        ? tabs.value.length - 1
        : (index + offset + tabs.value.length) % tabs.value.length
  const target = tabs.value[next]!
  const tablist = (event.currentTarget as HTMLElement).closest('[role="tablist"]')
  tablist?.querySelector<HTMLButtonElement>(`[data-test="risk-center-tab-${target.id}"]`)?.focus()
  selectTab(target.id)
}
</script>
