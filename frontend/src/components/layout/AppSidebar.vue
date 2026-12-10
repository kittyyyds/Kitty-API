<template>
  <aside
    class="sidebar kitty-console-sidebar"
    :data-mobile-open="mobileOpen"
    :class="[
      showAdminSidebar ? (sidebarCollapsed ? 'w-[68px]' : 'w-[230px]') : (sidebarCollapsed ? 'w-[72px]' : 'w-64'),
      { '-translate-x-full lg:translate-x-0': !mobileOpen, 'is-collapsed': sidebarCollapsed }
    ]"
  >
    <div class="studio-sidebar-directory" :class="{ 'is-collapsed': sidebarCollapsed }">
      <span v-if="!sidebarCollapsed">{{ showAdminSidebar ? '管理目录' : '目录' }}</span>
      <span v-else aria-label="目录" class="studio-sidebar-directory__collapsed">⌘</span>
      <span v-if="!sidebarCollapsed" class="studio-sidebar-directory__caption">{{ showAdminSidebar ? 'ADMIN' : 'WORKSPACE' }}</span>
    </div>
    <!-- Brand remains available inside the mobile drawer. -->
    <div class="sidebar-header" :class="{ 'sidebar-header-collapsed': sidebarCollapsed }">
      <router-link
        :to="homePath"
        class="sidebar-logo kitty-sidebar-mark flex h-9 w-9 items-center justify-center overflow-hidden rounded-xl transition-transform hover:scale-105"
        @click="handleMenuItemClick(homePath)"
      >
        <img v-if="settingsLoaded && isCustomExternalLogo" :src="siteLogo" alt="Logo" class="h-full w-full object-contain" />
        <img v-else src="/logo.svg" alt="" class="h-7 w-7" />
      </router-link>
      <div class="sidebar-brand" :class="{ 'sidebar-brand-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">
        <router-link
          :to="homePath"
          class="sidebar-brand-title kitty-sidebar-wordmark"
          @click="handleMenuItemClick(homePath)"
        >
          <span>{{ displaySiteName }}</span><sup class="kitty-sidebar-reg">®</sup>
        </router-link>
        <VersionBadge v-if="showAdminSidebar" :version="siteVersion" release-reminder-only />
        <span v-else class="kitty-sidebar-sub">KITTY STUDIO · RELAY</span>
      </div>
    </div>

    <FeatureSearch :items="searchNavItems" :collapsed="sidebarCollapsed" @navigate="handleMenuItemClick" />

    <div v-if="showAdminSidebar && !sidebarCollapsed" class="px-3 pb-2">
      <router-link
        :to="showAdminSidebar ? '/dashboard' : '/admin/dashboard'"
        class="kitty-sidebar-switch-banner"
        @click="handleMenuItemClick(showAdminSidebar ? '/dashboard' : '/admin/dashboard')"
      >
        <span>{{ showAdminSidebar ? '返回用户前台' : '进入管理后台' }}</span>
        <span aria-hidden="true">↗</span>
      </router-link>
    </div>

    <!-- Navigation -->
    <nav ref="sidebarNavRef" class="sidebar-nav scrollbar-hide" :class="{ 'has-active-pill': indicatorVisible }">
      <!-- Admin View: Admin menu first, then personal menu -->
      <template v-if="showAdminSidebar">
        <!-- Admin Section -->
        <div class="sidebar-section">
          <template v-for="item in adminNavItems" :key="item.path">
            <!-- Collapsible group (has children) -->
            <template v-if="item.children?.length">
              <button
                type="button"
                class="sidebar-link mb-1 w-full"
                :class="{
                  'sidebar-link-active': isGroupActive(item) && !isGroupExpanded(item),
                  'sidebar-link-collapsed': sidebarCollapsed
                }"
                :title="sidebarCollapsed ? item.label : undefined"
                @click="handleGroupClick(item)"
              >
                <component :is="item.icon" class="h-5 w-5 flex-shrink-0" />
                <span
                  class="sidebar-label sidebar-label-flex"
                  :class="{ 'sidebar-label-collapsed': sidebarCollapsed }"
                  :aria-hidden="sidebarCollapsed ? 'true' : 'false'"
                >
                  <span class="min-w-0 truncate">{{ item.label }}</span>
                  <ChevronDownIcon
                    class="h-4 w-4 flex-shrink-0 transition-transform duration-200"
                    :class="isGroupExpanded(item) ? 'rotate-180' : ''"
                  />
                </span>
              </button>
              <!-- Children -->
              <div v-if="!sidebarCollapsed && isGroupExpanded(item)" class="mb-1 ml-4 border-l border-gray-200 pl-2 dark:border-dark-600">
                <router-link
                  v-for="child in item.children"
                  :key="child.path"
                  :to="child.path"
                  class="sidebar-link mb-0.5 py-1.5 text-sm"
                  :class="{ 'sidebar-link-active': route.path === child.path }"
                  @click="handleMenuItemClick(child.path)"
                >
                  <component :is="child.icon" class="h-4 w-4 flex-shrink-0" />
                  <span>{{ child.label }}</span>
                </router-link>
              </div>
            </template>
            <!-- Normal item (no children) -->
            <router-link
              v-else
              :to="item.path"
              class="sidebar-link mb-1"
              :class="{ 'sidebar-link-active': isActive(item.path), 'sidebar-link-collapsed': sidebarCollapsed }"
              :title="sidebarCollapsed ? item.label : undefined"
              :id="
                item.path === '/admin/accounts'
                  ? 'sidebar-channel-manage'
                  : item.path === '/admin/groups'
                    ? 'sidebar-group-manage'
                    : item.path === '/admin/redeem'
                      ? 'sidebar-wallet'
                      : undefined
              "
              @click="handleMenuItemClick(item.path)"
            >
              <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
              <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
              <span class="sidebar-label sidebar-label-with-badge" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'"><span class="sidebar-label-text">{{ item.label }}</span><span v-if="item.badge && !sidebarCollapsed" class="sidebar-promo-badge" :class="'sidebar-promo-badge-' + item.badge.tone" :data-sidebar-promo="item.badge.tone">{{ item.badge.label }}</span></span>
              <span v-if="navBadge(item)" class="sidebar-nav-badge" :class="{ 'sidebar-nav-badge-collapsed': sidebarCollapsed }" data-testid="sidebar-nav-badge">{{ sidebarCollapsed ? '' : navBadgeText(item) }}</span>
            </router-link>
          </template>
        </div>

        <!-- Personal Section for Admin (hidden in simple mode) -->
        <div v-if="!authStore.isSimpleMode" class="sidebar-section">
          <div class="sidebar-section-title" :class="{ 'sidebar-section-title-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">
            <span class="sidebar-section-title-text" :class="{ 'sidebar-section-title-text-collapsed': sidebarCollapsed }">
              {{ t('nav.myAccount') }}
            </span>
          </div>

          <router-link
            v-for="item in personalNavItems"
            :key="item.path"
            :to="item.path === '/creative-canvas' ? canvasUrl : item.path"
            :target="item.path === '/creative-canvas' ? '_blank' : undefined"
            :rel="item.path === '/creative-canvas' ? 'noopener noreferrer' : undefined"
            class="sidebar-link mb-1"
            :class="{ 'sidebar-link-active': isActive(item.path), 'sidebar-link-collapsed': sidebarCollapsed }"
            :title="sidebarCollapsed ? item.label : undefined"
            :data-tour="item.path === '/keys' ? 'sidebar-my-keys' : undefined"
            @click="handleMenuItemClick(item.path)"
          >
            <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
            <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
            <span class="sidebar-label sidebar-label-with-badge" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'"><span class="sidebar-label-text">{{ item.label }}</span><span v-if="item.badge && !sidebarCollapsed" class="sidebar-promo-badge" :class="'sidebar-promo-badge-' + item.badge.tone" :data-sidebar-promo="item.badge.tone">{{ item.badge.label }}</span></span>
            <span v-if="navBadge(item)" class="sidebar-nav-badge" :class="{ 'sidebar-nav-badge-collapsed': sidebarCollapsed }" data-testid="sidebar-nav-badge">{{ sidebarCollapsed ? '' : navBadgeText(item) }}</span>
          </router-link>
        </div>
      </template>

      <!-- Regular User View -->
      <template v-else-if="!appStore.backendModeEnabled">
        <section v-for="section in customerNavSections" :key="section.id" class="sidebar-section" :data-customer-section="section.id"
          :style="{ '--kc-nav-rows': section.items.length + (section.id === 'other' ? sidebarContacts.length : 0) }">
          <div v-if="section.label" class="sidebar-category" :class="{ 'sidebar-category-collapsed': sidebarCollapsed }" :title="sidebarCollapsed ? section.label : undefined">
            <component v-if="sidebarCollapsed" :is="section.icon" class="h-5 w-5" />
            <span v-else>{{ section.label }}</span>
          </div>
          <div :id="`sidebar-category-${section.id}`">
          <router-link v-for="item in section.items" :key="item.path" :to="item.path === '/creative-canvas' ? canvasUrl : item.path"
            :target="item.path === '/creative-canvas' ? '_blank' : undefined"
            :rel="item.path === '/creative-canvas' ? 'noopener noreferrer' : undefined"
            class="sidebar-link mb-1"
            :class="{ 'sidebar-link-active': (item.activePaths ?? [item.path]).some(isActive), 'sidebar-link-collapsed': sidebarCollapsed }"
            :title="sidebarCollapsed ? item.label : undefined" :aria-label="item.label"
            :data-tour="item.path === '/keys' ? 'sidebar-my-keys' : undefined" @click="handleMenuItemClick(item.path)">
            <span v-if="item.iconSvg" class="h-5 w-5 flex-shrink-0 sidebar-svg-icon" v-html="sanitizeSvg(item.iconSvg)"></span>
            <component v-else :is="item.icon" class="h-5 w-5 flex-shrink-0" />
            <span class="sidebar-label sidebar-label-with-badge" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'"><span class="sidebar-label-text">{{ item.label }}</span><span v-if="item.badge && !sidebarCollapsed" class="sidebar-promo-badge" :class="'sidebar-promo-badge-' + item.badge.tone" :data-sidebar-promo="item.badge.tone">{{ item.badge.label }}</span></span>
            <span v-if="navBadge(item)" class="sidebar-nav-badge" :class="{ 'sidebar-nav-badge-collapsed': sidebarCollapsed }" data-testid="sidebar-nav-badge">{{ sidebarCollapsed ? '' : navBadgeText(item) }}</span>
          </router-link>
          <template v-if="section.id === 'other'">
            <button v-for="contact in sidebarContacts" :key="contact.id" class="sidebar-link mb-1 w-full" type="button"
              :class="{ 'sidebar-link-collapsed': sidebarCollapsed }" :title="sidebarCollapsed ? contact.label : undefined"
              :aria-label="contact.label" aria-haspopup="dialog" @click="openContact(contact.tab)">
              <component :is="contact.icon" class="h-5 w-5 flex-shrink-0" />
              <span class="sidebar-label" :class="{ 'sidebar-label-collapsed': sidebarCollapsed }" :aria-hidden="sidebarCollapsed ? 'true' : 'false'">{{ contact.label }}</span>
            </button>
          </template>
          </div>
        </section>
      </template>
      <span
        data-sidebar-active-pill
        aria-hidden="true"
        class="studio-sidebar-active-pill"
        :class="{ 'is-ready': indicatorReady }"
        :style="indicatorStyle"
      ></span>
    </nav>

    <div class="studio-sidebar-dock">
      <button
        type="button"
        class="studio-sidebar-dock__toggle"
        :title="sidebarCollapsed ? t('nav.expand') : t('nav.collapse')"
        :aria-label="sidebarCollapsed ? t('nav.expand') : t('nav.collapse')"
        @click="toggleSidebar"
      >
        <component :is="sidebarCollapsed ? ChevronDoubleRightIcon : ChevronDoubleLeftIcon" class="h-4 w-4" />
      </button>
      <div v-if="!sidebarCollapsed" class="kitty-sidebar-mascot-foot" aria-hidden="true">
        <KittyMascotSvg variant="sleepy" />
      </div>
    </div>
  </aside>

  <CustomerContactDialog v-if="!showAdminSidebar" :show="contactOpen" :initial-tab="contactTab" @close="contactOpen = false" />

  <!-- Mobile Overlay -->
  <transition name="fade">
    <div
      v-if="mobileOpen"
      class="fixed inset-0 z-30 bg-black/50 lg:hidden"
      @click="closeMobile"
    ></div>
  </transition>
