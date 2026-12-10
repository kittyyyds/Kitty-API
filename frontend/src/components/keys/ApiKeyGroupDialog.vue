<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupOptionItem from '@/components/common/GroupOptionItem.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import type { Group, GroupPlatform } from '@/types'
import { isSelectableApiKeyGroup } from '@/utils/apiKeyCreatePreset'
import { getKeyGroupProvider, type KeyGroupProvider } from '@/utils/keyGroupProviders'
import { dialogLayer, isTopDialog, nextDialogId, registerDialog, unregisterDialog } from '@/components/common/dialogStack'

const props = withDefaults(defineProps<{
  modelValue: number | null
  groups: Group[]
  displayGroup?: Group | null
  userRates?: Record<number, number>
  inputId?: string
  accessibleLabel?: string
  showPlatformTabs?: boolean
}>(), { userRates: () => ({}), displayGroup: null, showPlatformTabs: true })
const emit = defineEmits<{ 'update:modelValue': [value: number] }>()
const { t, locale } = useI18n()
const titleId = nextDialogId()
const panelId = titleId + '-picker'
const zIndex = computed(() => dialogLayer(titleId, 60))
const copy = computed(() => String(locale?.value || 'zh').startsWith('zh')
  ? { all: '全部', close: '关闭分组选择', reset: '清除筛选' }
  : { all: 'All', close: 'Close group selection', reset: 'Clear filters' })
type Category = KeyGroupProvider | 'all'
const isOpen = ref(false)
const activeCategory = ref<Category>('all')
const searchQuery = ref('')
const focusedIndex = ref(0)
const triggerRef = ref<HTMLButtonElement | null>(null)
const panelRef = ref<HTMLElement | null>(null)
const searchRef = ref<HTMLInputElement | null>(null)
const viewport = ref({ top: 0, left: 0, width: 0, height: 0 })

const availableGroups = computed(() => props.groups.filter(isSelectableApiKeyGroup))
const selectedGroup = computed(() => availableGroups.value.find(group => group.id === props.modelValue)
  ?? (props.displayGroup?.id === props.modelValue ? props.displayGroup : null))
const searchedGroups = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase()
  return availableGroups.value.filter(group => !query || group.name.toLocaleLowerCase().includes(query)
    || group.description?.toLocaleLowerCase().includes(query))
})
const categories = computed(() => {
  const definitions: { id: Category; label: string; platform?: GroupPlatform }[] = [
    { id: 'all', label: copy.value.all },
    { id: 'anthropic', label: 'Anthropic', platform: 'anthropic' },
    { id: 'openai', label: 'OpenAI', platform: 'openai' },
    { id: 'gemini', label: 'Gemini', platform: 'gemini' },
    { id: 'grok', label: 'Grok', platform: 'grok' },
    { id: 'domestic', label: t('keys.providers.domestic'), platform: 'deepseek' },
    { id: 'video', label: t('keys.providers.video'), platform: 'video' },
    { id: 'other', label: t('keys.groupPicker.other') },
  ]
  return definitions.filter(item => !['domestic', 'video'].includes(item.id)
    || availableGroups.value.some(group => getKeyGroupProvider(group.platform) === item.id))
    .map(item => ({ ...item, count: item.id === 'all' ? searchedGroups.value.length
      : searchedGroups.value.filter(group => getKeyGroupProvider(group.platform) === item.id).length }))
})
const visibleGroups = computed(() => searchedGroups.value.filter(group => !props.showPlatformTabs
  || activeCategory.value === 'all' || getKeyGroupProvider(group.platform) === activeCategory.value))

