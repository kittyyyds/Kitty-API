<template>
  <div class="empty-state studio-empty-state py-12 text-center">
    <div class="mb-3 inline-flex flex-col items-center justify-center">
      <KittyMascotSvg variant="sleepy" :size="86" />
    </div>
    <h3 class="studio-empty-state__title text-base font-semibold">
      {{ displayTitle }}
    </h3>
    <p v-if="displayDescription" class="studio-empty-state__desc mt-1.5 max-w-sm mx-auto text-sm">
      {{ displayDescription }}
    </p>
    <div v-if="actionText || $slots.action" class="mt-5">
      <slot name="action">
        <component
          :is="actionTo ? 'router-link' : 'button'"
          v-if="actionText"
          :to="actionTo"
          class="btn btn-primary"
          @click="!actionTo && $emit('action')"
        >
          <Icon name="plus" size="sm" class="mr-1.5" :stroke-width="2" />
          {{ actionText }}
        </component>
      </slot>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Component } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import KittyMascotSvg from '@/components/common/KittyMascotSvg.vue'

interface Props {
  icon?: Component | string
  title?: string
  description?: string
  message?: string
  actionText?: string
  actionTo?: string | Record<string, unknown>
}

const props = withDefaults(defineProps<Props>(), {
  description: ''
})

defineEmits<{
  action: []
}>()

const { t } = useI18n()

const displayTitle = computed(() => props.title || t('common.noData'))
const displayDescription = computed(() => props.description || props.message || '')
</script>

<style scoped>
.studio-empty-state__title {
  font-family: var(--studio-font-editorial, "Noto Serif SC", Georgia, serif);
  font-size: 18px;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: var(--studio-ink, #20211d);
}

.studio-empty-state__desc {
  color: var(--studio-ink-muted, #727469);
}
</style>