</template>

<script setup lang="ts">
import { resolveBrandDisplayName } from '@/utils/branding'
import { computed, h, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSidebarIndicator } from '@/composables/useSidebarIndicator'
import { useI18n } from 'vue-i18n'
import { useAdminSettingsStore, useAppStore, useAuthStore, useOnboardingStore, useSupportTicketStore } from '@/stores'
import VersionBadge from '@/components/common/VersionBadge.vue'
import KittyMascotSvg from '@/components/common/KittyMascotSvg.vue'
import CustomerContactDialog from './CustomerContactDialog.vue'
import FeatureSearch from './FeatureSearch.vue'
import StudioIcon, { type StudioIconName } from '@/components/icons/StudioIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeSvg } from '@/utils/sanitize'
import { FeatureFlags, makeSidebarFlag } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import { getCreativeCanvasUrl } from '@/utils/creativeCanvas'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import {
  NATIVE_CUSTOM_FEATURES,
  isReservedCustomerFeatureId,
  type NativeCustomFeatureId
} from '@/features/customer-console/nativeFeatureRegistry'
import { mergeCustomerNavGroups } from '@/features/customer-console/navGroups'

type SidebarPromoTone = 'hot' | 'deal'
import { getCustomMenuLabel } from '@/utils/customMenu'