function updateViewport() {
  if (!isOpen.value) return
  const visualViewport = window.visualViewport
  viewport.value = {
    top: visualViewport?.offsetTop ?? 0,
    left: visualViewport?.offsetLeft ?? 0,
    width: visualViewport?.width ?? window.innerWidth,
    height: visualViewport?.height ?? window.innerHeight,
  }
}
async function open() {
  if (isOpen.value) return
  searchQuery.value = ''
  activeCategory.value = 'all'
  focusedIndex.value = 0
  isOpen.value = true
  updateViewport()
  registerDialog(titleId, 60)
  await nextTick()
  if (isOpen.value && isTopDialog(titleId)) searchRef.value?.focus({ preventScroll: true })
}
function close(restoreFocus = true) {
  if (!isOpen.value) return
  const wasTopDialog = isTopDialog(titleId)
  isOpen.value = false
  unregisterDialog(titleId)
  if (restoreFocus && wasTopDialog && triggerRef.value?.isConnected) triggerRef.value.focus({ preventScroll: true })
}
function chooseGroup(group: Group) {
  // Display-only legacy groups never become selectable permissions.
  if (!availableGroups.value.some(item => item.id === group.id)) return
  emit('update:modelValue', group.id)
  close()
}
function chooseCategory(category: Category) {
  activeCategory.value = category
  focusedIndex.value = 0
}
function resetFilters() {
  searchQuery.value = ''
  activeCategory.value = 'all'
  searchRef.value?.focus()
}
function focusOption(index: number) {
  const options = panelRef.value?.querySelectorAll<HTMLButtonElement>('[role="option"]')
  if (!options?.length) return
  focusedIndex.value = Math.max(0, Math.min(index, options.length - 1))
  options[focusedIndex.value].focus()
  options[focusedIndex.value].scrollIntoView?.({ block: 'nearest' })
}
function handleKeydown(event: KeyboardEvent) {
  const panel = panelRef.value
  if (!isOpen.value || !panel || !isTopDialog(titleId)) return
  if (event.isComposing || event.keyCode === 229) return
  if (event.key === 'Escape') {
    event.preventDefault()
    event.stopImmediatePropagation()
    close()
    return
  }
  const target = event.target instanceof HTMLElement ? event.target : null
  if (event.key === 'Tab') {
    event.stopImmediatePropagation()
    const focusable = Array.from(panel.querySelectorAll<HTMLElement>('button:not(:disabled), input:not(:disabled)'))
    const first = focusable[0]
    const last = focusable.at(-1)
    const boundary = event.shiftKey ? first : last
    if (!panel.contains(target) || target === panel || !first || target === boundary) {
      event.preventDefault()
      const next = (event.shiftKey ? last : first) ?? panel
      next.focus()
    }
    return
  }
  if (!panel.contains(target)) return
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    if (target !== searchRef.value && target?.getAttribute('role') !== 'option') return
    event.preventDefault()
    focusOption(target === searchRef.value ? (event.key === 'ArrowDown' ? 0 : visibleGroups.value.length - 1)
      : focusedIndex.value + (event.key === 'ArrowDown' ? 1 : -1))
  } else if (event.key === 'Enter' && target === searchRef.value) {
    event.preventDefault()
    const group = visibleGroups.value[focusedIndex.value]
    if (group) chooseGroup(group)
  }
}
watch(visibleGroups, () => { focusedIndex.value = 0 })
onMounted(() => {
  document.addEventListener('keydown', handleKeydown, true)
  window.addEventListener('resize', updateViewport)
  window.visualViewport?.addEventListener('resize', updateViewport)
  window.visualViewport?.addEventListener('scroll', updateViewport)
})
onUnmounted(() => {
  close(false)
  document.removeEventListener('keydown', handleKeydown, true)
  window.removeEventListener('resize', updateViewport)
  window.visualViewport?.removeEventListener('resize', updateViewport)
  window.visualViewport?.removeEventListener('scroll', updateViewport)
})
</script>

