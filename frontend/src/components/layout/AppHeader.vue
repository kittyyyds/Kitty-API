<template>
  <header
    class="kitty-studio-header sticky top-0 z-30"
    data-console-header
  >
    <div class="app-header-shell px-2 sm:px-4 md:px-6">
      <!-- Full-window brand bar; independent of the sidebar/content width. -->
      <div class="flex min-w-0 items-center gap-2 sm:gap-3">
        <button
          @click="toggleMobileSidebar"
          data-mobile-menu-toggle
          class="kitty-topbar-sidebar-btn lg:hidden"
          :aria-label="t('common.toggleMenu')"
        >
          <StudioIcon name="menu" size="sm" />
        </button>

        <button
          type="button"
          @click="toggleDesktopSidebar"
          class="kitty-topbar-sidebar-btn hidden lg:inline-flex"
          :aria-label="t('common.toggleMenu')"
          :title="t('common.toggleMenu')"
        >
          <StudioIcon name="menu" size="sm" />
        </button>

        <router-link to="/dashboard" class="studio-header-brand" aria-label="返回工作台">
          <BrandWordmark :name="appStore.siteName" :logo="appStore.brandLogoUrl" size="sm" />
        </router-link>

        <span v-if="!isCustomer" class="studio-header-context truncate">{{ pageTitle }}</span>
      </div>

      <!-- Right: Docs + Language + Subscriptions + Balance + User Dropdown -->
      <div class="app-header-controls flex min-w-0 items-center justify-end gap-2 2xl:gap-3" data-console-header-actions>
        <div v-if="user && !isCustomer" class="customer-header-primary-actions">
          <CommunityHeaderButton class="studio-header-community" />
          <AnnouncementBell />
          <button
            type="button"
            class="kitty-topbar-icon-pill kitty-admin-theme-btn"
            :title="themeSwitchLabel"
            :aria-label="themeSwitchLabel"
            @click="toggleTheme"
          >
            <StudioIcon :name="isDark ? 'sun' : 'moon'" size="sm" />
          </button>
        </div>

        <a
          v-if="!isCustomer && docUrl"
          :href="docUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="hidden items-center gap-1.5 whitespace-nowrap rounded-lg px-2.5 py-1.5 text-sm font-medium text-gray-600 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white sm:flex"
        >
          <StudioIcon name="book" size="sm" />
          <span class="hidden 2xl:inline">{{ t('nav.docs') }}</span>
        </a>

        <!-- Customers already have a pricing shortcut in their toolbar. -->
        <router-link
          v-if="user && !isCustomer && modelPlazaEnabled"
          data-studio-pricing-link
          :to="{ path: '/model-plaza', query: { embedded: '1' } }"
          :title="t('nav.modelPlaza')"
          :aria-label="t('nav.modelPlaza')"
          class="flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-sm font-medium text-gray-600 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
        >
          <StudioIcon name="grid" size="sm" />
          <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
        </router-link>

        <div v-if="isCustomer" class="console-header-tools">
          <AnnouncementBell />
        </div>

        <button v-if="isCustomer" type="button" class="kitty-theme-pill-btn kitty-topbar-icon-pill" @click="toggleTheme" :aria-label="themeSwitchLabel" :title="themeSwitchLabel"><StudioIcon :name="isDark ? 'sun' : 'moon'" size="sm" /></button>
        <!-- Language Switcher -->
        <LocaleSwitcher class="studio-header-locale" />

        <!-- Subscription Progress (for users with active subscriptions; not mounted at all when the feature is off) -->
        <SubscriptionProgressMini class="studio-header-subscription" v-if="user && !isCustomer && subscriptionFeatureEnabled" />

        <!-- Balance Display -->
        <div
          v-if="user"
          class="kitty-balance-pill group relative hidden items-center gap-2 rounded-xl bg-primary-50 px-3 py-1.5 dark:bg-primary-900/20 sm:flex"
        >
          <StudioIcon name="wallet" size="sm" />
          <span class="text-sm font-semibold text-primary-700 dark:text-primary-300">
            {{ formatHeaderMoney(availableBalance) }}
          </span>
          <span
            v-if="frozenBalance > 0"
            class="rounded-full bg-amber-100 px-1.5 py-0.5 text-xs font-medium text-amber-700 dark:bg-amber-900/40 dark:text-amber-200"
          >
            {{ balanceFrozenLabel }}
          </span>
          <div
            class="pointer-events-none absolute right-0 top-full mt-2 hidden w-56 rounded-lg border border-gray-200 bg-white p-3 text-xs shadow-lg group-hover:block dark:border-dark-700 dark:bg-dark-800"
          >
            <div class="flex items-center justify-between">
              <span class="text-gray-500 dark:text-dark-400">{{ balanceAvailableText }}</span>
              <span class="font-medium text-gray-900 dark:text-white">{{ formatHeaderMoney(availableBalance) }}</span>
            </div>
            <div class="mt-2 flex items-center justify-between">
              <span class="text-gray-500 dark:text-dark-400">{{ balanceFrozenText }}</span>
              <span class="font-medium text-amber-700 dark:text-amber-200">{{ formatHeaderMoney(frozenBalance) }}</span>
            </div>
            <div class="mt-2 border-t border-gray-100 pt-2 dark:border-dark-700">
              <div class="flex items-center justify-between">
                <span class="text-gray-500 dark:text-dark-400">{{ balanceTotalText }}</span>
                <span class="font-semibold text-gray-900 dark:text-white">{{ formatHeaderMoney(totalBalance) }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- User Dropdown -->
        <div v-if="user" class="relative" ref="dropdownRef">
          <button
            @click="toggleDropdown"
            class="flex items-center gap-2 rounded-xl p-1.5 transition-colors hover:bg-gray-100 dark:hover:bg-dark-800"
            :aria-label="t('common.userMenu')"
            :aria-expanded="dropdownOpen"
            @keydown.esc.stop="dismissDropdown"
          >
            <div class="console-user-avatar flex h-8 w-8 items-center justify-center overflow-hidden rounded-xl bg-gradient-to-br from-primary-500 to-primary-600 text-sm font-medium text-white shadow-sm">
              <img
                v-if="avatarUrl"
                :src="avatarUrl"
                :alt="displayName"
                class="h-full w-full object-cover"
              >
              <StudioIcon v-else name="user" />
            </div>
            <div class="hidden text-left" :class="isCustomer ? 'xl:block' : 'md:block'">
              <div class="text-sm font-medium text-gray-900 dark:text-white">
                {{ displayName }}
              </div>
              <div class="truncate text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.users.roles.' + user.role) }}
              </div>
            </div>
            <StudioIcon name="chevronDown" size="sm" class="hidden text-gray-400 md:block" />
          </button>

          <!-- Dropdown Menu -->
          <transition name="dropdown">
            <div v-if="dropdownOpen" class="dropdown right-0 mt-2 w-56" @keydown.esc.stop="dismissDropdown">
              <!-- User Info -->
              <div class="border-b border-gray-100 px-4 py-3 dark:border-dark-700">
                <div class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ displayName }}
                </div>
                <div class="truncate text-xs text-gray-500 dark:text-dark-400">{{ user.email }}</div>
              </div>

              <!-- Balance (mobile only) -->
              <div class="border-b border-gray-100 px-4 py-2 dark:border-dark-700 sm:hidden">
                <div class="truncate text-xs text-gray-500 dark:text-dark-400">
                  {{ t('common.balance') }}
                </div>
                <div class="text-sm font-semibold text-primary-600 dark:text-primary-400">
                  {{ formatHeaderMoney(availableBalance) }}
                </div>
                <div v-if="frozenBalance > 0" class="mt-1 text-xs text-amber-600 dark:text-amber-300">
                  {{ balanceFrozenText }} {{ formatHeaderMoney(frozenBalance) }}
                </div>
              </div>

              <div class="py-1">
                <router-link
                  v-if="authStore.isAdmin"
                  :to="isCustomer ? '/admin/dashboard' : '/dashboard'"
                  class="dropdown-item"
                  @click="closeDropdown"
                >
                  <StudioIcon name="grid" size="sm" />
                  {{ isCustomer ? '进入管理后台' : '返回用户前台' }}
                </router-link>
                <router-link to="/profile" @click="closeDropdown" class="dropdown-item">
                  <StudioIcon name="user" size="sm" />
                  {{ t('nav.profile') }}
                </router-link>

                <router-link to="/keys" @click="closeDropdown" class="dropdown-item">
                  <StudioIcon name="key" size="sm" />
                  {{ t('nav.apiKeys') }}
                </router-link>

                <template v-if="isCustomer">
                  <router-link to="/custom/billing-rules" class="dropdown-item" @click="closeDropdown">
                    <StudioIcon name="dollar" size="sm" />
                    {{ t('nav.billingRules') }}
                  </router-link>
                  <router-link v-if="subscriptionFeatureEnabled" to="/subscriptions" class="dropdown-item" @click="closeDropdown">
                    <StudioIcon name="creditCard" size="sm" />
                    {{ t('nav.subscriptions') }}
                  </router-link>
                  <div class="studio-account-tools">
                    <CommunityHeaderButton />
                    <LocaleSwitcher />
                  </div>
                </template>

                <a
                  v-if="authStore.isAdmin"
                  href="https://github.com/Wei-Shaw/sub2api"
                  target="_blank"
                  rel="noopener noreferrer"
                  @click="closeDropdown"
                  class="dropdown-item"
                >
                  <svg class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
                    <path
                      fill-rule="evenodd"
                      clip-rule="evenodd"
                      d="M12 2C6.477 2 2 6.477 2 12c0 4.42 2.865 8.17 6.839 9.49.5.092.682-.217.682-.482 0-.237-.008-.866-.013-1.7-2.782.604-3.369-1.34-3.369-1.34-.454-1.156-1.11-1.464-1.11-1.464-.908-.62.069-.608.069-.608 1.003.07 1.531 1.03 1.531 1.03.892 1.529 2.341 1.087 2.91.831.092-.646.35-1.086.636-1.336-2.22-.253-4.555-1.11-4.555-4.943 0-1.091.39-1.984 1.029-2.683-.103-.253-.446-1.27.098-2.647 0 0 .84-.269 2.75 1.025A9.578 9.578 0 0112 6.836c.85.004 1.705.114 2.504.336 1.909-1.294 2.747-1.025 2.747-1.025.546 1.377.203 2.394.1 2.647.64.699 1.028 1.592 1.028 2.683 0 3.842-2.339 4.687-4.566 4.935.359.309.678.919.678 1.852 0 1.336-.012 2.415-.012 2.743 0 .267.18.578.688.48C19.138 20.167 22 16.418 22 12c0-5.523-4.477-10-10-10z"
                    />
                  </svg>
                  {{ t('nav.github') }}
                </a>

              </div>

              <!-- Contact Support (only show if configured) -->
              <div
                v-if="contactInfo"
                class="border-t border-gray-100 px-4 py-2.5 dark:border-dark-700"
              >
                <div class="flex items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
                  <StudioIcon name="chat" size="sm" />
                  <span>{{ t('common.contactSupport') }}:</span>
                  <span class="font-medium text-gray-700 dark:text-gray-300">{{
                    contactInfo
                  }}</span>
                </div>
              </div>

              <div v-if="showOnboardingButton" class="border-t border-gray-100 py-1 dark:border-dark-700">
                <button @click="handleReplayGuide" class="dropdown-item w-full">
                  <StudioIcon name="help" size="sm" />
                  {{ $t('onboarding.restartTour') }}
                </button>
              </div>

              <div class="border-t border-gray-100 py-1 dark:border-dark-700">
                <button
                  @click="handleLogout"
                  class="dropdown-item w-full text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20"
                >
                  <StudioIcon name="logout" size="sm" />
                  {{ t('nav.logout') }}
                </button>
              </div>
            </div>
          </transition>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import { userDisplayName } from '@/utils/userDisplayName'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import SubscriptionProgressMini from '@/components/common/SubscriptionProgressMini.vue'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import CommunityHeaderButton from './CommunityHeaderButton.vue'
