<template>
  <section class="studio-monitor-summary" :class="{ 'is-warning': abnormal > 0 }" data-testid="monitor-summary">
    <header class="studio-monitor-summary__header">
      <div><p class="studio-monitor-summary__eyebrow">总体状态</p><h2><span class="studio-monitor-summary__dot" :class="{ 'is-unknown': !total || healthy + abnormal === 0 }" />{{ !total ? '暂无监控数据' : abnormal ? '部分异常' : healthy ? '运行正常' : '等待采样' }}</h2><p class="studio-monitor-summary__description">{{ description }}</p></div>
      <div class="studio-monitor-summary__controls"><slot name="controls" /></div>
    </header>
    <div class="studio-monitor-summary__signal"><MonitorSignal :active="active ?? (healthy + abnormal > 0)" :warning="abnormal > 0" /></div>
    <dl class="studio-monitor-summary__stats">
      <div><dt>监控项</dt><dd data-testid="monitor-total">{{ total }}</dd></div>
      <div><dt>正常</dt><dd data-testid="monitor-healthy">{{ healthy }}</dd></div>
      <div><dt>异常</dt><dd data-testid="monitor-abnormal">{{ abnormal }}</dd></div>
      <div :title="availability == null ? '所选统计周期内没有足够采样，不推算可用率。' : '有样本监控项的可用率算术平均，未采样项不参与。'"><dt>平均 {{ rangeLabel || '7 天' }}可用率</dt><dd data-testid="monitor-availability">{{ availability == null ? '—' : availability.toFixed(2) + '%' }}</dd></div>
    </dl>
    <div v-if="$slots.context" class="studio-monitor-summary__context"><slot name="context" /></div>
  </section>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import MonitorSignal from './MonitorSignal.vue'
const props = defineProps<{ total:number; healthy:number; abnormal:number; unknown?:number; availability:number|null; rangeLabel?:string; active?:boolean }>()
const description = computed(() => !props.total ? '等待监控配置或有效采样。' : `${props.total} 个监控项中${props.abnormal ? `有 ${props.abnormal} 个最近一次检测异常` : props.healthy ? '已检测项目运行正常' : '尚无可判断状态'}${props.unknown ? `，${props.unknown} 个待采样` : ''}。`)
</script>
