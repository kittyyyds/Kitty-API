<template>
  <button type="button" class="key-action" :class="{ 'key-action--primary': primary }" :title="label" :aria-label="label">
    <Icon :name="icon" size="sm" aria-hidden="true" />
    <span :class="primary ? undefined : 'key-action-caption sr-only'">{{ label }}</span>
  </button>
</template>

<script setup lang="ts">
import Icon from '@/components/icons/Icon.vue'
defineProps<{ icon: InstanceType<typeof Icon>['$props']['name']; label: string; primary?: boolean }>()
</script>