import StudioIcon from '@/components/icons/StudioIcon.vue'
import BrandWordmark from '@/components/common/BrandWordmark.vue'
import { sanitizeUrl } from '@/utils/url'
import { useTheme } from '@/composables/useTheme'
import { getNativeFeature } from '@/features/customer-console/nativeFeatureRegistry'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveRouteMetaKeys } from '@/router/title'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import { getCustomMenuLabel } from '@/utils/customMenu'

const router = useRouter()
const route = useRoute()
const { t, locale } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const onboardingStore = useOnboardingStore()

const user = computed(() => authStore.user)
const isCustomer = computed(() => !route.path.startsWith('/admin'))
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const dropdownOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const contactInfo = computed(() => appStore.contactInfo)
const docUrl = computed(() => sanitizeUrl(appStore.docUrl))
const avatarUrl = computed(() => user.value?.avatar_url?.trim() || '')
const availableBalance = computed(() => Number(user.value?.balance || 0))
const frozenBalance = computed(() => Number(user.value?.frozen_balance || 0))
const totalBalance = computed(() => availableBalance.value + frozenBalance.value)
const balanceAvailableText = computed(() => t('common.availableBalance'))
const balanceFrozenText = computed(() => t('common.frozenBalance'))
const balanceTotalText = computed(() => t('common.totalBalance'))
const balanceFrozenLabel = computed(() => `${balanceFrozenText.value} ${formatHeaderMoney(frozenBalance.value)}`)

