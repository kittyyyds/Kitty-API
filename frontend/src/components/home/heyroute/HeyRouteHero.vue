<script setup lang="ts">
import KittyMascotSvg from '@/components/common/KittyMascotSvg.vue'
import { studioDemo } from '@/features/studio-demo/mode'
import { primaryHeyRouteTools } from './heyRouteTools'
import type { HeyRouteCopy } from './heyRouteCopy'

withDefaults(defineProps<{
  copy: HeyRouteCopy['hero']
  siteName: string
  siteLogo: string
  isDark: boolean
  dashboardPath?: string
  actionLabel?: string
  catalogLabel?: string
  modelPlazaEnabled?: boolean
}>(), {
  dashboardPath: '/login', actionLabel: '进入控制台', catalogLabel: '模型价格', modelPlazaEnabled: false,
})
</script>

<template>
  <section id="hr-hero" class="hr-hero hr-stage" data-hr-section>
    <div class="hr-hero-content">
      <div class="hr-hero-main">
        <div class="hr-hero-copy">
          <p class="hr-hero-eyebrow">{{ siteName }} / MODELS, TOOLS &amp; ONE API</p>
          <p v-if="studioDemo" class="hr-hero-demo">LOCAL DEMO · 本地模拟数据预览</p>
          <h1><span>{{ copy.line1 }}</span><span>{{ copy.line2 }}</span></h1>
          <p class="hr-hero-description">{{ copy.description }}</p>
          <div class="hr-hero-actions">
            <RouterLink :to="dashboardPath" class="hr-hero-primary">{{ actionLabel }} <span aria-hidden="true">↗</span></RouterLink>
            <RouterLink v-if="modelPlazaEnabled" to="/model-plaza" class="hr-hero-secondary">{{ catalogLabel }} <span aria-hidden="true">↗</span></RouterLink>
          </div>
        </div>
        <aside class="hr-hero-sketch" aria-hidden="true">
          <span class="hr-sketch-index">EST. KITTY / 01</span>
          <KittyMascotSvg variant="coffee" :size="240" />
          <div class="hr-sketch-stamp"><span>ONE KEY.</span><span>ENDLESS POSSIBILITIES.</span></div>
        </aside>
      </div>
      <div class="hr-hero-bottom">
        <strong>{{ copy.compatible }}</strong>
        <div class="hr-tool-list">
          <span v-for="tool in primaryHeyRouteTools" :key="tool.slug" class="hr-tool-logo" :title="tool.name">
            <img :src="tool.src" :alt="tool.name" />
          </span>
        </div>
        <span>{{ copy.moreTools }}</span>
        <span class="hr-hero-footnote">OPENAI / ANTHROPIC / GEMINI</span>
      </div>
    </div>
  </section>
</template>

<style scoped>
.hr-hero.hr-stage { position:relative; display:flex; min-height:calc(100dvh - 20px); margin:10px; overflow:hidden; border:1px solid var(--hr-line-strong); border-radius:28px; color:var(--hr-ink); background:var(--hr-panel); }
.hr-hero-content { display:flex; flex-direction:column; justify-content:space-between; width:min(100%,1440px); margin:auto; padding:140px 54px 34px; min-height:inherit; }
.hr-hero-main { display:grid; grid-template-columns:minmax(0,1fr) 280px; gap:60px; align-items:center; padding:38px 0 58px; }
.hr-hero-eyebrow,.hr-hero-demo,.hr-sketch-index,.hr-sketch-stamp,.hr-hero-footnote { font-family:var(--studio-font-mono); font-size:11px; letter-spacing:.12em; }
.hr-hero-eyebrow { margin:0 0 28px; color:var(--hr-muted); text-transform:uppercase; }
.hr-hero-demo { margin:0 0 16px; color:var(--hr-focus); letter-spacing:.06em; }
.hr-hero h1 { margin:0; font-family:var(--studio-font-serif); font-size:clamp(44px,4.5vw,80px); font-weight:500; line-height:1.24; letter-spacing:-.025em; text-wrap:balance; }
.hr-hero h1 span { display:block; }
.hr-hero h1 span:last-child { color:var(--hr-focus); }
.hr-hero-description { max-width:620px; margin:26px 0 0; color:var(--hr-muted); line-height:1.85; font-size:15px; }
.hr-hero-actions { display:flex; flex-wrap:wrap; gap:12px; margin-top:28px; }
.hr-hero-actions a { display:inline-flex; gap:24px; align-items:center; justify-content:space-between; min-height:46px; padding:0 22px; border:1px solid var(--hr-ink); border-radius:999px; font-size:13px; font-weight:600; text-decoration:none; transition:transform .15s,box-shadow .15s; }
.hr-hero-primary { color:var(--hr-panel); background:var(--hr-ink); box-shadow:0 3px 0 var(--hr-line-strong); }
.hr-hero-secondary { color:var(--hr-ink); background:transparent; }
.hr-hero-actions a:hover { transform:translateY(-2px); box-shadow:0 4px 0 var(--hr-line-strong); }
.hr-hero-actions a:active { transform:translateY(1px); box-shadow:none; }
.hr-hero-sketch { display:flex; flex-direction:column; align-items:center; gap:22px; transform:rotate(3deg); }
.hr-sketch-index { color:var(--hr-muted); }
.hr-sketch-stamp { display:flex; flex-direction:column; align-items:center; gap:7px; padding:16px 20px; border-top:1px dashed var(--hr-line-strong); border-bottom:1px dashed var(--hr-line-strong); color:var(--hr-muted); font-size:9px; }
.hr-hero-bottom { display:flex; flex-wrap:wrap; align-items:center; gap:14px; padding-top:24px; border-top:1px solid var(--hr-line); font-size:12px; color:var(--hr-muted); }
.hr-tool-list { display:flex; gap:8px; }
.hr-tool-logo { display:grid; place-items:center; width:34px; height:34px; border:1px solid var(--hr-line); border-radius:9px; background:var(--hr-bg); }
.hr-tool-logo img { width:20px; height:20px; object-fit:contain; }
.hr-hero-footnote { margin-left:auto; font-size:9px; }
@media(max-width:1100px) { .hr-hero-main { grid-template-columns:minmax(0,1fr) 220px; gap:30px; } .hr-hero-sketch :deep(svg) { max-width:190px; height:auto!important; } }
@media(max-width:700px) { .hr-hero-content { padding:116px 22px 24px; } .hr-hero-main { grid-template-columns:minmax(0,1fr); gap:26px; padding:20px 0 36px; } .hr-hero h1 { font-size:clamp(30px,7.8vw,48px); } .hr-hero-eyebrow { font-size:9px; margin-bottom:22px; } .hr-hero-description { font-size:13px; margin-top:18px; } .hr-hero-sketch { flex-direction:row; justify-content:flex-end; gap:16px; transform:rotate(0); } .hr-hero-sketch :deep(svg) { width:84px!important; height:100px!important; } .hr-sketch-index { display:none; } .hr-sketch-stamp { font-size:8px; padding:10px; } .hr-hero-bottom { gap:10px; font-size:11px; } .hr-hero-footnote { flex-basis:100%; margin:4px 0 0; } .hr-hero-actions a { min-height:42px; padding:0 18px; } }
@media(prefers-reduced-motion:reduce) { .hr-hero-actions a { transition:none; } }
</style>