interface NavItem {
  path: string
  label: string
  icon: unknown
  iconSvg?: string
  hideInSimpleMode?: boolean
  children?: NavItem[]
  /**
   * When true, the parent item only toggles the expand/collapse state and
   * does NOT navigate to its `path`. The `path` is purely a stable key.
   */
  expandOnly?: boolean
  /**
   * 可选的功能开关 getter。返回 false 时菜单项被隐藏；返回 undefined/true 时显示。
   * 宽容策略（undefined → 显示）避免 public settings 未加载完成时菜单闪烁消失。
   * Getter 里访问的 reactive 来源（store / composable）会被 computed 自动追踪，
   * 开关切换时菜单自动更新。
   */
  featureFlag?: () => boolean | undefined
  badge?: {
    label: string
    tone: SidebarPromoTone
  }
  /** Optional count shown as a red badge (a dot while the sidebar is collapsed). */
  countBadge?: () => number
}

// applyFeatureFlags 递归过滤掉 featureFlag() === false 的节点（含子节点）。
// 使用 `!== false` 宽容语义：undefined（设置未加载）或 true 都视为显示。
function applyFeatureFlags(items: NavItem[]): NavItem[] {
  const out: NavItem[] = []
  for (const item of items) {
    if (item.featureFlag && item.featureFlag() === false) continue
    if (item.children) {
      out.push({ ...item, children: applyFeatureFlags(item.children) })
    } else {
      out.push(item)
    }
  }
  return out
}

