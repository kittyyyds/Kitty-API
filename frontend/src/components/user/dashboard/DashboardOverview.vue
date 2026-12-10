<template>
  <div class="dashboard-studio-overview">
    <section class="dashboard-statistics" :class="{ 'dashboard-statistics--simple': isSimple }" aria-label="账户统计概览">
      <article v-if="!isSimple" class="dashboard-ticket" data-testid="home-balance">
        <dl class="dashboard-ticket__main">
          <dt class="dashboard-ticket__head">
            <span class="dashboard-ticket__label">余额</span>
            <StudioIcon name="creditCard" class="dashboard-ticket__icon" />
          </dt>
          <dd class="dashboard-ticket__body">
            <div class="dashboard-ticket__amount" :title="fullBalanceText">
              <span class="dashboard-ticket__currency">$</span>
              <span class="dashboard-ticket__number">{{ formattedBalanceDigits }}</span>
            </div>
            <p class="dashboard-ticket__caption">可用余额 · USD</p>
          </dd>
        </dl>

        <div class="dashboard-ticket__stub">
          <span class="dashboard-ticket__hint">余额不足时可随时充值</span>
          <router-link :to="rechargeTarget" class="dashboard-ticket__cta">
            <span>{{ rechargeLabel }}</span>
            <span aria-hidden="true">↗</span>
          </router-link>
        </div>
      </article>

      <div class="dashboard-statistics__primary">
        <article class="dashboard-stat-card" data-metric="today-requests">
          <div class="dashboard-stat-card__head">
            <span class="dashboard-stat-card__title">今日请求</span>
            <span class="dashboard-stat-card__badge" aria-hidden="true">
              <Icon name="chartBar" size="xs" />
            </span>
          </div>
          <div class="dashboard-stat-card__main">
            <strong class="dashboard-stat-card__value">{{ formatInt(stats.today_requests) }}</strong>
            <span class="dashboard-stat-card__unit">次</span>
          </div>
          <div class="dashboard-stat-card__foot">
            <span>累计 {{ formatInt(stats.total_requests) }} 次调用</span>
          </div>
        </article>

        <article class="dashboard-stat-card" data-metric="today-cost">
          <div class="dashboard-stat-card__head">
            <span class="dashboard-stat-card__title">今日消费</span>
            <span class="dashboard-stat-card__badge" aria-hidden="true">
              <Icon name="dollar" size="xs" />
            </span>
          </div>
          <div class="dashboard-stat-card__main">
            <span class="dashboard-stat-card__prefix">$</span>
            <strong class="dashboard-stat-card__value">{{ formatFourDecimals(stats.today_actual_cost) }}</strong>
          </div>
          <div class="dashboard-stat-card__foot dashboard-stat-card__foot--stack">
            <span class="dashboard-stat-card__sub-strong">累计实付 ${{ formatFourDecimals(stats.total_actual_cost) }}</span>
            <span class="dashboard-stat-card__sub-faint">标准 ${{ formatFourDecimals(stats.today_cost) }} · 累计 ${{ formatFourDecimals(stats.total_cost) }}</span>
          </div>
        </article>

        <article class="dashboard-stat-card" data-metric="api-keys">
          <div class="dashboard-stat-card__head">
            <span class="dashboard-stat-card__title">API 密钥</span>
            <span class="dashboard-stat-card__badge" aria-hidden="true">
              <Icon name="key" size="xs" />
            </span>
          </div>
          <div class="dashboard-stat-card__main">
            <strong class="dashboard-stat-card__value">{{ formatInt(stats.total_api_keys) }}</strong>
            <span class="dashboard-stat-card__unit">个</span>
          </div>
          <div class="dashboard-stat-card__foot dashboard-stat-card__foot--between">
            <span class="dashboard-stat-card__live">
              <i class="dashboard-stat-card__dot" :class="{ 'is-idle': !stats.active_api_keys }" />
              <span>{{ formatInt(stats.active_api_keys) }} 个正在使用</span>
            </span>
            <router-link to="/keys" class="dashboard-stat-card__jump" title="前往 API 密钥管理" aria-label="前往 API 密钥管理">
              ↗
            </router-link>
          </div>
        </article>
      </div>

      <div class="dashboard-statistics__secondary">
        <div class="dashboard-secondary-col" data-metric="today-tokens">
          <span class="dashboard-secondary-col__label">今日 TOKEN</span>
          <strong class="dashboard-secondary-col__value">{{ formatCompact(stats.today_tokens) }}</strong>
          <span class="dashboard-secondary-col__meta">输入 {{ formatCompact(stats.today_input_tokens) }} / 输出 {{ formatCompact(stats.today_output_tokens) }}</span>
          <span class="dashboard-secondary-col__meta">缓存 {{ formatCompact(todayCache) }}</span>
        </div>

        <div class="dashboard-secondary-col" data-metric="total-tokens">
          <span class="dashboard-secondary-col__label">累计 TOKEN</span>
          <strong class="dashboard-secondary-col__value" :title="formatInt(stats.total_tokens)">{{ formatCompact(stats.total_tokens) }}</strong>
          <span class="dashboard-secondary-col__meta">输入 {{ formatCompact(stats.total_input_tokens) }} / 输出 {{ formatCompact(stats.total_output_tokens) }}</span>
          <span class="dashboard-secondary-col__meta">缓存 {{ formatCompact(totalCache) }}</span>
        </div>

        <div class="dashboard-secondary-col" data-metric="throughput">
          <span class="dashboard-secondary-col__label">实时吞吐</span>
          <div class="dashboard-secondary-col__inline">
            <strong class="dashboard-secondary-col__value" data-testid="home-rpm">{{ formatInt(stats.rpm) }}</strong>
            <span class="dashboard-secondary-col__unit">RPM</span>
          </div>
          <span class="dashboard-secondary-col__meta" data-testid="home-tpm">{{ formatCompact(stats.tpm) }} TPM</span>
          <span class="dashboard-secondary-col__meta">近 5 分钟平均</span>
        </div>

        <div class="dashboard-secondary-col" data-metric="latency">
          <span class="dashboard-secondary-col__label">平均响应</span>
          <strong class="dashboard-secondary-col__value">{{ formatLatency(stats.average_duration_ms) }}</strong>
          <span class="dashboard-secondary-col__meta">请求平均耗时</span>
          <span class="dashboard-secondary-col__meta">从连接到完成</span>
        </div>
      </div>
    </section>

    <div class="dashboard-resources">
      <DashboardAnnouncementFeed />
      <DashboardApiGuide />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { UserDashboardStats } from '@/api/usage'
