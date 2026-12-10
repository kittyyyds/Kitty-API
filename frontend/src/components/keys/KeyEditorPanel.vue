<template>
  <BaseDialog :show="show" :title="title" width="normal" content-class="studio-key-dialog key-editor-dialog" @close="$emit('close')">
    <slot /><template #footer><slot name="footer" /></template>
  </BaseDialog>
</template>
<script setup lang="ts">
import BaseDialog from '@/components/common/BaseDialog.vue'
defineProps<{ show: boolean; title: string }>()
defineEmits<{ close: [] }>()
</script>
