<template>
  <Teleport to="body">
    <div ref="panel" class="is-popover" :style="position" :role="role" :aria-label="label" @keydown.esc.stop.prevent="close" @keydown="handleKeys">
      <slot />
    </div>
  </Teleport>
</template>
<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, nextTick, type CSSProperties } from 'vue'
const props = withDefaults(defineProps<{ anchor: HTMLElement | null; label: string; width?: number; role?: string }>(), { width: 380, role: 'dialog' })
const emit = defineEmits<{ close: [] }>()
const panel = ref<HTMLElement | null>(null)
const position = ref<CSSProperties>({ visibility: 'hidden' })
function update() {
  if (!props.anchor) return
  const rect = props.anchor.getBoundingClientRect()
  const width = Math.min(props.width, window.innerWidth - 24)
  const above = rect.top - 16
  const below = window.innerHeight - rect.bottom - 16
  const up = above >= Math.min(300, below)
  position.value = { position: 'fixed', width: `${width}px`, left: `${Math.max(12, Math.min(rect.left, window.innerWidth - width - 12))}px`,
    maxHeight: `${Math.max(100, Math.min(470, up ? above : below))}px`,
    ...(up ? { bottom: `${window.innerHeight - rect.top + 8}px` } : { top: `${rect.bottom + 8}px` }) }
}
function handleKeys(event: KeyboardEvent) {
  const target = event.target as HTMLElement
  if (!['ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key) || !target.matches('[role="option"], [role="radio"], [role="tab"]')) return
  const parent = target.closest('[role="listbox"], [role="radiogroup"], [role="tablist"]')
  const items = Array.from(parent?.querySelectorAll<HTMLElement>('[role="option"], [role="radio"], [role="tab"]') || [])
  if (!items.length) return
  event.preventDefault()
  const index = items.indexOf(target)
  const next = event.key === 'Home' ? 0 : event.key === 'End' ? items.length - 1 : (index + (event.key === 'ArrowUp' || event.key === 'ArrowLeft' ? -1 : 1) + items.length) % items.length
  items[next]?.focus({ preventScroll: true })
}
function close() { emit('close'); props.anchor?.focus() }
function outside(event: PointerEvent) { if (!panel.value?.contains(event.target as Node) && !props.anchor?.contains(event.target as Node)) emit('close') }
function keydown(event: KeyboardEvent) { if (event.key === 'Escape') { event.preventDefault(); close() } }
onMounted(async () => {
  await nextTick(); update()
  document.addEventListener('pointerdown', outside)
  document.addEventListener('keydown', keydown)
  window.addEventListener('resize', update)
  window.addEventListener('scroll', update, true)
  // Keep Tab inside the popup's first actionable item without trapping focus.
  panel.value?.querySelector<HTMLElement>('[aria-selected="true"], [aria-checked="true"], button:not(:disabled)')?.focus({ preventScroll: true })
})
onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', outside); document.removeEventListener('keydown', keydown)
  window.removeEventListener('resize', update); window.removeEventListener('scroll', update, true)
})
</script>