const { t, locale } = useI18n()

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const canvasUrl = computed(() => getCreativeCanvasUrl(appStore.siteVersion))
const authStore = useAuthStore()
const onboardingStore = useOnboardingStore()
const adminSettingsStore = useAdminSettingsStore()
const { refreshBatchImageAccess } = useBatchImageAccess()

const sidebarCollapsed = computed(() => appStore.sidebarCollapsed)
const mobileOpen = computed(() => appStore.mobileOpen)
const isAdmin = computed(() => authStore.isAdmin)
const showAdminSidebar = computed(() => isAdmin.value && route.path.startsWith('/admin'))
const sidebarNavRef = ref<HTMLElement | null>(null)
const { indicatorStyle, indicatorReady, indicatorVisible, syncIndicator, rememberIndicator } = useSidebarIndicator(
  sidebarNavRef,
  () => `${showAdminSidebar.value ? 'admin' : 'customer'}:${sidebarCollapsed.value ? 'collapsed' : 'expanded'}`,
)
watch([() => route.fullPath, sidebarCollapsed, showAdminSidebar], () => { void syncIndicator() }, { flush: 'post' })
const contactOpen = ref(false)
const contactTab = ref<'service' | 'after-sales'>('service')
const sidebarContacts = computed(() => [
  { id: 'contact', label: t('nav.contactUs'), icon: ChatIcon, tab: 'service' as const },
])
async function openContact(tab: 'service' | 'after-sales') {
  contactTab.value = tab
  const wasMobileOpen = mobileOpen.value
  appStore.setMobileOpen(false)
  await nextTick()
  // Restore focus to a visible control after the mobile drawer closes.
  if (wasMobileOpen) document.querySelector<HTMLButtonElement>('[data-mobile-menu-toggle]')?.focus()
  contactOpen.value = true
}

const homePath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))

// Per-group expand/collapse overrides. A group with no entry follows the
// automatic behavior (expanded while the active route is one of its children);
// a chevron click records the user's choice, which wins over the automatic
// state so an active group can still be collapsed manually.
const groupExpandOverrides = ref<Map<string, boolean>>(new Map())

// Site settings from appStore (cached, no flicker)
const siteName = computed(() => appStore.siteName)
const siteLogo = computed(() => appStore.brandLogoUrl)
const isCustomExternalLogo = computed(() => Boolean(siteLogo.value && siteLogo.value !== '/logo.svg' && siteLogo.value !== '/relay-mark.svg'))
const displaySiteName = computed(() => resolveBrandDisplayName(siteName.value))
const siteVersion = computed(() => appStore.siteVersion)
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)
function navIcon(name: StudioIconName) {
  return { render: () => h(StudioIcon, { name }) }
}

const OpsMonitoringIcon = navIcon('pulse')
const SupportTicketIcon = navIcon('chat')
const SupportTicketInboxIcon = navIcon('inbox')
const DashboardIcon = navIcon('home')
const KeyIcon = navIcon('key')
const ChatIcon = navIcon('chat')
const ChartIcon = navIcon('chart')
const TestIcon = navIcon('flask')
const GiftIcon = navIcon('gift')
const UserIcon = navIcon('user')
const UsersIcon = navIcon('users')
const FolderIcon = navIcon('folder')
const ChannelIcon = navIcon('channels')
const CreditCardIcon = navIcon('creditCard')
const RechargeSubscriptionIcon = navIcon('recharge')
const GlobeIcon = navIcon('globe')
const ServerIcon = navIcon('server')
const PluginIcon = navIcon('plug')
const BellIcon = navIcon('bell')
const TicketIcon = navIcon('ticket')
const CogIcon = navIcon('settings')
const ChevronDoubleLeftIcon = navIcon('collapse')
const OrderIcon = navIcon('receipt')
const OrderListIcon = navIcon('ledger')
const ChevronDoubleRightIcon = navIcon('expand')
const SignalIcon = navIcon('pulse')
const ShieldIcon = navIcon('shield')
const CurrencyDollarIcon = navIcon('dollar')
const PriceTagIcon = navIcon('price')
const ChevronDownIcon = navIcon('chevronDown')
const InviteIcon = navIcon('invite')
const SubscriptionIcon = navIcon('subscription')
const BookIcon = navIcon('book')
const MCPIcon = { render: () => h(Icon, { name: 'mcp' }) }

// Public-settings flags go through the registry in utils/featureFlags.ts,
// which handles the opt-in vs opt-out fallback when settings haven't loaded
// yet. Admin-only flags (not in public settings) stay inline below.
const flagChannelMonitor = makeSidebarFlag(FeatureFlags.channelMonitor)
const flagPayment = makeSidebarFlag(FeatureFlags.payment)
const flagAvailableChannels = makeSidebarFlag(FeatureFlags.availableChannels)
const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)
const flagMCP = makeSidebarFlag(FeatureFlags.mcp)
const flagCoupons = makeSidebarFlag(FeatureFlags.coupons)

