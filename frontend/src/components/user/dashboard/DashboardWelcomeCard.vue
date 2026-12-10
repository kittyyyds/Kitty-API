<template>
  <header class="studio-welcome">
    <div class="studio-welcome__main">
      <p class="studio-welcome__eyebrow">
        <span>工作台</span>
        <span class="studio-welcome__dot">·</span>
        <span>{{ dateLabel }}</span>
      </p>
      <h1 class="studio-welcome__title">{{ greetingPrefix }}{{ displayName ? `，${displayName}` : '' }}</h1>
      <p class="studio-welcome__sub">
        欢迎回到 <strong>Kitty奇妙屋</strong> 工作台。余额、用量与站内公告都在这一页。
      </p>
      <p class="mt-2 text-xs text-[var(--studio-ink-muted)]" data-testid="daily-quote">{{ quote }}</p>

    </div>
    <div class="studio-welcome__aside">
      <div class="studio-welcome__mascot" aria-hidden="true"><KittyMascotSvg variant="coffee" :size="136" /></div>
      <RouterLink class="btn btn-primary studio-welcome__create" to="/keys?create=1"><Icon name="plus" size="sm" />创建 API 密钥</RouterLink>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { homeMessages } from '@/i18n/homeOverview'
import KittyMascotSvg from '@/components/common/KittyMascotSvg.vue'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(defineProps<{
  name?: string
  username?: string
  email?: string
  accountId?: number
  rechargeEnabled?: boolean
  isSimple?: boolean
}>(), {
  name: '',
  username: '',
  email: '',
  rechargeEnabled: false,
  isSimple: false,
})

const { locale } = useI18n()
const now = ref(new Date())
const quote = computed(() => {
  const entries = Object.values(locale.value?.startsWith('en') ? homeMessages.en.quotes : homeMessages.zh.quotes)
  const date = now.value
  const day = Math.floor(Date.UTC(date.getFullYear(),date.getMonth(),date.getDate()) / 86400000)
  return entries[day % entries.length]
})

const displayName = computed(() => {
  const candidate = props.name || props.username || (props.email ? props.email.split('@')[0] : '')
  return candidate?.trim() || ''
})

const greetingPrefix = computed(() => {
  const h = now.value.getHours()
  if (locale.value?.startsWith('en')) {
    if (h < 12) return 'Good morning'
    if (h < 18) return 'Good afternoon'
    return 'Good evening'
  }
  if (h >= 5 && h < 11) return '早安'
  if (h >= 11 && h < 14) return '午安'
  if (h >= 14 && h < 19) return '下午好'
  if (h >= 19) return '晚上好'
  return '夜深了'
})

const dateLabel = computed(() => {
  try {
    return new Intl.DateTimeFormat(locale.value?.startsWith('en') ? 'en-US' : 'zh-CN', {
      month: 'long',
      day: 'numeric',
      weekday: 'long',
    }).format(now.value)
  } catch {
    return ''
  }
})

let timer: ReturnType<typeof setInterval> | null = null
const tick = () => { now.value = new Date() }
onMounted(() => {
  timer = setInterval(tick, 30_000)
  document.addEventListener('visibilitychange', tick)
})
onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
  document.removeEventListener('visibilitychange', tick)
})
</script>