<template>
  <div class="kitty-key-group-field">
    <button ref="triggerRef" :id="inputId" type="button" class="group-picker-trigger"
      :aria-label="accessibleLabel || t('keys.groupLabel')" aria-haspopup="dialog" :aria-expanded="isOpen"
      :aria-controls="isOpen ? panelId : undefined"
      data-testid="key-group-dialog-trigger" @click="open" @keydown.down.prevent="open" @keydown.up.prevent="open">
      <GroupBadge v-if="selectedGroup" :name="selectedGroup.name" :platform="selectedGroup.platform"
        :subscription-type="selectedGroup.subscription_type" :rate-multiplier="selectedGroup.rate_multiplier"
        :user-rate-multiplier="userRates[selectedGroup.id] ?? null" :peak-rate-enabled="selectedGroup.peak_rate_enabled"
        :peak-start="selectedGroup.peak_start" :peak-end="selectedGroup.peak_end" :peak-rate-multiplier="selectedGroup.peak_rate_multiplier"
        class="min-w-0 max-w-full" />
      <span v-else class="text-sm text-gray-400 dark:text-gray-500">{{ t('keys.selectGroup') }}</span>
      <Icon name="chevronDown" size="sm" class="shrink-0 text-gray-400" />
    </button>
    <Teleport to="body">
      <div v-if="isOpen" class="kitty-key-group-overlay" :style="{ top: viewport.top + 'px', left: viewport.left + 'px', width: viewport.width + 'px', height: viewport.height + 'px', zIndex }"
        data-testid="key-group-dialog-overlay" @click.self="close()">
        <section :id="panelId" ref="panelRef" class="kitty-key-group-panel" role="dialog" aria-modal="true" :aria-labelledby="titleId"
          tabindex="-1" data-testid="key-group-dialog" @click.stop>
          <header class="kitty-key-group-heading">
            <h2 :id="titleId">{{ t('keys.selectGroup') }}</h2>
            <button type="button" class="kitty-key-group-close" :aria-label="copy.close" data-testid="key-group-dialog-close" @click="close()">
              <Icon name="x" size="md" />
            </button>
          </header>
          <div class="kitty-key-group-controls">
            <label class="kitty-key-group-search">
              <Icon name="search" size="sm" aria-hidden="true" />
              <input ref="searchRef" v-model="searchQuery" type="search" :placeholder="t('keys.searchGroup')"
                :aria-label="t('keys.searchGroup')" autocomplete="off" data-testid="key-group-dialog-search" />
            </label>
            <div v-if="showPlatformTabs" class="kitty-key-group-categories" role="group" :aria-label="t('keys.groupPicker.platforms')">
              <button v-for="category in categories" :key="category.id" type="button" class="kitty-key-group-category"
                :class="{ 'is-active': activeCategory === category.id }" :aria-pressed="activeCategory === category.id"
                :disabled="category.count === 0 && activeCategory !== category.id" :data-category="category.id" @click="chooseCategory(category.id)">
                <PlatformIcon v-if="category.platform" :platform="category.platform" size="sm" />
                <Icon v-else-if="category.id === 'other'" name="grid" size="sm" />
                <span>{{ category.label }}</span><span class="kitty-key-group-count">{{ category.count }}</span>
              </button>
            </div>
          </div>
          <div class="kitty-key-group-list" role="listbox" :aria-label="t('keys.groupLabel')">
            <button v-for="(group, index) in visibleGroups" :key="group.id" type="button" role="option"
              class="kitty-key-group-option" :class="{ 'is-selected': group.id === modelValue }"
              :aria-selected="group.id === modelValue" :data-group-id="group.id" :title="group.name" @focus="focusedIndex = index" @click="chooseGroup(group)">
              <span class="kitty-key-group-provider" :data-platform="group.platform"><PlatformIcon :platform="group.platform" size="lg" /></span>
              <GroupOptionItem :name="group.name" :platform="group.platform" :subscription-type="group.subscription_type"
                :rate-multiplier="group.rate_multiplier" :user-rate-multiplier="userRates[group.id] ?? null"
                :peak-rate-enabled="group.peak_rate_enabled" :peak-start="group.peak_start" :peak-end="group.peak_end"
                :peak-rate-multiplier="group.peak_rate_multiplier" :description="group.description" :show-checkmark="false" />
              <span class="kitty-key-group-radio" aria-hidden="true" />
            </button>
            <div v-if="visibleGroups.length === 0" class="kitty-key-group-empty">
              <Icon name="search" size="lg" aria-hidden="true" />
              <p>{{ searchQuery ? t('keys.noGroupFound') : t('keys.groupPicker.empty') }}</p>
              <button v-if="availableGroups.length" type="button" class="btn btn-secondary" @click="resetFilters">{{ copy.reset }}</button>
            </div>
          </div>
        </section>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.kitty-key-group-field .group-picker-trigger {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  min-height: 44px;
  width: 100%;
  border: 1px solid var(--kc-border,#d1d5db);
  border-radius: 12px;
  padding: 10px 14px;
  background: var(--studio-surface,#fff);
  color: inherit;
  text-align: left;
}

.kitty-key-group-overlay {
  position: fixed;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: rgba(23,23,20,.48);
  backdrop-filter: blur(5px);
  overflow: auto;
  overscroll-behavior: contain;
  box-sizing: border-box;
}

.kitty-key-group-panel {
  display: flex;
  flex-direction: column;
  width: min(768px,100%);
  max-height: 100%;
  min-width: 0;
  border: 1px solid var(--kc-border,#e5e7eb);
  border-radius: 26px;
  background: var(--studio-surface,#fffefb);
  color: var(--kc-ink,var(--studio-ink,#292c26));
  box-shadow: 0 24px 80px #0003;
  overflow: hidden;
  outline: none;
}

.kitty-key-group-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 18px 22px 10px;
  flex: none;
}

.kitty-key-group-heading h2 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.5;
}

.kitty-key-group-close {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  flex: none;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--kc-muted,#6b7280);
  cursor: pointer;
}

.kitty-key-group-close:hover {
  background: var(--studio-soft,#f3f4f6);
}

.kitty-key-group-controls {
  padding: 0 22px 16px;
  overflow-y: auto;
  border-bottom: 1px solid var(--kc-border,#e5e7eb);
}

.kitty-key-group-search {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  min-height: 48px;
  padding: 0 14px;
  border: 1px solid var(--kc-border,#d1d5db);
  border-radius: 16px;
  color: var(--kc-muted,#6b7280);
}

.kitty-key-group-search:focus-within {
  border-color: var(--studio-accent,#c45100);
  box-shadow: 0 0 0 1px var(--studio-accent,#c45100);
}

.kitty-key-group-search input {
  flex: 1;
  min-width: 0;
  width: 100%;
  padding: 12px 0;
  border: 0;
  outline: none;
  background: transparent;
  color: inherit;
  font-size: 14px;
  box-shadow: none;
}

.kitty-key-group-search input:focus,
.kitty-key-group-search input:focus-visible {
  border: 0!important;
  outline: none!important;
  box-shadow: none!important;
}

.kitty-key-group-categories {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}

.kitty-key-group-category {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 34px;
  border: 1px solid var(--kc-border,#e5e7eb);
  border-radius: 999px;
  padding: 5px 9px;
  background: transparent;
  color: var(--kc-muted,#6b7280);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}

.kitty-key-group-category.is-active {
  border-color: var(--studio-accent,#c45100);
  background: var(--studio-soft,#fff7ed);
  color: var(--studio-accent,#c45100);
}

.kitty-key-group-category:disabled {
  opacity: .4;
  cursor: default;
}

.kitty-key-group-count {
  display: grid;
  place-items: center;
  min-width: 20px;
  height: 20px;
  padding: 0 4px;
  border-radius: 999px;
  background: var(--studio-soft,#f3f4f6);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.kitty-key-group-list {
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 8px 14px;
  max-height: min(54vh,480px);
}

.kitty-key-group-option {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  width: 100%;
  min-width: 0;
  min-height: 82px;
  padding: 18px 14px;
  border: 0;
  border-radius: 14px;
  background: transparent;
  color: inherit;
  text-align: left;
  cursor: pointer;
}

.kitty-key-group-option:hover,
.kitty-key-group-option.is-selected {
  background: var(--studio-soft,#f4f3ee);
}

.kitty-key-group-provider {
  display: grid;
  place-items: center;
  flex: none;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  background: var(--studio-soft,#f3f4f6);
}

.kitty-key-group-provider[data-platform="anthropic"] {
  color: #dc762d;
  background: #ec8d3217;
}

.kitty-key-group-provider[data-platform="openai"] {
  color: #059669;
  background: #10b98114;
}

.kitty-key-group-provider[data-platform="gemini"] {
  color: #4b88da;
  background: #6095e516;
}

.kitty-key-group-provider[data-platform="deepseek"] {
  color: #168f99;
  background: #14b8a614;
}

.kitty-key-group-provider[data-platform="composite"] {
  color: #b453b3;
  background: #d66bbc14;
}

.kitty-key-group-option :deep(.groupOptionItemBadge) {
  min-width: 0;
  max-width: 100%;
  padding: 0;
  background: transparent;
  color: inherit;
  border: 0;
  border-radius: 0;
  font-size: 14px;
  line-height: 1.5;
}

.kitty-key-group-option :deep(.groupOptionItemBadge > :first-child) {
  display: none;
}

.kitty-key-group-radio {
  display: grid;
  place-items: center;
  flex: none;
  width: 20px;
  height: 20px;
  margin-top: 6px;
  border: 1px solid var(--kc-border,#c9c9c0);
  border-radius: 50%;
  box-sizing: border-box;
}

.kitty-key-group-option.is-selected .kitty-key-group-radio {
  border-color: var(--studio-accent,#c45100);
}

.kitty-key-group-option.is-selected .kitty-key-group-radio:after {
  content: "";
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--studio-accent,#c45100);
}

.kitty-key-group-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  min-height: 140px;
  padding: 28px 16px;
  color: var(--kc-muted,#6b7280);
  text-align: center;
}

.kitty-key-group-empty p {
  margin: 0;
  font-size: 14px;
}

.kitty-key-group-panel button:focus-visible,
.kitty-key-group-field button:focus-visible {
  outline: 2px solid var(--studio-accent,#c45100);
  outline-offset: 2px;
}

@media (max-width: 639px) {
  .kitty-key-group-overlay {
    padding: 12px;
  }

  .kitty-key-group-panel {
    border-radius: 20px;
  }

  .kitty-key-group-heading {
    padding: 14px 16px 8px;
  }

  .kitty-key-group-controls {
    padding: 0 16px 12px;
  }

  .kitty-key-group-categories {
    gap: 6px;
  }

  .kitty-key-group-category {
    gap: 4px;
    padding: 5px 7px;
    font-size: 11px;
  }

  .kitty-key-group-list {
    padding: 6px;
    max-height: 56vh;
  }

  .kitty-key-group-option {
    gap: 9px;
    padding: 14px 10px;
  }

  .kitty-key-group-provider {
    width: 32px;
    height: 32px;
  }

  .kitty-key-group-option :deep(.groupOptionItemBadge) {
    font-size: 13px;
  }

  .kitty-key-group-radio {
    width: 17px;
    height: 17px;
  }
}
</style>
