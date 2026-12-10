<template>
  <div class="studio-profile-layout">
    <section data-testid="profile-overview-hero" class="studio-member-pass">
      <header class="studio-member-pass__cap"><i aria-hidden="true" /><span>KITTY · 会员证</span><span>No.{{ String(user?.id || 0).padStart(6, '0') }}</span></header>
      <div class="studio-member-pass__identity">
        <div class="studio-member-pass__avatar"><img v-if="avatarUrl" :src="avatarUrl" :alt="displayName" /><span v-else>{{ avatarInitial }}</span></div>
        <h2>{{ displayName }}</h2><p>{{ primaryEmailDisplay }}</p>
        <div class="flex flex-wrap justify-center gap-2 mt-4">
          <span class="badge badge-gray">{{ user?.role === 'super_admin' ? t('admin.users.roles.super_admin') : user?.role === 'admin' ? t('profile.administrator') : t('profile.user') }}</span>
          <span :class="['badge', user?.status === 'active' ? 'badge-success' : 'badge-danger']">{{ user?.status === 'active' ? t('common.active') : t('common.disabled') }}</span>
        </div>
      </div>
      <dl class="studio-member-pass__metrics">
        <div data-testid="profile-overview-metric-balance"><dt>{{ t('profile.accountBalance') }}</dt><dd>{{ formatCurrency(user?.balance || 0) }}</dd></div>
        <div data-testid="profile-overview-metric-concurrency"><dt>{{ t('profile.concurrencyLimit') }}</dt><dd>{{ user?.concurrency || 0 }}</dd></div>
        <div data-testid="profile-overview-metric-member-since"><dt>{{ t('profile.memberSince') }}</dt><dd>{{ memberSinceLabel }}</dd></div>
      </dl>
      <footer><span class="studio-member-pass__barcode" aria-hidden="true" /><span>KT-{{ String(user?.id || 0).padStart(6, '0') }}</span></footer>
    </section>
    <div data-testid="profile-main-column" class="studio-profile-sections">
      <nav class="studio-profile-directory" aria-label="个人设置分区">
        <a href="#profile-basics">账户资料</a>
        <a href="#profile-logins">登录方式</a>
        <a v-if="$slots.default" href="#profile-security">安全与通知</a>
        <slot name="section-links" />
      </nav>
      <section id="profile-basics" data-testid="profile-basics-panel" class="studio-setting-section">
        <header class="studio-section-heading"><span>§ 01</span><h2>{{ t('profile.basicsTitle') }}</h2><p>{{ t('profile.basicsDescription') }}</p></header>
        <div class="studio-profile-basics">
          <div><ProfileAvatarCard :user="user" embedded /></div>
          <div><ProfileEditForm :initial-username="user?.username || ''" embedded /></div>
        </div>
      </section>
      <section id="profile-logins" data-testid="profile-auth-bindings-panel" class="studio-setting-section">
        <header class="studio-section-heading"><span>§ 02</span><h2>登录方式绑定</h2><p>查看当前绑定状态，将更多登录方式关联到这个账号。</p></header>
        <ProfileIdentityBindingsSection :user="user" :linuxdo-enabled="linuxdoEnabled" :dingtalk-enabled="dingtalkEnabled" :oidc-enabled="oidcEnabled" :oidc-provider-name="oidcProviderName" :wechat-enabled="wechatEnabled" :wechat-open-enabled="wechatOpenEnabled" :wechat-mp-enabled="wechatMpEnabled" embedded compact hide-heading />
      </section>
      <div data-testid="profile-side-column">
        <section v-if="sourceHints.length" class="studio-profile-sources">
          <h3>{{ t('profile.linkedProfileSources') }}</h3><p>{{ t('profile.linkedProfileSourcesDescription') }}</p>
          <div v-for="hint in sourceHints" :key="hint.key" class="flex items-center gap-2 mt-3"><Icon name="link" size="sm" /><span>{{ hint.text }}</span></div>
        </section>
      </div>
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ProfileAvatarCard from '@/components/user/profile/ProfileAvatarCard.vue'
import ProfileEditForm from '@/components/user/profile/ProfileEditForm.vue'
import ProfileIdentityBindingsSection from '@/components/user/profile/ProfileIdentityBindingsSection.vue'
import type { User, UserAuthBindingStatus, UserAuthProvider, UserProfileSourceContext } from '@/types'

const props = withDefaults(defineProps<{
  user: User | null
  linuxdoEnabled?: boolean
  dingtalkEnabled?: boolean
  oidcEnabled?: boolean
  oidcProviderName?: string
  wechatEnabled?: boolean
  wechatOpenEnabled?: boolean
  wechatMpEnabled?: boolean
}>(), {
  linuxdoEnabled: false,
  dingtalkEnabled: false,
  oidcEnabled: false,
  oidcProviderName: 'OIDC',
  wechatEnabled: false,
  wechatOpenEnabled: undefined,
  wechatMpEnabled: undefined,
})

