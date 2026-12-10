<template>
  <svg
    v-studio-greeting:icon
    class="studio-icon shrink-0"
    :class="sizes[size]"
    :data-studio-icon="name"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.6"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
    focusable="false"
  >
    <path class="studio-greeting-art" :d="glyphs[name]" />
  </svg>
</template>

<script setup lang="ts">
import { vStudioGreeting } from '@/utils/studioGreeting'

// Drawn on a common 24px grid so navigation silhouettes stay legible at 16–18px.
const glyphs = {
  home: 'M3 11.5 12 4l9 7.5M5.5 10.5v7.75A1.75 1.75 0 0 0 7.25 20h9.5a1.75 1.75 0 0 0 1.75-1.75V10.5M10 20v-5a2 2 0 0 1 4 0v5',
  key: 'M14.5 8.5a5 5 0 1 1-10 0 5 5 0 0 1 10 0Zm-2 4 7.5 7.5m-4.5-4.5 2-2m.5 4.5 2-2M8.25 7.25h.01',
  chart: 'M4 4v14a2 2 0 0 0 2 2h14M8 15v-3m4 3V8m4 7v-5m4 5V5',
  pulse: 'M3 12h4l2.5-5 3 10 2.5-5H21M18.5 5.5a9 9 0 0 0-13 0m0 13a9 9 0 0 0 13 0',
  channels: 'M4 12h5m6 0h5M9 9h6v6H9zM4 9v6m16-6v6M12 9V5m-2 0h4m-2 10v4m-2 0h4',
  ledger: 'M7 4h11a2 2 0 0 1 2 2v13H7a2.5 2.5 0 0 1-2.5-2.5v-10A2.5 2.5 0 0 1 7 4Zm1 0v15m3-10h5m-5 4h5M5 17h3',
  creditCard: 'M4 6h16a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1Zm-1 4h18M6.5 14.5h4',
  wallet: 'M20.5 9V7A2 2 0 0 0 18.5 5H6a2.5 2.5 0 1 0 0 5h14.5V17a2 2 0 0 1-2 2H6a2.5 2.5 0 0 1-2.5-2.5v-9m17 5h-4a1.75 1.75 0 0 0 0 3.5h4m-4-1.75h.01',
  recharge: 'M12 8V3m-2.5 2.5L12 3l2.5 2.5M5 10h14a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2Zm2 4.5h4m5 0h1',
  ticket: 'M3 7h18v3.25a1.75 1.75 0 0 0 0 3.5V17H3v-3.25a1.75 1.75 0 0 0 0-3.5ZM15 9.5v.01m0 2.49v.01m0 2.49v.01M7 12h4',
  receipt: 'M6 4h12v16l-3-2-3 2-3-2-3 2V4Zm3.5 4h5m-5 4h5',
  subscription: 'M6 5h12a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2Zm-2 5h16M8 3.5v3m8-3v3m-6 8 1.5 1.5 2.5-2.5',
  user: 'M12 12a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7Zm-7 7a7 5 0 0 1 14 0',
  users: 'M9.5 12a3.25 3.25 0 1 0 0-6.5 3.25 3.25 0 0 0 0 6.5ZM3.5 19a6 5 0 0 1 12 0m.8-13.2a3 3 0 0 1 0 5.8m1.7 2.4a5 5 0 0 1 2.5 5',
  invite: 'M9.25 12a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7ZM3 19a6.25 5 0 0 1 12.5 0M18 8v7m-3.5-3.5h7',
  gift: 'M4 10h16v3H4zm2 3v6h12v-6m-6-3v9m0-9H9a2 2 0 1 1 2-2Zm0 0h3a2 2 0 1 0-2-2Z',
  chat: 'M7 5h10a4 4 0 0 1 4 4v4a4 4 0 0 1-4 4h-5l-5 3v-3a4 4 0 0 1-4-4V9a4 4 0 0 1 4-4Zm.5 6h.01m4.49 0h.01m4.49 0h.01',
  inbox: 'M7 5h10l3.5 7.5V18a1 1 0 0 1-1 1h-15a1 1 0 0 1-1-1v-5.5L7 5Zm-3.5 7.5H9l1.5 2.5h3l1.5-2.5h5.5',
  bell: 'M6.5 9a5.5 5.5 0 0 1 11 0v3l2 4H4.5l2-4V9Zm3.5 10a2.5 2.5 0 0 0 4 0M12 2.5v1',
  sun: 'M16 12a4 4 0 1 1-8 0 4 4 0 0 1 8 0Zm-4-9v2m0 14v2m-9-9h2m14 0h2M5.6 5.6 7 7m10 10 1.4 1.4m0-12.8L17 7M7 17l-1.4 1.4',
  moon: 'M14.3 18.6a7.6 7.6 0 0 1-7.35-11.7 8.1 8.1 0 1 0 10.15 10.85 7.5 7.5 0 0 1-2.8.85ZM16.5 4v6m-3-3h6m.5 4.5h.01',
  globe: 'M20.5 12a8.5 8.5 0 1 1-17 0 8.5 8.5 0 0 1 17 0Zm-17 0h17M12 3.5c-4.8 4.5-4.8 12.5 0 17 4.8-4.5 4.8-12.5 0-17Z',
  photo: 'M5 4.5h14a1.5 1.5 0 0 1 1.5 1.5v12a1.5 1.5 0 0 1-1.5 1.5H5A1.5 1.5 0 0 1 3.5 18V6A1.5 1.5 0 0 1 5 4.5Zm-1.5 11 5-5 4.5 5 3-3 4.5 5M16 8h.01',
  film: 'M5 4h14a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1Zm2-0v16M17 4v16M4 8h3M4 12h3m-3 4h3M17 8h3m-3 4h3m-3 4h3m-9-7 4 3-4 3V9Z',
  grid: 'M5 5h5v5H5zM14 5h5v5h-5zM5 14h5v5H5zM14 14h5v5h-5z',
  book: 'M12 7c-2.25-2.5-5.6-2.5-9-1v12c3.4-1.5 6.75-1.5 9 1 2.25-2.5 5.6-2.5 9-1V6c-3.4-1.5-6.75-1.5-9 1Zm0 0v12',
  menu: 'M4 5h16v14H4zM9 5v14M13 10h4m-4 4h3',
  search: 'M15.5 10a5.5 5.5 0 1 1-11 0 5.5 5.5 0 0 1 11 0Zm-1.6 3.9 5.6 5.6',
  settings: 'M4 6h7m4 0h5M4 12h2m4 0h10M4 18h10m4 0h2M15 6a2 2 0 1 1-4 0 2 2 0 0 1 4 0ZM10 12a2 2 0 1 1-4 0 2 2 0 0 1 4 0ZM18 18a2 2 0 1 1-4 0 2 2 0 0 1 4 0Z',
  folder: 'M3.5 6h6l2 2h9v10h-17V6Z',
  server: 'M4 5h16v5H4zm0 9h16v5H4zm3-6.5h.01m0 9h.01M11 7.5h6m-6 9h6',
  plug: 'M8 4v4m8-4v4M6 8h12v3a6 6 0 0 1-12 0Zm6 9v3',
  flask: 'M9 4h6m-5 0v6l-4.5 7.5A1.65 1.65 0 0 0 7 20h10a1.65 1.65 0 0 0 1.5-2.5L14 10V4m-6 10h8',
  shield: 'M12 3.5 20 7v4.5c0 4-3.5 7.2-8 9-4.5-1.8-8-5-8-9V7Zm-3 8.5 2 2 4-4',
  dollar: 'M20.5 12a8.5 8.5 0 1 1-17 0 8.5 8.5 0 0 1 17 0Zm-8.5-5v10m2.75-8H11a1.5 1.5 0 0 0 0 3h2a1.5 1.5 0 0 1 0 3H9.25',
  price: 'M4.5 5.5h6l9 9-5 5-10-9v-5Zm3 3h.01',
  chevronDown: 'm7 10 5 5 5-5',
  collapse: 'M19 5h-4a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h4M11 12H4m4-4-4 4 4 4',
  expand: 'M5 5h4a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5m8-7h7m-4-4 4 4-4 4',
  arrowRight: 'M5 12h14m-5-5 5 5-5 5',
  logout: 'M12 5H5v14h7m-2-7h10m-4-4 4 4-4 4',
  help: 'M20.5 12a8.5 8.5 0 1 1-17 0 8.5 8.5 0 0 1 17 0ZM9.8 9a2.25 2.25 0 1 1 3.45 2c-.75.51-1.25 1-1.25 2m0 3h.01',
  check: 'm5 12 4 4L19 6',
  x: 'm6 6 12 12M18 6 6 18',
} as const

export type StudioIconName = keyof typeof glyphs

const sizes = { xs: 'size-3', sm: 'size-4', md: 'size-[18px]', lg: 'size-5', xl: 'size-6' } as const

withDefaults(defineProps<{ name: StudioIconName; size?: keyof typeof sizes }>(), { size: 'md' })
</script>
