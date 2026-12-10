<template>
  <div
    class="kitty-console-shell kitty-studio-shell"
    :class="[
      isAdminRoute ? 'kitty-admin-shell' : 'kitty-customer-shell',
      { 'is-sidebar-collapsed': sidebarCollapsed },
      contained ? 'app-layout-contained flex h-dvh flex-col overflow-hidden' : 'min-h-screen'
    ]"
    data-console-shell="true"
    :data-console-performance="consolePerformanceMode"
  >
    <AppHeader class="shrink-0" />
    <AppSidebar />

    <div
      class="kitty-console-main relative min-w-0 transition-[margin] duration-200"
      :class="[
        contained ? 'flex min-h-0 flex-1 flex-col' : '',
        isAdminRoute ? (sidebarCollapsed ? 'lg:ml-[68px]' : 'lg:ml-[230px]')
          : (sidebarCollapsed ? 'lg:ml-[72px]' : 'lg:ml-64')
      ]"
    >
      <main
        class="kitty-console-content app-content w-full min-w-0"
        :class="[
          isAdminRoute ? 'is-admin-content' : 'is-customer-content',
          { 'min-h-0 flex-1 overflow-hidden': contained }
        ]"
      >
        <div v-if="!isAdminRoute || studioDemo" class="studio-workspace-context">
          <nav v-if="!isAdminRoute" aria-label="页面路径" class="studio-workspace-path">
            <RouterLink v-if="route.path !== '/dashboard'" to="/dashboard">{{ t('nav.dashboard') }}</RouterLink>
            <span v-if="route.path !== '/dashboard'" aria-hidden="true">/</span>
            <span aria-current="page">{{ workspaceTitle }}</span>
          </nav>
          <RouterLink v-if="studioDemo" to="/studio" class="studio-workspace-demo" title="模拟数据 · 非真实余额及订单">
            <span class="studio-demo-notice__dot" aria-hidden="true"></span>
            本地演示 · 全站目录 <span aria-hidden="true">↗</span>
          </RouterLink>
          <time v-if="!isAdminRoute" class="studio-workspace-date" :datetime="workspaceDateISO">{{ workspaceDate }}</time>
        </div>

        <StudioPageIntro
          v-if="introMeta && !suppressIntro"
          :eyebrow="introMeta.eyebrow"
          :title="introMeta.title"
          :description="introMeta.description"
          :mascot="introMeta.mascot"
          :compact="contained || introMeta.compact"
        />

        <CustomerPageTabs v-if="!isAdminRoute" />

        <slot />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { studioDemo } from '@/features/studio-demo/mode'
import '@/styles/onboarding.css'
import '@/styles/console-admin-theme.css'
import '@/styles/console-theme.css'
import '@/styles/cs1-provider-theme.css'
import '@/styles/relay.css'
import '@/styles/kitty-studio.css'
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useOnboardingStore } from '@/stores/onboarding'
import { detectConsolePerformanceMode } from '@/utils/consolePerformance'
import { useConsoleTheme } from '@/composables/useConsoleTheme'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'
import CustomerPageTabs from './CustomerPageTabs.vue'
import StudioPageIntro from '@/components/common/StudioPageIntro.vue'
import type { KittyMascotVariant } from '@/components/common/KittyMascotSvg.vue'

withDefaults(defineProps<{ contained?: boolean; suppressIntro?: boolean }>(), { contained: false, suppressIntro: false })

const route = useRoute()
const { t, locale } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const sidebarCollapsed = computed(() => appStore.sidebarCollapsed)
const isAdmin = computed(() => authStore.isAdmin)
const isAdminRoute = computed(() => route.path.startsWith('/admin'))
const workspaceTitle = computed(() => {
  const key = route.meta.titleKey
  return introMeta.value?.title || (typeof key === 'string' ? t(key) : String(route.meta.title || t('nav.dashboard')))
})
const today = new Date()
const workspaceDateISO = [today.getFullYear(), today.getMonth() + 1, today.getDate()]
  .map(value => String(value).padStart(2, '0')).join('-')