import Icon from '@/components/icons/Icon.vue'
import StudioIcon from '@/components/icons/StudioIcon.vue'
import DashboardAnnouncementFeed from './DashboardAnnouncementFeed.vue'
import DashboardApiGuide from './DashboardApiGuide.vue'

const props = defineProps<{
  stats: UserDashboardStats
  balance: number
  isSimple: boolean
  rechargeEnabled: boolean
}>()

const todayCache = computed(
  () => (props.stats.today_cache_read_tokens || 0) + (props.stats.today_cache_creation_tokens || 0)
)
const totalCache = computed(
  () => (props.stats.total_cache_read_tokens || 0) + (props.stats.total_cache_creation_tokens || 0)
)

const formattedBalanceDigits = computed(() => {
  const n = Number(props.balance || 0)
  return n.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
})

const fullBalanceText = computed(() => `$${formattedBalanceDigits.value}`)

const rechargeTarget = computed(() => (props.rechargeEnabled ? '/purchase' : '/redeem'))
const rechargeLabel = computed(() => (props.rechargeEnabled ? '充值' : '兑换'))

function formatInt(value: number | undefined | null): string {
  const n = Number(value || 0)
  if (!Number.isFinite(n)) return '0'
  return Math.round(n).toLocaleString('en-US')
}

function formatFourDecimals(value: number | undefined | null): string {
  const n = Number(value || 0)
  if (!Number.isFinite(n)) return '0.0000'
  return n.toLocaleString('en-US', { minimumFractionDigits: 4, maximumFractionDigits: 4 })
}

function formatCompact(value: number | undefined | null): string {
  const n = Number(value || 0)
  if (!Number.isFinite(n) || n === 0) return '0'
  const abs = Math.abs(n)
  if (abs >= 1e9) return `${(n / 1e9).toFixed(2).replace(/\.00$/, '')}B`
  if (abs >= 1e6) return `${(n / 1e6).toFixed(2).replace(/\.00$/, '')}M`
  if (abs >= 1e3) return `${(n / 1e3).toFixed(1).replace(/\.0$/, '')}K`
  return Math.round(n).toLocaleString('en-US')
}

function formatLatency(ms: number | undefined | null): string {
  const n = Number(ms || 0)
  if (!Number.isFinite(n) || n <= 0) return '0ms'
  if (n >= 1000) return `${(n / 1000).toFixed(2)}s`
  return `${Math.round(n)}ms`
}

</script>