// 购买入口文案随站点计费模式切换：仅充值 → 「充值」，仅订阅 → 「订阅」，否则「充值/订阅」。
const purchaseNavLabel = computed(() => {
  switch (resolveSiteBillingMode(appStore.cachedPublicSettings)) {
    case 'recharge_only':
      return t('nav.recharge')
    case 'subscription_only':
      return t('nav.subscribe')
    default:
      return t('nav.buySubscription')
  }
})
const flagAffiliate = makeSidebarFlag(FeatureFlags.affiliate)
const flagPluginManagement = makeSidebarFlag(FeatureFlags.pluginManagement)
const flagSupportTickets = makeSidebarFlag(FeatureFlags.supportTickets)
// Admins answer tickets from their own menu, so their "my account" list skips it.
const flagUserSupportTickets = () => flagSupportTickets() && !authStore.isAdmin
const supportTicketStore = useSupportTicketStore()
const flagOpsMonitoring = () => adminSettingsStore.opsMonitoringEnabled

const nativeFeatureIcons: Record<NativeCustomFeatureId, unknown> = {
  'billing-rules': PriceTagIcon,
  docs: BookIcon
}

function buildNativeFeatureNavItem(id: NativeCustomFeatureId): NavItem {
  const feature = NATIVE_CUSTOM_FEATURES.find((item) => item.id === id)
  if (!feature) throw new Error(`Native customer feature is missing: ${id}`)

  return {
    path: feature.path,
    label: t(feature.labelKey),
    icon: nativeFeatureIcons[id]
  }
}

// buildSelfNavItems 构造用户自己的导航项（用户端主菜单和管理员的"我的账户"子菜单共享这组声明）。
// withDashboard=true 时包含仪表盘（用户端），false 时不含（管理员的个人区已经有独立仪表盘入口）。
//
// 原生功能按任务上下文插入：雷达与计费跟随渠道状态。
function buildSelfNavItems(withDashboard: boolean): NavItem[] {
  const items: NavItem[] = []
  if (withDashboard) {
    items.push({ path: '/dashboard', label: t('nav.dashboard'), icon: DashboardIcon })
  }
  items.push(
    { path: '/image', label: '生图', icon: navIcon('photo') },
    { path: '/video', label: '视频生成', icon: navIcon('film') },
    { path: '/keys', label: t('nav.apiKeys'), icon: KeyIcon },
    { path: '/usage', label: t('nav.usage'), icon: ChartIcon, hideInSimpleMode: true },
    { path: '/available-channels', label: t('nav.availableChannels'), icon: ChannelIcon, hideInSimpleMode: true, featureFlag: flagAvailableChannels },
    { path: '/monitor', label: t('nav.channelStatus'), icon: SignalIcon, featureFlag: flagChannelMonitor },
    { path: '/billing', label: t('nav.billing'), icon: OrderListIcon, hideInSimpleMode: true },
    buildNativeFeatureNavItem('billing-rules'),
    { path: '/subscriptions', label: t('nav.mySubscriptions'), icon: SubscriptionIcon, hideInSimpleMode: true, featureFlag: flagSubscription },
    {
      path: '/purchase',
      label: purchaseNavLabel.value,
      icon: RechargeSubscriptionIcon,
      hideInSimpleMode: true,
      featureFlag: flagPayment,
      badge: {
        label: t('nav.limitedOffer'),
        tone: 'deal'
      }
    },
    { path: '/orders', label: t('nav.myOrders'), icon: OrderListIcon, hideInSimpleMode: true, featureFlag: flagPayment },
    { path: '/invoices', label: t('invoice.title'), icon: OrderListIcon, hideInSimpleMode: true, featureFlag: flagPayment },
    { path: '/redeem', label: t('nav.redeem'), icon: TicketIcon, hideInSimpleMode: true },
    { path: '/coupons', label: t('coupon.title'), icon: GiftIcon, hideInSimpleMode: true, featureFlag: flagCoupons },
    { path: '/community', label: t('qqbot.communityTitle'), icon: UsersIcon },
    {
      path: '/affiliate',
      label: t('nav.affiliate'),
      icon: InviteIcon,
      hideInSimpleMode: true,
      featureFlag: flagAffiliate
    },
    { path: '/support-tickets', label: t('nav.supportTickets'), icon: SupportTicketIcon, featureFlag: flagUserSupportTickets, countBadge: () => supportTicketStore.userUnread },
    { path: '/settings/mcp', label: t('mcp.title'), icon: MCPIcon, featureFlag: flagMCP },
    { path: '/profile', label: t('nav.profile'), icon: CogIcon },
    ...customMenuItemsForUser.value.map((item): NavItem => ({
      path: `/custom/${item.id}`,
      label: getCustomMenuLabel(item, locale.value),
      icon: null,
      iconSvg: item.icon_svg,
    })),
  )
  return items
}

// finalizeNav 合并三重过滤：featureFlag 过滤 + simple 模式过滤。
function finalizeNav(items: NavItem[]): NavItem[] {
  const visible = applyFeatureFlags(items)
  return authStore.isSimpleMode ? visible.filter(item => !item.hideInSimpleMode) : visible
}

// Regular users keep the original flat navigation order.
const userNavItems = computed((): NavItem[] => finalizeNav(buildSelfNavItems(true)))

