<template>
  <div class="kitty-notfound-page flex min-h-screen items-center justify-center px-4">
    <div class="kitty-notfound-card text-center">
      <div class="kitty-notfound-eyebrow">ERROR 404 · PAGE NOT FOUND</div>
      <div class="kitty-notfound-illust">
        <span class="kitty-notfound-digits" aria-hidden="true">404</span>
        <div class="kitty-notfound-mascot">
          <KittyMascotSvg variant="sleepy" :size="92" />
        </div>
      </div>
      <h1 class="kitty-notfound-title">{{ t('errors.pageNotFound') }}</h1>
      <p class="kitty-notfound-desc">当前访问的页面路径不存在或已迁移，可返回上一页或前往工作台首页。</p>
      <div class="mt-7 flex flex-wrap items-center justify-center gap-3">
        <button type="button" @click="goBack" class="btn btn-secondary">
          <Icon name="arrowLeft" size="sm" class="mr-1.5" />
          返回上一页
        </button>
        <router-link to="/dashboard" class="btn btn-primary">
          <Icon name="home" size="sm" class="mr-1.5" />
          回到仪表盘
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import KittyMascotSvg from '@/components/common/KittyMascotSvg.vue'

const { t } = useI18n()
const router = useRouter()

function goBack(): void {
  router.back()
}
</script>

<style scoped>
.kitty-notfound-page {
  background: var(--studio-canvas, #f7f7f2);
  color: var(--studio-ink, #141413);
}
.kitty-notfound-card {
  max-width: 480px;
  width: 100%;
  padding: 44px 36px;
  border-radius: 26px;
  background: var(--studio-surface, #fffefa);
  border: 1px solid var(--studio-line, #e4e3da);
  box-shadow: 0 18px 48px rgba(20, 20, 19, 0.05);
}
.kitty-notfound-eyebrow {
  font-family: var(--font-mono);
  font-size: 11px;
  letter-spacing: 0.14em;
  color: var(--studio-accent, #a85432);
  margin-bottom: 12px;
}
.kitty-notfound-illust {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 136px;
  margin-bottom: 12px;
}
.kitty-notfound-digits {
  font-family: var(--font-serif);
  font-size: 122px;
  font-weight: 700;
  line-height: 1;
  letter-spacing: -0.04em;
  color: rgba(20, 20, 19, 0.06);
  user-select: none;
}
.kitty-notfound-mascot {
  position: absolute;
  display: flex;
  align-items: center;
  justify-content: center;
}
.kitty-notfound-title {
  font-family: var(--font-serif);
  font-size: 26px;
  font-weight: 600;
  margin-bottom: 8px;
}
.kitty-notfound-desc {
  font-size: 13.5px;
  line-height: 1.65;
  color: var(--studio-ink-muted, #6f6e66);
}
</style>
