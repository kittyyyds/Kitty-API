<template>
  <span class="kitty-brand" :class="[`is-${size}`, { 'is-collapsed': collapsed }]">
    <span class="kitty-brand__mark" aria-hidden="true">
      <img :src="logoUrl" alt="" class="h-full w-full object-contain" />
    </span>
    <span v-if="!collapsed" class="kitty-brand__copy">
      <span class="kitty-brand__title-row">
        <span class="kitty-brand__name">{{ displayName }}</span>
        <span v-if="badge" class="kitty-brand__badge">{{ badge }}</span>
      </span>
      <span v-if="subtitle" class="kitty-brand__sub">{{ subtitle }}</span>
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { resolveBrandLogoUrl, resolveBrandDisplayName } from '@/utils/branding'

const props = withDefaults(
  defineProps<{
    name?: string
    logo?: string
    subtitle?: string
    badge?: string
    size?: 'sm' | 'md' | 'lg'
    collapsed?: boolean
  }>(),
  {
    name: '',
    logo: '',
    subtitle: '',
    badge: '',
    size: 'md',
    collapsed: false,
  }
)

const logoUrl = computed(() => resolveBrandLogoUrl(props.logo))
const displayName = computed(() => {
  return resolveBrandDisplayName(props.name)
})
</script>

<style scoped>
.kitty-brand {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  min-width: 0;
  color: var(--studio-ink, #20211d);
  user-select: none;
}

.kitty-brand__mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 29px;
  height: 29px;
  color: var(--studio-ink, #20211d);
  transform-origin: 50% 76%;
}

@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  .kitty-brand:hover .kitty-brand__mark {
    animation: kitty-brand-nod 410ms ease-out;
  }
}

@keyframes kitty-brand-nod {
  0%, 100% { transform: rotate(0) scale(1); }
  24% { transform: rotate(-9deg) scale(1.07); }
  50% { transform: rotate(6deg) scale(1.06); }
  73% { transform: rotate(-2deg) scale(1.02); }
}

.kitty-brand.is-sm .kitty-brand__mark {
  width: 32px;
  height: 32px;
}

.kitty-brand.is-lg .kitty-brand__mark {
  width: 35px;
  height: 35px;
}

.kitty-brand__copy {
  display: flex;
  flex-direction: column;
  min-width: 0;
  line-height: 1.35;
}

.kitty-brand__title-row {
  display: inline-flex;
  align-items: baseline;
  gap: 2px;
  min-width: 0;
}

.kitty-brand__name {
  font-family: var(--studio-font-sans, system-ui, sans-serif);
  font-size: 17.5px;
  font-weight: 600;
  letter-spacing: 0;
  color: var(--studio-ink, #20211d);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.kitty-brand.is-sm .kitty-brand__name {
  font-size: 16px;
}

.kitty-brand.is-lg .kitty-brand__name {
  font-size: 21px;
}

.kitty-brand__badge {
  margin-left: 6px;
  padding: 1px 6px;
  border-radius: 999px;
  border: 1px solid var(--studio-line-strong, #c9cabf);
  background: var(--studio-soft, #f7f7f2);
  font-family: var(--studio-font-mono, ui-monospace, monospace);
  font-size: 9.5px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--studio-accent, #c45100);
}

.kitty-brand__sub {
  margin-top: 2px;
  font-family: var(--studio-font-mono, ui-monospace, monospace);
  font-size: 9.5px;
  letter-spacing: 0.11em;
  text-transform: uppercase;
  color: var(--studio-ink-muted, #727469);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