// User-requested categories reorganize links only; existing feature gates stay authoritative.
const customerNavSections = computed(() => {
  const items = [...userNavItems.value,
    { path: '/model-plaza?embedded=1', label: t('nav.modelPricing'), icon: CurrencyDollarIcon, featureFlag: makeSidebarFlag(FeatureFlags.modelPlaza) },
    { ...buildNativeFeatureNavItem('docs'), label: t('nav.usageDocs') },
  ].filter(item => !item.featureFlag || item.featureFlag() !== false)
    .map(item => ({ ...item, label: item.path === '/purchase' ? t('nav.recharge') : item.label }))
  // Related pages share one entry; the page itself offers the tabs (see navGroups).
  const entries = mergeCustomerNavGroups(items, group => t(group.labelKey))
  const definitions = [
    { id: 'overview', label: '', icon: DashboardIcon, paths: ['/dashboard'] },
    { id: 'api', label: 'API', icon: KeyIcon, paths: ['/keys','/monitor','/available-channels','/usage','/model-plaza?embedded=1','/custom/docs'] },
    { id: 'creative', label: 'AI 创作', icon: navIcon('grid'), paths: ['/image','/video'] },
    { id: 'billing', label: t('nav.billing'), icon: CreditCardIcon, paths: ['/billing','/subscriptions','/purchase','/orders','/invoices','/redeem','/affiliate'] },
    // The header already carries the community entry on every screen size.
    { id: 'other', label: t('nav.otherSection'), icon: UserIcon, paths: ['/guide','/settings/mcp','/support-tickets','/profile', ...customMenuItemsForUser.value.map(item => `/custom/${item.id}`)] },
  ]
  return definitions.map(section => ({
    id: section.id, label: section.label, icon: section.icon,
    items: section.paths.flatMap(path => entries.filter(item => item.path === path)),
  })).filter(section => section.items.length > 0)
})



// Personal navigation items (for admin's "My Account" section, without Dashboard).
// Admins access 可用渠道 from this section just like regular users — there is no
// separate admin entry, since the page is purely a user-facing view.
const personalNavItems = computed((): NavItem[] => finalizeNav([
  { path: '/dashboard', label: '用户工作台', icon: DashboardIcon },
  ...buildSelfNavItems(false),
  { path: '/model-plaza?embedded=1', label: t('nav.modelPricing'), icon: CurrencyDollarIcon, featureFlag: makeSidebarFlag(FeatureFlags.modelPlaza) },
  { ...buildNativeFeatureNavItem('docs'), label: t('nav.usageDocs') },
]))

// Custom menu items filtered by visibility
const customMenuItemsForUser = computed(() => {
  const items = appStore.cachedPublicSettings?.custom_menu_items ?? []
  return items
    .filter((item) => item.visibility === 'user' && !isReservedCustomerFeatureId(item.id))
    .sort((a, b) => a.sort_order - b.sort_order)
})

const customMenuItemsForAdmin = computed(() => {
  return adminSettingsStore.customMenuItems
    .filter((item) => item.visibility === 'admin')
    .sort((a, b) => a.sort_order - b.sort_order)
})

