<template>
  <div class="studio-monitor-signal" :class="{ 'is-warning': warning, 'is-empty': !active }" data-testid="monitor-signal" aria-hidden="true">
    <svg viewBox="0 0 1000 58" preserveAspectRatio="none" fill="none">
      <path v-if="active" d="M0 31H65L82 28L99 31H112L124 13L137 45L149 27L163 31H230L241 27L254 32H311L327 26L339 32L356 28L368 31H467L486 28L500 31H519L533 13L547 45L560 27L576 31H690L703 26L718 32H763L782 28L799 31H816L832 13L846 45L859 27L875 31H1000" vector-effect="non-scaling-stroke" />
      <path v-else d="M0 31H1000" stroke-dasharray="4 5" vector-effect="non-scaling-stroke" />
    </svg>
    <span v-if="active" class="studio-monitor-signal__scanner" />
  </div>
</template>
<script setup lang="ts">
withDefaults(defineProps<{ active?: boolean; warning?: boolean }>(), { active: true, warning: false })
</script>