const workspaceDate = computed(() => new Intl.DateTimeFormat(locale.value, {
  month: 'short', day: 'numeric', weekday: 'short'
}).format(today))
const consolePerformanceMode = detectConsolePerformanceMode()
useConsoleTheme()

type MascotKind = KittyMascotVariant

interface IntroConfig {
  eyebrow: string
  title: string
  description: string
  mascot: MascotKind
  compact?: boolean
}

const CUSTOMER_INTROS: Record<string, IntroConfig> = {
  '/image': {
    eyebrow: 'IMAGE STUDIO · 灵感显影',
    title: '生图',
    description: '用文字描绘想象，或以参考图继续创作。连接你已开通的图片生成线路。',
    mascot: 'geek',
    compact: true,
  },
  '/video': {
    eyebrow: 'MOTION STUDIO · 让灵感流动',
    title: '视频生成',
    description: '从一段文字或一张参考图开始，使用已开通的 Grok 视频线路，追踪每一项真实任务。',
    mascot: 'owl',
    compact: true,
  },
  '/keys': {
    eyebrow: 'API CREDENTIALS · 密钥账本',
    title: 'API 密钥管理',
    description: '签发与管理分组密钥，支持额度上限、多时间窗限流与 Claude Code / Codex 一键导入。',
    mascot: 'key',
    compact: true,
  },
  '/usage': {
    eyebrow: 'USAGE ANALYTICS · 调用洞察',
    title: '用量与记录',
    description: '追踪每一次模型调用的输入输出 Token、缓存命中率、折算实付金额与首字响应耗时。',
    mascot: 'owl',
  },
  '/monitor': {
    eyebrow: 'LIVE TELEMETRY · 实时探针',
    title: '渠道状态监控',
    description: '分钟级主动拨测各分组上游账号池的可用率、响应延迟与健康波动。',
    mascot: 'radar',
  },
  '/available-channels': {
    eyebrow: 'CHANNEL DIRECTORY · 分组目录',
    title: '可用渠道与倍率',
    description: '查看当前账户可调度的全部渠道分组、计费倍率、并发上限与支持模型范围。',
    mascot: 'radar',
    compact: true,
  },
  '/model-plaza': {
    eyebrow: 'EVERY MODEL, IN ONE PLACE',
    title: '模型广场',
    description: '透明展示 Claude、OpenAI、Gemini、DeepSeek 等全量模型的分组折算单价与上下文窗口。',
    mascot: 'geek',
  },
  '/billing': {
    eyebrow: 'BALANCE LEDGER · 资金账本',
    title: '账单与余额明细',
    description: '按月核对账户充值入账、包月扣费、赠金变动与 API 消费汇总流水。',
    mascot: 'analytics',
  },
  '/payment': {
    eyebrow: 'RECHARGE & PASSES · 额度补给',
    title: '在线充值与套餐',
    description: '即时补充 USD 账户余额或开通专属包月套餐，解锁阶梯赠金与高优直连通道。',
    mascot: 'wallet',
  },
  '/purchase-subscription': {
    eyebrow: 'SUBSCRIPTION PLANS · 专属席位',
    title: '购买订阅套餐',
    description: '按天 / 周 / 月定额高频调用 Claude MAX、GPT-5.4 与 Gemini 旗舰池。',
    mascot: 'crown',
  },
  '/video-tasks': {
    eyebrow: 'CREATIVE STUDIO · 创作任务',
    title: '视频与多模态任务',
    description: '查看异步视频生成、渲染进度与生成产物归档记录。',
    mascot: 'owl',
  },
  '/settings/mcp': {
    eyebrow: 'AGENT PROTOCOL · 工具连接',
    title: 'MCP 服务授权与配置',
    description: '管理 Model Context Protocol 客户端连接凭证与外部工具接入。',
    mascot: 'geek',
  },
  '/test-results': {
    eyebrow: 'CHANNEL PROBES · 拨测明细',
    title: '通道探测记录',
    description: '实时核查各上游模型通道的拨测连通性、状态码与首字响应耗时。',
    mascot: 'radar',
  },
  '/purchase': {
    eyebrow: 'RECHARGE & PASSES · 额度补给',
    title: '充值与订阅中心',
    description: '即时补充 USD 账户余额或开通专属包月套餐，解锁阶梯赠金与高优直连通道。',
    mascot: 'wallet',
  },
  '/subscriptions': {
    eyebrow: 'ACTIVE PASSES · 会员权益',
    title: '我的订阅套餐',
    description: '实时查看生效中的订阅卡项、日 / 周 / 月滚动额度窗口进度与自动重置倒计时。',
    mascot: 'crown',
  },
  '/orders': {
    eyebrow: 'ORDER ARCHIVE · 交易记录',
    title: '我的订单',
    description: '查询历史在线充值与套餐购买订单状态，支持未支付订单继续结算或核对凭证。',
    mascot: 'voucher',
  },
  '/invoices': {
    eyebrow: 'TAX & INVOICING · 票据服务',
    title: '发票管理',
    description: '勾选已结算充值订单在线提交开票抬头，集中跟踪开票进度与电子票据下载。',
    mascot: 'geek',
  },
  '/redeem': {
    eyebrow: 'VOUCHER REDEMPTION · 卡密核销',
    title: '兑换中心',
    description: '输入 Kitty 奇妙屋充值兑换码或活动礼券，即时核销入账并留存完整账本记录。',
    mascot: 'voucher',
  },
  '/coupons': {
    eyebrow: 'COUPON WALLET · 优惠礼券',
    title: '我的卡券',
    description: '查看账户名下可用的充值满减券、折扣券与活动赠礼卡券。',
    mascot: 'voucher',
  },
  '/affiliate': {
    eyebrow: 'PARTNER PROGRAM · 邀请返佣',
    title: '邀请朋友',
    description: '分享专属邀请链接，好友每次充值自动按比例结算佣金，支持一键划转至可用余额。',
    mascot: 'chat',
  },
  '/support-tickets': {
    eyebrow: 'CONCIERGE DESK · 工单客服',
    title: '工单支持中心',
    description: '接入排障、企业高并发申请或账单疑问均可提交工单，技术团队实时跟进回复。',
    mascot: 'chat',
  },
  '/community': {
    eyebrow: 'COMMUNITY PERKS · 社群福利',
    title: 'QQ 群与专属福利',
    description: '绑定社群账号参与每日签到、群红包兑换与新模型内测福利活动。',
    mascot: 'coffee',
  },
  '/profile': {
    eyebrow: 'ACCOUNT & SECURITY · 账户档案',
    title: '个人设置',
    description: '管理账户昵称头像、OAuth 绑定、登录密码、两步验证（2FA）及低余额预警通知。',
    mascot: 'portrait',
  },
  '/custom/billing-rules': {
    eyebrow: 'TRANSPARENT PRICING · 计费准则',
    title: '计费规则说明',
    description: '了解提示词缓存折算、分组倍率计算公式、长上下文计费与包月额度优先级规则。',
    mascot: 'voucher',
  },
  '/custom/docs': {
    eyebrow: 'DEVELOPER HANDBOOK · 接入指南',
    title: '快速接入文档',
    description: '三分钟完成 Claude Code、Codex CLI、Cursor、Cherry Studio 与原生 SDK 配置。',
    mascot: 'geek',
  },
}

