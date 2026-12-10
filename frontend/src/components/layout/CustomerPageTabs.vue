<template>
  <nav v-if="tabs.length" class="customer-page-tabs studio-subnav" data-customer-page-tabs :aria-label="t('nav.relatedPages')">
    <RouterLink
      v-for="tab in tabs"
      :key="tab.path"
      :to="tab.path"
      class="studio-subnav__tab"
      :aria-current="isCurrent(tab.path) ? 'page' : undefined"
    >
      <span>{{ t(tab.labelKey) }}</span>
      <Icon v-if="tab.standalone" name="externalLink" size="xs" aria-hidden="true" />
    </RouterLink>
  </nav>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useCustomerPageTabs } from '@/features/customer-console/navGroups'

const { t } = useI18n()
const route = useRoute()
const tabs = useCustomerPageTabs()
const isCurrent = (path: string) => route.path === path || route.path.startsWith(path + '/')
</script>

<style scoped>
.studio-subnav {
  display: inline-flex;
  flex-wrap: nowrap;
  align-items: center;
  width: fit-content;
  max-width: 100%;
  margin-bottom: 20px;
  padding: 4px;
  gap: 4px;
  overflow-x: auto;
  border: 1px solid var(--studio-line-strong, #c9cabf);
  border-radius: 999px;
  background: var(--studio-soft, #f7f7f2);
}

.studio-subnav__tab {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 6px;
  height: 33px;
  padding: 0 15px;
  border-radius: 999px;
  font-size: 13px;
  font-weight: 550;
  color: var(--studio-ink-muted, #727469);
  white-space: nowrap;
  transition: background-color 0.16s ease, color 0.16s ease, transform 0.16s cubic-bezier(0.2, 0.75, 0.25, 1);
}

.studio-subnav__tab:hover {
  color: var(--studio-ink, #20211d);
}

.studio-subnav__tab[aria-current="page"] {
  background: var(--studio-ink, #20211d);
  color: var(--studio-on-ink, #f7f7f0);
  font-weight: 600;
}
</style>
