<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { studioDemo } from '@/features/studio-demo/mode'
const props = defineProps<{ mode: 'login' | 'register' }>()
const { locale } = useI18n()
const chinese = computed(() => locale.value.startsWith('zh'))
const title = computed(() => chinese.value ? (props.mode === 'login' ? '欢迎回来' : '创建你的账户') : (props.mode === 'login' ? 'Welcome back' : 'Create your account'))
</script>
<template>
  <AuthLayout data-hr-auth>
    <div class="mb-7">
      <p class="mb-2 font-mono text-[10px] tracking-[.15em] text-[var(--studio-ink-muted)]">KITTY ACCOUNT · {{ mode === 'login' ? 'SIGN IN' : 'GET STARTED' }}</p>
      <h1 class="studio-serif text-3xl text-[var(--studio-ink)]">{{ title }}</h1>
      <p class="mt-3 text-sm leading-relaxed text-[var(--studio-ink-muted)]">{{ chinese ? '一个账户，连接你的模型、用量与灵感。' : 'One account for your models, usage, and ideas.' }}</p>
      <p v-if="studioDemo" class="studio-demo-notice mt-4 !mb-0">本地演示环境 · 请勿填写真实凭据</p>
    </div>
    <slot />
    <template #footer>
      <slot name="footer" />
      <nav class="mt-5 flex items-center justify-center gap-5 text-xs" aria-label="账户导航">
        <RouterLink to="/home">{{ chinese ? '返回首页' : 'Home' }}</RouterLink>
        <RouterLink to="/model-plaza">{{ chinese ? '模型价格' : 'Models' }}</RouterLink>
        <RouterLink :to="mode === 'login' ? '/register' : '/login'">{{ mode === 'login' ? (chinese ? '注册账户' : 'Register') : (chinese ? '登录账户' : 'Sign in') }}</RouterLink>
      </nav>
    </template>
  </AuthLayout>
</template>
