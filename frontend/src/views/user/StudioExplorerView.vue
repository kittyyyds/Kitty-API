<script setup lang="ts">
import AppLayout from '@/components/layout/AppLayout.vue'
import { studioSections } from '@/features/studio-demo/catalog'
import { useAuthStore } from '@/stores/auth'
const auth = useAuthStore()
</script>
<template>
  <AppLayout>
    <div class="space-y-10">
      <p class="rounded-xl border border-dashed border-[var(--studio-line-strong)] p-4 text-sm leading-7 text-[var(--studio-ink-muted)]">这是本地全站预览目录。所有余额、订单和调用记录均为演示数据。优惠券、检测策略、视频任务与部分媒体配置为显式只读模拟，尚不代表对应生产接口已实现。功能开关关闭的页面仍按原系统规则限制访问。</p>
      <section v-for="section in studioSections.filter(s => auth.isAdmin || !['运营与管理','机器人管理'].includes(s.title))" :key="section.title">
        <h2 class="studio-serif text-2xl">{{ section.title }}</h2>
        <p class="mb-4 mt-2 text-sm text-[var(--studio-ink-muted)]">{{ section.description }}</p>
        <div class="studio-route-grid">
          <RouterLink v-for="[label,path] in section.routes" :key="path" :to="path" class="studio-route-link">
            <span>{{ label }}<code>{{ path }}</code></span><span aria-hidden="true">↗</span>
          </RouterLink>
        </div>
      </section>
    </div>
  </AppLayout>
</template>