// 只在标准模式的管理员下显示新手引导按钮
const showOnboardingButton = computed(() => {
  return !authStore.isSimpleMode && authStore.isAdmin
})


const displayName = computed(() => userDisplayName(user.value))

const nativeFeature = computed(() => (
  route.name === 'CustomPage' ? getNativeFeature(route.params.id) : null
))
// 订阅功能关闭时不挂载顶栏订阅徽章（组件 onMounted 会拉取订阅接口）。
const subscriptionFeatureEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))

// /purchase 的标题/描述随站点计费模式切换，与 document.title 共用同一解析。
const routeMetaKeys = computed(() => resolveRouteMetaKeys(route, {
  billingMode: resolveSiteBillingMode(appStore.cachedPublicSettings),
}))

const pageTitle = computed(() => {
  if (nativeFeature.value) {
    const translated = t(nativeFeature.value.labelKey)
    return translated === nativeFeature.value.labelKey
      ? nativeFeature.value.fallbackLabel
      : translated
  }
  // For custom pages, use the menu item's label instead of generic "自定义页面"
  if (route.name === 'CustomPage') {
    const id = route.params.id as string
    const publicItems = appStore.cachedPublicSettings?.custom_menu_items ?? []
    const menuItem = publicItems.find((item) => item.id === id)
      ?? (authStore.isAdmin ? adminSettingsStore.customMenuItems.find((item) => item.id === id) : undefined)
    if (menuItem) return getCustomMenuLabel(menuItem, locale.value)
  }
  const titleKey = routeMetaKeys.value.titleKey
  if (titleKey) {
    return t(titleKey)
  }
  return (route.meta.title as string) || ''
})


