<template>
  <KittyMascotEditorial :variant="variant" :size="size" />
</template>

<script setup lang="ts">
import KittyMascotEditorial from './mascot/KittyMascotEditorial.vue'

export type KittyMascotVariant =
  | 'coffee'
  | 'sleepy'
  | 'geek'
  | 'key'
  | 'analytics'
  | 'owl'
  | 'radar'
  | 'voucher'
  | 'wallet'
  | 'crown'
  | 'portrait'
  | 'ops'
  | 'chat'

withDefaults(defineProps<{
  variant?: KittyMascotVariant
  size?: number | string
}>(), { variant: 'coffee' })
</script>