// Admin navigation items
const adminNavItems = computed((): NavItem[] => {
  const baseItems: NavItem[] = [
    { path: '/admin/dashboard', label: t('nav.dashboard'), icon: DashboardIcon },
    { path: '/admin/operations', label: t('providerHub.operations'), icon: PriceTagIcon },
    { path: '/admin/ops', label: t('nav.ops'), icon: OpsMonitoringIcon, featureFlag: flagOpsMonitoring },
    { path: '/admin/users', label: t('nav.users'), icon: UsersIcon, hideInSimpleMode: true },
    { path: '/admin/groups', label: t('nav.groups'), icon: FolderIcon },
    {
      path: '/admin/channels',
      label: t('nav.channelManagement'),
      icon: ChannelIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      children: [
        { path: '/admin/channels/pricing', label: t('nav.channelPricing'), icon: PriceTagIcon },
        { path: '/admin/channels/monitor', label: t('nav.channelMonitor'), icon: SignalIcon, featureFlag: flagChannelMonitor },
      ],
    },
    { path: '/admin/video-upstream', label: '上游与自动跟价', icon: CurrencyDollarIcon },
    // 「仅充值」站点连管理端的「订阅管理」入口也一并收起（路由本身不拦截）。
    { path: '/admin/subscriptions', label: t('nav.subscriptions'), icon: CreditCardIcon, hideInSimpleMode: true, featureFlag: flagSubscription },
    { path: '/admin/accounts', label: t('nav.accounts'), icon: GlobeIcon },
    { path: '/admin/account-health', label: t('nav.accountHealth'), icon: ShieldIcon },
    { path: '/admin/risk-distill', label: t('nav.riskControl'), icon: ShieldIcon },
    { path: '/admin/providers', label: t('providerHub.title'), icon: GlobeIcon },
    { path: '/admin/plugins', label: t('nav.plugins'), icon: PluginIcon, featureFlag: flagPluginManagement },
    {
      path: '/admin/qqbot', label: t('qqbot.title'), icon: BellIcon, expandOnly: true,
      children: [
        { path: '/admin/qqbot/overview', label: t('qqbot.workspace.overview'), icon: BellIcon },
        { path: '/admin/qqbot/groups', label: t('qqbot.workspace.groups'), icon: UsersIcon },
        { path: '/admin/qqbot/config', label: t('qqbot.basicConfig'), icon: BellIcon },
        { path: '/admin/qqbot/activities', label: t('qqbot.activitiesTitle'), icon: GiftIcon },
        { path: '/admin/qqbot/bindings', label: t('qqbot.workspace.members'), icon: UsersIcon },
        { path: '/admin/qqbot/records', label: t('qqbot.workspace.records'), icon: OrderIcon },
      ],
    },
    { path: '/admin/announcements', label: t('nav.announcements'), icon: BellIcon },
    { path: '/admin/support-tickets', label: t('nav.supportTickets'), icon: SupportTicketInboxIcon, featureFlag: flagSupportTickets, countBadge: () => supportTicketStore.adminPending },
    { path: '/admin/proxies', label: t('nav.proxies'), icon: ServerIcon },
    { path: '/admin/redeem', label: t('nav.redeemCodes'), icon: TicketIcon, hideInSimpleMode: true },
    {
      path: '/admin/affiliates',
      label: t('nav.affiliateManagement'),
      icon: UsersIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAffiliate,
      children: [
        { path: '/admin/affiliates/invites', label: t('nav.affiliateInviteRecords'), icon: UsersIcon },
        { path: '/admin/affiliates/rebates', label: t('nav.affiliateRebateRecords'), icon: OrderIcon },
        { path: '/admin/affiliates/transfers', label: t('nav.affiliateTransferRecords'), icon: CreditCardIcon },
      ],
    },
    {
      path: '/admin/orders',
      label: t('nav.orderManagement'),
      icon: OrderIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      children: [
        { path: '/admin/orders/dashboard', label: t('nav.paymentDashboard'), icon: ChartIcon },
        { path: '/admin/orders', label: t('nav.orderManagement'), icon: OrderIcon },
        { path: '/admin/orders/invoices', label: t('invoice.adminTitle'), icon: OrderListIcon },
        { path: '/admin/orders/plans', label: t('nav.paymentPlans'), icon: CreditCardIcon },
      ],
    },
    { path: '/admin/usage', label: t('nav.usage'), icon: ChartIcon },
    { path: '/admin/call-errors', label: t('nav.callErrors'), icon: TestIcon },
    { path: '/admin/audit-logs', label: t('nav.auditLogs'), icon: ShieldIcon, hideInSimpleMode: true }
  ]

  const visible = applyFeatureFlags(baseItems).filter(item => authStore.canAccessSystemAdminPages || item.path !== '/admin/plugins')

  // 简单模式下，在系统设置前插入 API密钥
  if (authStore.isSimpleMode) {
    const filtered = visible.filter(item => !item.hideInSimpleMode)
    filtered.push({ path: '/keys', label: t('nav.apiKeys'), icon: KeyIcon })
    if (authStore.canAccessSystemAdminPages) filtered.push({ path: '/admin/settings', label: t('nav.settings'), icon: CogIcon })
    for (const cm of customMenuItemsForAdmin.value) {
      filtered.push({
        path: `/custom/${cm.id}`,
        label: getCustomMenuLabel(cm, locale.value),
        icon: null,
        iconSvg: cm.icon_svg,
      })
    }
    return filtered
  }

  if (authStore.canAccessSystemAdminPages) visible.push({ path: '/admin/settings', label: t('nav.settings'), icon: CogIcon })
  for (const cm of customMenuItemsForAdmin.value) {
    visible.push({
      path: `/custom/${cm.id}`,
      label: getCustomMenuLabel(cm, locale.value),
      icon: null,
      iconSvg: cm.icon_svg,
    })
  }
  return visible
})

// Use exactly the visible navigation, including the personal section only when shown.
const searchNavItems = computed(() => showAdminSidebar.value
  ? [...adminNavItems.value, ...(authStore.isSimpleMode ? [] : personalNavItems.value)]
  : customerNavSections.value.flatMap(section => section.items.map(item => ({ ...item, group: section.label })))
)

function toggleSidebar() {
  appStore.toggleSidebar()
}

function closeMobile() {
  appStore.setMobileOpen(false)
}

function handleMenuItemClick(itemPath: string) {
  rememberIndicator()
  if (mobileOpen.value) {
    setTimeout(() => {
      appStore.setMobileOpen(false)
    }, 150)
  }

  // Map paths to tour selectors
  const pathToSelector: Record<string, string> = {
    '/admin/groups': '#sidebar-group-manage',
    '/admin/accounts': '#sidebar-channel-manage',
    '/keys': '[data-tour="sidebar-my-keys"]'
  }

  const selector = pathToSelector[itemPath]
  if (selector && onboardingStore.isCurrentStep(selector)) {
    onboardingStore.nextStep(500)
  }
}

function navBadge(item: NavItem): number {
  return item.countBadge?.() ?? 0
}

function navBadgeText(item: NavItem): string {
  const count = navBadge(item)
  return count > 99 ? '99+' : String(count)
}

function isActive(path: string): boolean {
  const pathname = path.split('?')[0]
  return route.path === pathname || route.path.startsWith(pathname + '/')
}

function isGroupActive(item: NavItem): boolean {
  if (!item.children) return false
  return item.children.some(child => isActive(child.path))
}

function isGroupExpanded(item: NavItem): boolean {
  const override = groupExpandOverrides.value.get(item.path)
  if (override !== undefined) return override
  return isGroupActive(item)
}