const { isDark, toggleTheme } = useTheme()
const themeSwitchLabel = computed(() => t(isDark.value ? 'home.switchToLight' : 'home.switchToDark'))
function toggleDesktopSidebar() {
  if (typeof appStore.toggleSidebar === 'function') appStore.toggleSidebar()
}
function toggleMobileSidebar() {
  appStore.toggleMobileSidebar()
}

function toggleDropdown() {
  dropdownOpen.value = !dropdownOpen.value
}

function closeDropdown() {
  dropdownOpen.value = false
}

function dismissDropdown() {
  if (!dropdownOpen.value) return
  closeDropdown()
  dropdownRef.value?.querySelector('button')?.focus()
}

async function handleLogout() {
  closeDropdown()
  try {
    await authStore.logout()
  } catch (error) {
    // Ignore logout errors - still redirect to login
    console.error('Logout error:', error)
  }
  await router.push('/login')
}

function handleReplayGuide() {
  closeDropdown()
  onboardingStore.replay()
}

function formatHeaderMoney(value: number) {
  if (!Number.isFinite(value)) return '$0.00'
  return `$${value.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    closeDropdown()
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.app-header-shell {
  display: flex;
  min-height: 3.625rem;
  align-items: center;
  gap: 0.5rem;
}

.app-header-customer-toolbar {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.375rem;
  margin-left: auto;
}

.app-header-controls {
  margin-left: auto;
}

.app-header-customer-toolbar + .app-header-controls {
  margin-left: 0;
}

.customer-header-primary-actions {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
}

.app-header-getting-started {
  display: inline-flex;
  min-height: 2.25rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  gap: 0.375rem;
  border: 1px solid #087f8c;
  border-left-width: 3px;
  border-radius: 6px;
  padding: 0 0.7rem;
  color: #075e68;
  background: rgba(8, 127, 140, 0.12);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.22), 0 0 14px rgba(8, 127, 140, 0.12);
  font-size: 0.8125rem;
  font-weight: 800;
  white-space: nowrap;
  transition: transform 0.18s ease, background-color 0.18s ease, box-shadow 0.18s ease;
}

.app-header-getting-started:hover,
.app-header-getting-started:focus-visible {
  color: #075e68;
  background: rgba(8, 127, 140, 0.17);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.32), 0 5px 16px rgba(8, 127, 140, 0.14);
  transform: translateY(-1px);
}

.app-header-getting-started:focus-visible {
  outline: 2px solid rgba(8, 127, 140, 0.45);
  outline-offset: 2px;
}

:global(.dark) .app-header-getting-started {
  color: #65cbd5;
  background: rgba(8, 127, 140, 0.16);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.06), 0 0 15px rgba(8, 127, 140, 0.12);
}

@media (max-width: 1199px) {
  .app-header-shell {
    flex-wrap: wrap;
    padding-top: 0.5rem;
    padding-bottom: 0.5rem;
  }

  .app-header-customer-toolbar {
    order: 3;
    flex: 0 0 100%;
    flex-wrap: wrap;
    justify-content: center;
    margin-left: 0;
  }

  .app-header-controls,
  .app-header-customer-toolbar + .app-header-controls {
    margin-left: auto;
  }
}

@media (max-width: 767px) {
  .app-header-customer-toolbar {
    align-items: flex-start;
  }

  .app-header-controls {
    gap: 0.375rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .app-header-getting-started {
    transition: none;
  }
}

.dropdown-enter-active,
.dropdown-leave-active {
  transition: all 0.2s ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: scale(0.95) translateY(-4px);
}
</style>