const { t } = useI18n()

function normalizeBindingStatus(binding: boolean | UserAuthBindingStatus | undefined): boolean | null {
  if (typeof binding === 'boolean') {
    return binding
  }
  if (!binding) {
    return null
  }
  if (typeof binding.bound === 'boolean') {
    return binding.bound
  }
  return Boolean(binding.provider_subject || binding.issuer || binding.provider_key)
}

function isEmailBound(user: User | null | undefined): boolean {
  if (typeof user?.email_bound === 'boolean') {
    return user.email_bound
  }

  const nested = user?.auth_bindings?.email ?? user?.identity_bindings?.email
  const normalized = normalizeBindingStatus(nested)
  return normalized ?? false
}

const avatarUrl = computed(() => props.user?.avatar_url?.trim() || '')
const displayName = computed(() => props.user?.username?.trim() || props.user?.email?.trim() || t('profile.user'))
const primaryEmailDisplay = computed(() => {
  const email = props.user?.email?.trim() || ''
  if (!email) {
    return ''
  }
  if (email.endsWith('.invalid') && !isEmailBound(props.user)) {
    return ''
  }
  return email
})
const avatarInitial = computed(() => displayName.value.charAt(0).toUpperCase() || 'U')
const memberSinceLabel = computed(() => {
  const raw = props.user?.created_at?.trim()
  if (!raw) {
    return '-'
  }

  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) {
    return '-'
  }

  return new Intl.DateTimeFormat(undefined, {
    year: 'numeric',
    month: 'short',
  }).format(date)
})

const providerLabels = computed<Record<UserAuthProvider, string>>(() => ({
  email: t('profile.authBindings.providers.email'),
  linuxdo: t('profile.authBindings.providers.linuxdo'),
  dingtalk: t('profile.authBindings.providers.dingtalk'),
  oidc: t('profile.authBindings.providers.oidc', { providerName: props.oidcProviderName }),
  wechat: t('profile.authBindings.providers.wechat'),
  github: 'GitHub',
  google: 'Google'
}))

function formatCurrency(value: number): string {
  return `$${value.toFixed(2)}`
}

function normalizeProvider(value: string): UserAuthProvider | null {
  const normalized = value.trim().toLowerCase()
  if (
    normalized === 'email' ||
    normalized === 'linuxdo' ||
    normalized === 'dingtalk' ||
    normalized === 'wechat' ||
    normalized === 'github' ||
    normalized === 'google'
  ) {
    return normalized
  }
  if (normalized === 'oidc' || normalized.startsWith('oidc:') || normalized.startsWith('oidc/')) {
    return 'oidc'
  }
  return null
}

function readObjectString(source: Record<string, unknown>, ...keys: string[]): string {
  for (const key of keys) {
    const value = source[key]
    if (typeof value === 'string' && value.trim()) {
      return value.trim()
    }
  }
  return ''
}

function resolveThirdPartySource(
  rawSource: string | UserProfileSourceContext | null | undefined
): { provider: UserAuthProvider; label: string } | null {
  if (!rawSource) {
    return null
  }

  if (typeof rawSource === 'string') {
    const provider = normalizeProvider(rawSource)
    if (!provider || provider === 'email') {
      return null
    }
    return {
      provider,
      label: providerLabels.value[provider]
    }
  }

  const sourceRecord = rawSource as Record<string, unknown>
  const provider = normalizeProvider(
    readObjectString(sourceRecord, 'provider', 'source', 'provider_type', 'auth_provider')
  )
  if (!provider || provider === 'email') {
    return null
  }

  const explicitLabel = readObjectString(
    sourceRecord,
    'provider_label',
    'label',
    'provider_name',
    'providerName'
  )

  return {
    provider,
    label: explicitLabel || providerLabels.value[provider]
  }
}

const sourceHints = computed(() => {
  const currentUser = props.user
  if (!currentUser) {
    return []
  }

  const hints: Array<{ key: string; text: string }> = []
  const avatarSource = resolveThirdPartySource(
    currentUser.profile_sources?.avatar ?? currentUser.avatar_source
  )
  const usernameSource = resolveThirdPartySource(
    currentUser.profile_sources?.username ??
      currentUser.profile_sources?.display_name ??
      currentUser.profile_sources?.nickname ??
      currentUser.display_name_source ??
      currentUser.username_source ??
      currentUser.nickname_source
  )

  if (avatarSource) {
    hints.push({
      key: 'avatar',
      text: t('profile.authBindings.source.avatar', { providerName: avatarSource.label })
    })
  }

  if (usernameSource) {
    hints.push({
      key: 'username',
      text: t('profile.authBindings.source.username', { providerName: usernameSource.label })
    })
  }

  return hints
})
</script>