function toggleGroup(item: NavItem) {
  groupExpandOverrides.value.set(item.path, !isGroupExpanded(item))
}

/**
 * Click handler for collapsible parent items.
 * - When sidebar is collapsed: do nothing (admin children are not visible).
 * - When `expandOnly` is true: only toggle expand state.
 * - Otherwise (default, e.g. /admin/orders): navigate to the parent path
 *   (router-link semantics) and ensure the group is expanded.
 */
function handleGroupClick(item: NavItem) {
  if (sidebarCollapsed.value) return
  if (item.expandOnly) {
    toggleGroup(item)
    return
  }
  // Push to path and ensure expanded
  if (route.path !== item.path) {
    router.push(item.path)
  }
  groupExpandOverrides.value.set(item.path, true)
}

// Fetch admin settings (for feature-gated nav items like Ops).
watch(
  isAdmin,
  (v) => {
    if (v) {
      adminSettingsStore.fetch()
    }
  },
  { immediate: true }
)

onMounted(() => {
  void refreshBatchImageAccess()
  if (isAdmin.value) {
    adminSettingsStore.fetch()
  }
  // Restore sidebar scroll position after route change re-mounts the component
  if (appStore.sidebarScrollTop > 0 && sidebarNavRef.value) {
    void nextTick(() => {
      if (sidebarNavRef.value) {
        sidebarNavRef.value.scrollTop = appStore.sidebarScrollTop
      }
    })
  }
})

onBeforeUnmount(() => {
  if (sidebarNavRef.value) {
    appStore.sidebarScrollTop = sidebarNavRef.value.scrollTop
  }
})
</script>

<style scoped>
.sidebar-logo {
  flex: 0 0 2.25rem;
  min-width: 2.25rem;
}

.sidebar-header-collapsed {
  gap: 0;
  padding-left: 1.125rem;
  padding-right: 1.125rem;
}

.sidebar-brand {
  min-width: 0;
  flex: 1 1 auto;
  white-space: nowrap;
  transition:
    max-width 0.22s ease,
    opacity 0.14s ease,
    transform 0.14s ease;
  max-width: 12rem;
}

.sidebar-brand-collapsed {
  max-width: 0;
  overflow: hidden;
  opacity: 0;
  transform: translateX(-4px);
  pointer-events: none;
}

.sidebar-brand-title {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sidebar-link-collapsed {
  gap: 0;
  padding-left: 0.875rem;
  padding-right: 0.875rem;
}

.sidebar-section-title {
  position: relative;
  display: flex;
  align-items: center;
  min-height: 1.25rem;
  overflow: hidden;
  white-space: nowrap;
}

.sidebar-section-title-text {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition:
    opacity 0.16s ease,
    transform 0.16s ease;
}

.sidebar-section-title::after {
  content: '';
  position: absolute;
  left: 0.75rem;
  right: 0.75rem;
  top: 50%;
  height: 1px;
  background: rgb(229 231 235);
  opacity: 0;
  transform: translateY(-50%);
  transition: opacity 0.18s ease;
}

.dark .sidebar-section-title::after {
  background: rgb(55 65 81);
}

.sidebar-section-title-text-collapsed {
  opacity: 0;
  transform: translateX(-4px);
}

.sidebar-section-title-collapsed::after {
  opacity: 1;
  transition-delay: 0.08s;
}

.sidebar-label {
  display: block;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition:
    max-width 0.2s ease,
    opacity 0.12s ease,
    transform 0.12s ease;
  max-width: 12rem;
}

.sidebar-label-flex {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.sidebar-label-with-badge {
  display: flex;
  align-items: center;
  gap: 0.375rem;
}

.sidebar-label-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sidebar-promo-badge {
  display: inline-flex; flex: 0 0 auto; align-items: center; gap: 3px; min-height: 21px;
  padding: 2px 5px; border: 1px solid var(--kc-accent-strong,#a54608); border-radius: 5px;
  font-size: 10px; font-weight: 600; line-height: 1.2; white-space: nowrap;
  color: var(--kc-accent-strong,#a54608); background: var(--kc-accent-soft,#fff5ed);
}

.sidebar-link {
  position: relative;
}

.sidebar-nav-badge {
  margin-left: auto;
  flex-shrink: 0;
  min-width: 1.25rem;
  height: 1.25rem;
  padding: 0 0.375rem;
  border-radius: 9999px;
  background: rgb(239 68 68);
  color: white;
  font-size: 0.6875rem;
  font-weight: 600;
  line-height: 1.25rem;
  text-align: center;
}

.sidebar-nav-badge-collapsed {
  position: absolute;
  top: 0.4rem;
  left: 1.85rem;
  min-width: 0;
  width: 0.5rem;
  height: 0.5rem;
  padding: 0;
}

.sidebar-label-collapsed {
  max-width: 0;
  opacity: 0;
  transform: translateX(-4px);
  pointer-events: none;
}

/* Custom SVG icon in sidebar: constrain size without overriding uploaded SVG colors */
.sidebar-svg-icon {
  color: currentColor;
}

.sidebar-svg-icon :deep(svg) {
  display: block;
  width: 1.25rem;
  height: 1.25rem;
}
</style>
