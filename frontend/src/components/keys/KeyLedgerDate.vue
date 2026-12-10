<template>
  <time class="key-date" :datetime="value" :title="formatDateTime(value)">
    <span>{{ formatDateOnly(value) }}</span><small>{{ formatTime(value) }}</small>
  </time>
</template>

<script setup lang="ts">
import { formatDateOnly, formatDateTime, formatTime } from '@/utils/format'
defineProps<{ value: string }>()
</script>
