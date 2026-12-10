<template>
  <header class="studio-page-intro" :class="{ 'is-compact': compact }">
    <div class="studio-page-intro__copy">
      <p v-if="eyebrow" class="studio-page-intro__eyebrow">{{ eyebrow }}</p>
      <div class="studio-page-intro__title-row">
        <h1 class="studio-page-intro__title">{{ title }}</h1>
        <slot name="badge" />
      </div>
      <p v-if="subText" class="studio-page-intro__sub">{{ subText }}</p>
      <div v-if="$slots.actions" class="studio-page-intro__actions">
        <slot name="actions" />
      </div>
    </div>
    <div class="studio-page-intro__side">
      <slot name="aside" />
      <div v-if="mascot" class="studio-page-intro__mascot" aria-hidden="true">
        <KittyMascotSvg :variant="mascot" :size="compact ? 122 : 136" />
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import KittyMascotSvg, { type KittyMascotVariant } from './KittyMascotSvg.vue'

const props = withDefaults(
  defineProps<{
    eyebrow?: string
    title: string
    subtitle?: string
    description?: string
    mascot?: KittyMascotVariant | ''
    compact?: boolean
  }>(),
  {
    eyebrow: '',
    subtitle: '',
    description: '',
    mascot: 'geek',
    compact: false,
  }
)

const subText = computed(() => props.subtitle || props.description)
</script>