const introMeta = computed<IntroConfig | null>(() => {
  const p = route.path
  if (p === '/dashboard') return null

  if (!isAdminRoute.value) {
    if (CUSTOMER_INTROS[p]) return CUSTOMER_INTROS[p]
    if (p.startsWith('/support-tickets/')) {
      return {
        eyebrow: 'CONCIERGE THREAD · 工单会话',
        title: '工单沟通详情',
        description: '查看工单处理进度并补充日志或截图说明。',
        mascot: 'chat',
        compact: true,
      }
    }
    const titleKey = route.meta.titleKey as string | undefined
    const title = titleKey ? t(titleKey) : String(route.meta.title || '')
    return title ? {
      eyebrow: 'KITTY WORKSPACE · 专属工作空间', title,
      description: '在统一的 Kitty 工作空间中管理模型服务、工具连接与创作任务。',
      mascot: p.includes('video') || p.includes('canvas') ? 'geek' : 'coffee', compact: true,
    } : null
  }

  // Admin Console Routes
  const titleKey = route.meta.titleKey as string | undefined
  const descKey = route.meta.descriptionKey as string | undefined
  const title = titleKey ? t(titleKey) : ((route.meta.title as string) || '')
  if (!title) return null
  const descriptions: Record<string,string> = {
    '/admin/users':'管理用户、角色、余额与并发配额。',
    '/admin/groups':'配置模型分组、计费倍率与路由策略。',
    '/admin/accounts':'管理上游账号、授权状态、调度与可用配额。',
    '/admin/providers':'管理上游服务商与接入配置。',
    '/admin/announcements':'编辑站点公告，设置展示范围与发布时间。',
    '/admin/account-health':'查看账号健康、异常趋势与告警阈值。',
    '/admin/subscriptions':'管理用户订阅、有效期与使用配额。',
    '/admin/proxies':'维护代理节点、连接信息与可用状态。',
    '/admin/redeem':'生成、检索与管理兑换码及其使用记录。',
    '/admin/settings':'配置站点功能、认证、安全与集成服务。',
    '/admin/usage':'检索调用明细，分析用量与计费数据。',
    '/admin/call-errors':'排查失败请求、上游响应与错误详情。',
    '/admin/audit-logs':'追踪后台操作与重要配置变更。',
    '/admin/channels/pricing':'配置渠道模型、定价与调用规则。',
    '/admin/channels/monitor':'配置监控版本、探测项目与公开展示。',
    '/admin/orders/dashboard':'查看支付趋势、收入与订单统计。',
    '/admin/orders':'检索支付订单、处理状态与结算记录。',
    '/admin/orders/invoices':'审核开票申请并管理发票记录。',
    '/admin/orders/plans':'配置订阅套餐、定价、有效期与上架状态。',
    '/admin/qqbot/overview':'查看机器人连接、服务状态与运营概况。',
    '/admin/qqbot/groups':'管理群聊接入、分组规则与功能权限。',
    '/admin/qqbot/config':'配置机器人连接、功能开关与服务参数。',
    '/admin/qqbot/activities':'管理活动规则、奖励与参与记录。',
    '/admin/qqbot/bindings':'查看成员绑定，管理转账规则与历史。',
    '/admin/qqbot/records':'查询事件、任务、通知和诊断记录。',
  }
  const description = descKey ? t(descKey) : ((route.meta.description as string) || descriptions[p] || '')

  let eyebrow = 'ADMIN CONSOLE · 管理后台'
  let mascot: MascotKind = 'geek'
  if (p.includes('/dashboard')) { eyebrow = 'ADMIN CONSOLE · 全站总览'; mascot = 'coffee' }
  else if (p.includes('/operations')) { eyebrow = 'ADMIN CONSOLE · 运营大盘'; mascot = 'crown' }
  else if (p.includes('/users')) { eyebrow = 'ADMIN CONSOLE · 用户与配额'; mascot = 'crown' }
  else if (p.includes('/accounts') || p.includes('/upstreams') || p.includes('/channels') || p.includes('/groups')) { eyebrow = 'ADMIN CONSOLE · 号池与路由'; mascot = 'radar' }
  else if (p.includes('/orders') || p.includes('/redeem') || p.includes('/subscriptions')) { eyebrow = 'ADMIN CONSOLE · 营收与账务'; mascot = 'voucher' }
  else if (p.includes('/announcements') || p.includes('/support-tickets') || p.includes('/qqbot')) { eyebrow = 'ADMIN CONSOLE · 触达与工单'; mascot = 'chat' }
  else if (p.includes('/usage') || p.includes('/call-errors') || p.includes('/audit-logs') || p.includes('/test')) { eyebrow = 'ADMIN CONSOLE · 观测与审计'; mascot = 'owl' }

  return { eyebrow, title, description, mascot, compact: p !== '/admin/dashboard' && p !== '/admin/operations' }
})

const { replayTour } = useOnboardingTour({
  storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
  autoStart: false
})

const onboardingStore = useOnboardingStore()

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
})

defineExpose({ replayTour })
</script>

<style scoped>
.app-content > :deep(*) {
  min-width: 0;
}

:global(body:has(.app-layout-contained)) {
  min-height: 100dvh;
}
</style>
