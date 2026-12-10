<template>
  <aside class="dashboard-api-guide" data-testid="home-api-guide" aria-labelledby="dashboard-api-guide-title">
    <header><p class="studio-eyebrow">接入指南</p><h2 id="dashboard-api-guide-title">API 接入</h2><p>创建密钥，并在客户端配置 API 地址。</p></header>
    <div class="dashboard-api-guide__step"><span class="studio-step-dot">01</span><div><h3>准备你的 API 密钥</h3><p>在密钥页创建，并选择要使用的分组。</p></div><router-link to="/keys?create=1" class="studio-outline-pill">创建 ↗</router-link></div>
    <div class="dashboard-api-guide__step"><span class="studio-step-dot">02</span><div><h3>填写连接地址</h3><span class="studio-eyebrow">BASE URL</span></div></div>
    <div class="dashboard-api-guide__endpoint"><code data-testid="guide-base-url">{{ baseUrl }}</code><button type="button" aria-label="复制 API 地址" @click="copyToClipboard(baseUrl)"><Icon name="copy" size="sm" /></button></div>
    <div class="dashboard-api-guide__code">
      <div><span><i aria-hidden="true" /> cURL · 查看可用模型</span><button type="button" @click="copyToClipboard(curl)">复制 <Icon name="copy" size="xs" /></button></div>
      <pre data-testid="guide-curl"><code>{{ curl }}</code></pre>
    </div>
    <p class="dashboard-api-guide__hint">将 YOUR_API_KEY 替换为你的 API 密钥。</p>
    <footer><router-link to="/usage" class="studio-outline-pill"><Icon name="chartBar" size="xs" /> 使用记录 ↗</router-link><router-link to="/redeem" class="studio-outline-pill"><Icon name="gift" size="xs" /> 兑换余额 ↗</router-link></footer>
  </aside>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import { dashboardConnection } from './dashboardConnection'
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()
const connection = computed(() => dashboardConnection(appStore.cachedPublicSettings ?? { api_base_url: appStore.apiBaseUrl }))
const baseUrl = computed(() => connection.value.baseUrl)
const curl = computed(() => connection.value.curl)
</script>
