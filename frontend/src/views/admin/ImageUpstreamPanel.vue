<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  imageUpstreamAPI,
  type ImageAdminState,
  type ImageGroupModelPriceItem,
  type ImageModelConfig,
  type ImagePricingGroup,
} from '@/api/admin/imageUpstream'

type TierKey = '1k' | '2k' | '4k'

interface TierDraft {
  '1k': string
  '2k': string
  '4k': string
}

interface ModelCardRow {
  group: ImagePricingGroup
  model: string
  canonical: string
  config?: ImageModelConfig
  key: string
}

const TIERS: { key: TierKey; label: string }[] = [
  { key: '1k', label: '1K' },
  { key: '2k', label: '2K' },
  { key: '4k', label: '4K' },
]

const state = ref<ImageAdminState>()
const selectedGroupId = ref<number | null>(null)
const busy = ref(false)
const message = ref('')
const error = ref('')
const search = ref('')
const filterMode = ref<'all' | 'manual' | 'dirty'>('all')
const drafts = ref<Record<string, TierDraft>>({})
const initialDrafts = ref<Record<string, TierDraft>>({})
const lockFlatIndependent = ref(true)

const modelKey = (groupId: number, model: string) => `${groupId}:${model}`

const canonicalModel = (model: string) => {
  const m = model.trim().toLowerCase()
  const idx = m.lastIndexOf('/')
  return idx >= 0 && idx + 1 < m.length ? m.slice(idx + 1) : m
}

const formatPriceInput = (value?: number | null) => {
  if (value === undefined || value === null || !Number.isFinite(value)) return ''
  return String(value)
}

const groups = computed(() => state.value?.groups || [])

const selectedGroup = computed<ImagePricingGroup | undefined>(() => {
  if (!groups.value.length) return undefined
  return groups.value.find(g => g.id === selectedGroupId.value) || groups.value[0]
})

const groupModelCount = (group: ImagePricingGroup) =>
  (group.pricing || []).filter(p => p.models.length === 1).length

const groupManualCount = (group: ImagePricingGroup) =>
  Object.values(group.manual_prices || {}).filter(tiers => Object.keys(tiers || {}).length > 0).length

const pricesFor = (group: ImagePricingGroup, model: string) =>
  group.prices?.[canonicalModel(model)] || {}

const hasManualOverride = (group: ImagePricingGroup, model: string) => {
  const key = canonicalModel(model)
  return Boolean(group.manual_prices && Object.keys(group.manual_prices[key] || {}).length > 0)
}

const groupRateBadge = (group: ImagePricingGroup) => {
  if (group.image_rate_independent) {
    const m = group.image_rate_multiplier ?? 1
    return m === 1 ? '独立一口价 1x' : `图片独立倍率 ${m}x`
  }
  return `随分组倍率 ${group.rate_multiplier ?? 1}x`
}

const groupDefaultSummary = (group: ImagePricingGroup) => {
  const parts: string[] = []
  if (group.image_price_1k !== undefined && group.image_price_1k !== null) parts.push(`1K $${group.image_price_1k}`)
  if (group.image_price_2k !== undefined && group.image_price_2k !== null) parts.push(`2K $${group.image_price_2k}`)
  if (group.image_price_4k !== undefined && group.image_price_4k !== null) parts.push(`4K $${group.image_price_4k}`)
  return parts.join(' · ')
}

const draftFor = (groupId: number, model: string): TierDraft => {
  const key = modelKey(groupId, model)
  if (!drafts.value[key]) {
    drafts.value[key] = { '1k': '', '2k': '', '4k': '' }
  }
  return drafts.value[key]!
}

const isCardDirty = (groupId: number, model: string) => {
  const key = modelKey(groupId, model)
  const cur = drafts.value[key] || { '1k': '', '2k': '', '4k': '' }
  const init = initialDrafts.value[key] || { '1k': '', '2k': '', '4k': '' }
  return TIERS.some(t => String(cur[t.key] ?? '').trim() !== String(init[t.key] ?? '').trim())
}

const selectedGroupAllRows = computed<ModelCardRow[]>(() => {
  const group = selectedGroup.value
  if (!group) return []
  return (group.pricing || [])
    .filter(p => p.models.length === 1)
    .map(p => {
      const model = p.models[0]!
      return {
        group,
        model,
        canonical: canonicalModel(model),
        config: p.image,
        key: modelKey(group.id, model),
      }
    })
})

const dirtyRowsInSelectedGroup = computed(() =>
  selectedGroupAllRows.value.filter(row => isCardDirty(row.group.id, row.model)),
)

const visibleRows = computed(() => {
  const q = search.value.trim().toLowerCase()
  return selectedGroupAllRows.value.filter(row => {
    if (q && !row.model.toLowerCase().includes(q) && !(row.config?.description || '').toLowerCase().includes(q)) {
      return false
    }
    if (filterMode.value === 'manual') return hasManualOverride(row.group, row.model)
    if (filterMode.value === 'dirty') return isCardDirty(row.group.id, row.model)
    return true
  })
})

const candidates = computed(() =>
  Object.values(state.value?.catalog.models || {})
    .filter(m => /image|banana|香蕉/i.test(m.model))
    .sort((a, b) => a.model.localeCompare(b.model)),
)

const date = (value?: string) => (value ? new Date(value).toLocaleString() : '尚未读取')

const upstreamCostOf = (row: ModelCardRow) => {
  if (!row.config) return null
  const catalogPrice =
    state.value?.catalog.models[row.canonical]?.unit_price ??
    state.value?.catalog.models[row.config.upstream_model]?.unit_price
  const cost = catalogPrice ?? row.config.cost
  return cost && cost > 0 ? cost : null
}

const modeInfo = (row: ModelCardRow) => {
  if (hasManualOverride(row.group, row.model)) {
    return {
      label: '手动一口价',
      cls: 'border border-amber-300/80 bg-amber-50 text-amber-800 dark:border-amber-500/40 dark:bg-amber-950/40 dark:text-amber-200',
    }
  }
  if (row.config?.auto_price) {
    return {
      label: '自动跟价',
      cls: 'border border-emerald-300/80 bg-emerald-50 text-emerald-800 dark:border-emerald-500/40 dark:bg-emerald-950/40 dark:text-emerald-200',
    }
  }
  return {
    label: '分组默认',
    cls: 'border border-stone-300/80 bg-stone-100 text-stone-700 dark:border-stone-600/60 dark:bg-stone-800/60 dark:text-stone-300',
  }
}

const hasAnyTierValue = (groupId: number, model: string) => {
  const draft = draftFor(groupId, model)
  return TIERS.some(t => String(draft[t.key] ?? '').trim() !== '')
}

function hydrateDrafts(
  data: ImageAdminState,
  options?: { preserveDirty?: boolean; resetKeys?: Iterable<string> },
) {
  const preserveDirty = Boolean(options?.preserveDirty)
  const resetKeys = new Set(options?.resetKeys || [])
  const nextDrafts: Record<string, TierDraft> = {}
  const nextInitial: Record<string, TierDraft> = {}
  for (const group of data.groups || []) {
    for (const entry of group.pricing || []) {
      if (entry.models.length !== 1) continue
      const model = entry.models[0]!
      const cm = canonicalModel(model)
      const manual = group.manual_prices?.[cm] || {}
      const effective = group.prices?.[cm] || {}
      const initial: TierDraft = {
        '1k': formatPriceInput(manual['1k'] ?? effective['1k']),
        '2k': formatPriceInput(manual['2k'] ?? effective['2k']),
        '4k': formatPriceInput(manual['4k'] ?? effective['4k']),
      }
      const key = modelKey(group.id, model)
      nextInitial[key] = { ...initial }
      if (preserveDirty && !resetKeys.has(key) && isCardDirty(group.id, model) && drafts.value[key]) {
        nextDrafts[key] = { ...drafts.value[key]! }
      } else {
        nextDrafts[key] = { ...initial }
      }
    }
  }
  drafts.value = nextDrafts
  initialDrafts.value = nextInitial

  const list = data.groups || []
  if (!list.length) {
    selectedGroupId.value = null
  } else if (!selectedGroupId.value || !list.some(g => g.id === selectedGroupId.value)) {
    selectedGroupId.value = list[0]!.id
  }
}

function selectGroup(groupId: number) {
  selectedGroupId.value = groupId
  search.value = ''
  filterMode.value = 'all'
}

function parseTierDraft(model: string, draft: TierDraft): Record<string, number> {
  const tiers: Record<string, number> = {}
  for (const t of TIERS) {
    const raw = String(draft[t.key] ?? '').trim()
    if (raw === '') continue
    const num = Number(raw)
    if (!Number.isFinite(num) || num < 0) {
      throw new Error(`${model} 的 ${t.label} 售价必须为非负数字`)
    }
    tiers[t.key] = num
  }
  return tiers
}

function fillUniformFrom1K(groupId: number, model: string) {
  const draft = draftFor(groupId, model)
  const source =
    String(draft['1k'] ?? '').trim() ||
    String(draft['2k'] ?? '').trim() ||
    String(draft['4k'] ?? '').trim()
  if (source === '') return
  draft['1k'] = source
  draft['2k'] = source
  draft['4k'] = source
}

function discardGroupEdits() {
  for (const row of selectedGroupAllRows.value) {
    const init = initialDrafts.value[row.key]
    if (init) {
      drafts.value[row.key] = { ...init }
    }
  }
}

async function load(options?: { preserveDirty?: boolean; resetKeys?: Iterable<string> }) {
  const data = await imageUpstreamAPI.get()
  state.value = data
  hydrateDrafts(data, options)
}

async function perform(action: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  message.value = ''
  try {
    await action()
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : '操作失败，请稍后重试'
  } finally {
    busy.value = false
  }
}

function save() {
  return perform(async () => {
    if (!state.value) return
    await imageUpstreamAPI.save(state.value.settings)
    message.value = '图片设置已保存，视频设置不受影响。自动同步在下个周期按新规则执行。'
  })
}

function sync(apply: boolean) {
  return perform(async () => {
    await imageUpstreamAPI.sync(apply)
    await load(apply ? undefined : { preserveDirty: true })
    message.value = apply
      ? '图片模型与售价已按保存规则同步，已有手动价格保留。'
      : '上游价格已读取，没有修改客户售价。'
  })
}

function refreshGroups() {
  return perform(async () => {
    await load()
    message.value = '已刷新分组与最新生图模型列表。'
  })
}

function savePrice(groupId: number, model: string) {
  return perform(async () => {
    const tiers = parseTierDraft(model, draftFor(groupId, model))
    const hasTiers = Object.keys(tiers).length > 0
    const savedKey = modelKey(groupId, model)
    if (!hasTiers) {
      await imageUpstreamAPI.price(groupId, model, null, { clear: true })
      await load({ preserveDirty: true, resetKeys: [savedKey] })
      message.value = `${model} 已恢复分组默认价 / 自动跟价。`
      return
    }
    await imageUpstreamAPI.price(groupId, model, null, {
      tiers,
      ...(lockFlatIndependent.value ? { flat_independent: true } : {}),
    })
    await load({ preserveDirty: true, resetKeys: [savedKey] })
    message.value = lockFlatIndependent.value
      ? `${model} 已保存 1K / 2K / 4K 分档一口价，并锁定分组为 1x 独立按张计费，自动同步不会覆盖。`
      : `${model} 已保存 1K / 2K / 4K 手动售价，自动同步不会覆盖。`
  })
}

function resetModelPrice(row: ModelCardRow) {
  if (!hasManualOverride(row.group, row.model)) {
    const init = initialDrafts.value[row.key]
    if (init) drafts.value[row.key] = { ...init }
    return
  }
  return perform(async () => {
    await imageUpstreamAPI.price(row.group.id, row.model, null, { clear: true })
    await load({ preserveDirty: true, resetKeys: [row.key] })
    message.value = `${row.model} 已清除手动一口价并恢复分组默认 / 自动跟价。`
  })
}

function saveSelectedGroupDirtyPrices() {
  return perform(async () => {
    const group = selectedGroup.value
    if (!group) return
    const dirty = dirtyRowsInSelectedGroup.value
    if (!dirty.length) return
    const items: ImageGroupModelPriceItem[] = dirty.map(row => {
      const tiers = parseTierDraft(row.model, draftFor(group.id, row.model))
      if (!Object.keys(tiers).length) {
        return { model: row.model, clear: true }
      }
      return { model: row.model, tiers }
    })
    const shouldLockFlat = lockFlatIndependent.value && items.some(item => !item.clear)
    await imageUpstreamAPI.saveGroupPrices(
      group.id,
      items,
      shouldLockFlat ? { flat_independent: true } : undefined,
    )
    await load({ preserveDirty: true, resetKeys: dirty.map(row => row.key) })
    message.value = shouldLockFlat
      ? `已批量保存「${group.name}」共 ${items.length} 个模型的分档一口价，并锁定该分组为 1x 独立按张计费。`
      : `已批量保存「${group.name}」共 ${items.length} 个模型的分档售价。`
  })
}

onMounted(() => perform(load))
</script>

<template>
  <div class="space-y-5" data-testid="image-upstream-panel">
    <p
      v-if="error"
      role="alert"
      class="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700 dark:border-red-900/60 dark:bg-red-950/60 dark:text-red-200"
    >
      {{ error }}
    </p>
    <p
      v-if="message"
      role="status"
      class="rounded-xl border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/60 dark:text-emerald-200"
    >
      {{ message }}
    </p>

    <form v-if="state" class="card space-y-5 p-5" @submit.prevent="save">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="font-semibold">图片自动跟价</h2>
        <span class="text-xs text-gray-500">最近上游探测：{{ date(state?.catalog.last_success) }}</span>
      </div>
      <div class="flex flex-wrap gap-6 text-sm">
        <label class="flex items-center gap-2"><input v-model="state.settings.auto_sync" type="checkbox"> 自动同步图片售价</label>
        <label class="flex items-center gap-2"><input v-model="state.settings.auto_import_account_models" type="checkbox"> 按图片账号模型自动补齐分组</label>
        <label class="flex items-center gap-2"><input v-model="state.settings.follow_increase" type="checkbox"> 上游涨价时跟涨</label>
        <label class="flex items-center gap-2"><input v-model="state.settings.follow_decrease" type="checkbox"> 上游降价时跟降</label>
      </div>
      <div class="grid gap-4 sm:grid-cols-2">
        <label class="text-sm">每次出图加价<input v-model.number="state.settings.markup" aria-label="图片每次加价" type="number" min="0" step="0.00000001" required class="input mt-2"></label>
        <label class="text-sm">同步间隔（秒）<input v-model.number="state.settings.interval_seconds" type="number" min="60" required class="input mt-2"></label>
      </div>
      <p class="text-xs text-gray-500">支持任意已开启「允许图片生成」的分组与绑定账号。自动售价＝上游单价＋图片加价；若在下方为单个模型填写 1K / 2K / 4K 手动一口价，则手动价优先且不会被自动同步覆盖。</p>
      <div class="flex flex-wrap items-center gap-3">
        <button class="btn btn-primary" :disabled="busy">保存图片设置</button>
        <button type="button" class="btn btn-secondary" :disabled="busy" @click="sync(false)">只读取上游价格</button>
        <button type="button" class="btn btn-secondary" :disabled="busy" @click="sync(true)">按已保存规则同步</button>
      </div>
      <p v-if="state?.catalog.last_error" class="text-xs text-amber-600 dark:text-amber-400">{{ state.catalog.last_error }}</p>
    </form>

    <section class="card space-y-5 p-5" data-testid="image-group-pricing-section">
      <!-- Step 1: Group selector -->
      <div class="flex flex-wrap items-start justify-between gap-3 border-b border-stone-200/80 pb-4 dark:border-stone-700/70">
        <div>
          <h2 class="font-semibold">按分组配置图片模型一口价（1K / 2K / 4K）</h2>
          <p class="mt-1 text-xs text-gray-500">先选择图片分组，再在卡片中为该分组内每个模型分别设置 1K / 2K / 4K 价格；支持单卡保存或整组批量保存。</p>
        </div>
        <button type="button" class="btn btn-secondary text-xs" :disabled="busy" @click="refreshGroups">
          刷新分组模型
        </button>
      </div>

      <div v-if="groups.length" class="space-y-5">
        <div>
          <div class="mb-2 flex items-center justify-between text-xs text-gray-500">
            <span>已获取生图分组（{{ groups.length }} 个）</span>
            <span>点击切换对应分组模型</span>
          </div>
          <div class="flex flex-wrap gap-2.5" role="group" aria-label="选择图片分组">
            <button
              v-for="group in groups"
              :key="group.id"
              type="button"
              :data-testid="`image-group-pill-${group.id}`"
              :aria-pressed="selectedGroup?.id === group.id"
              class="group flex min-w-[200px] flex-col items-start gap-1.5 rounded-xl border px-3.5 py-2.5 text-left transition-all"
              :class="selectedGroup?.id === group.id
                ? 'border-[var(--studio-accent,#c45100)] bg-[var(--studio-accent-soft,rgba(196,81,0,0.08))] shadow-sm ring-1 ring-[var(--studio-accent,#c45100)]/30'
                : 'border-stone-200 bg-[var(--studio-surface,#fffefa)] hover:border-stone-400 dark:border-stone-700 dark:bg-stone-900/40 dark:hover:border-stone-500'"
              @click="selectGroup(group.id)"
            >
              <div class="flex w-full items-center justify-between gap-2">
                <span class="truncate text-sm font-semibold text-gray-900 dark:text-stone-100">{{ group.name }}</span>
                <span
                  class="shrink-0 rounded-full px-2 py-0.5 text-[11px] font-medium tabular-nums"
                  :class="selectedGroup?.id === group.id
                    ? 'bg-[var(--studio-accent,#c45100)] text-white'
                    : 'bg-stone-100 text-stone-600 dark:bg-stone-800 dark:text-stone-300'"
                >
                  {{ groupModelCount(group) }} 个模型
                </span>
              </div>
              <div class="flex flex-wrap items-center gap-1.5 text-[11px] text-gray-500 dark:text-stone-400">
                <span v-if="group.platform" class="rounded bg-stone-100 px-1.5 py-0.5 font-mono uppercase dark:bg-stone-800">{{ group.platform }}</span>
                <span>{{ groupRateBadge(group) }}</span>
                <span v-if="groupManualCount(group) > 0" class="text-amber-700 dark:text-amber-300">· 手动 {{ groupManualCount(group) }} 项</span>
              </div>
            </button>
          </div>
        </div>

        <!-- Step 2: Selected group info & toolbar -->
        <div
          v-if="selectedGroup"
          class="space-y-3 rounded-xl border border-stone-200/90 bg-[var(--studio-soft,#f7f7f2)] p-4 dark:border-stone-700/80 dark:bg-stone-900/50"
        >
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <h3 class="text-base font-semibold text-gray-900 dark:text-stone-100">{{ selectedGroup.name }}</h3>
                <span class="rounded-full border border-stone-300/80 bg-[var(--studio-surface,#fffefa)] px-2.5 py-0.5 text-xs text-gray-700 dark:border-stone-600 dark:bg-stone-800 dark:text-stone-200">
                  {{ groupRateBadge(selectedGroup) }}
                </span>
                <span class="text-xs text-gray-500 tabular-nums">共 {{ selectedGroupAllRows.length }} 个生图模型</span>
              </div>
              <p v-if="selectedGroup.description" class="text-xs text-gray-600 dark:text-stone-400">
                {{ selectedGroup.description }}
              </p>
              <p v-if="groupDefaultSummary(selectedGroup)" class="text-xs text-gray-500 tabular-nums dark:text-stone-400">
                分组默认阶梯价：{{ groupDefaultSummary(selectedGroup) }}
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <button
                v-if="dirtyRowsInSelectedGroup.length > 0"
                type="button"
                class="btn btn-secondary text-xs"
                :disabled="busy"
                @click="discardGroupEdits"
              >
                撤销未保存
              </button>
              <button
                v-if="dirtyRowsInSelectedGroup.length > 0"
                type="button"
                data-testid="save-group-dirty-btn"
                class="btn btn-primary text-xs tabular-nums"
                :disabled="busy"
                @click="saveSelectedGroupDirtyPrices"
              >
                保存本分组全部修改 ({{ dirtyRowsInSelectedGroup.length }})
              </button>
            </div>
          </div>

          <div class="flex flex-wrap items-center justify-between gap-3 pt-1">
            <div class="flex flex-wrap items-center gap-2">
              <input
                v-model="search"
                class="input w-64 text-sm"
                placeholder="筛选当前分组内的模型名称"
                aria-label="筛选当前分组内的模型名称"
              >
              <div class="inline-flex rounded-lg border border-stone-200 bg-[var(--studio-surface,#fffefa)] p-0.5 text-xs dark:border-stone-700 dark:bg-stone-800/80">
                <button
                  type="button"
                  class="rounded-md px-2.5 py-1 transition"
                  :class="filterMode === 'all' ? 'bg-stone-900 text-white dark:bg-stone-100 dark:text-stone-900' : 'text-gray-600 hover:text-gray-900 dark:text-stone-300'"
                  @click="filterMode = 'all'"
                >
                  全部 ({{ selectedGroupAllRows.length }})
                </button>
                <button
                  type="button"
                  class="rounded-md px-2.5 py-1 transition"
                  :class="filterMode === 'manual' ? 'bg-stone-900 text-white dark:bg-stone-100 dark:text-stone-900' : 'text-gray-600 hover:text-gray-900 dark:text-stone-300'"
                  @click="filterMode = 'manual'"
                >
                  手动一口价 ({{ groupManualCount(selectedGroup) }})
                </button>
                <button
                  type="button"
                  class="rounded-md px-2.5 py-1 transition"
                  :class="filterMode === 'dirty' ? 'bg-stone-900 text-white dark:bg-stone-100 dark:text-stone-900' : 'text-gray-600 hover:text-gray-900 dark:text-stone-300'"
                  @click="filterMode = 'dirty'"
                >
                  待保存 ({{ dirtyRowsInSelectedGroup.length }})
                </button>
              </div>
            </div>

            <label class="flex items-center gap-2 text-xs text-gray-600 dark:text-stone-300">
              <input v-model="lockFlatIndependent" type="checkbox">
              保存一口价时自动锁定该分组为「图片独立倍率 1x + 强制按张计费」（避免叠加分组/用户倍率）
            </label>
          </div>
        </div>

        <!-- Step 3: Per-model card grid -->
        <div v-if="visibleRows.length" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          <article
            v-for="row in visibleRows"
            :key="row.key"
            data-testid="image-model-card"
            :data-model="row.model"
            class="flex flex-col justify-between gap-3.5 rounded-2xl border p-4 transition-all"
            :class="isCardDirty(row.group.id, row.model)
              ? 'border-[var(--studio-accent,#c45100)] bg-[var(--studio-surface,#fffefa)] shadow-sm ring-1 ring-[var(--studio-accent,#c45100)]/25 dark:bg-stone-900/70'
              : 'border-stone-200/90 bg-[var(--studio-surface,#fffefa)] hover:border-stone-300 dark:border-stone-700/80 dark:bg-stone-900/40 dark:hover:border-stone-600'"
          >
            <!-- Card Header -->
            <div class="space-y-1.5">
              <div class="flex items-start justify-between gap-2">
                <h4 class="break-all font-mono text-sm font-semibold leading-snug text-gray-900 dark:text-stone-100">
                  {{ row.model }}
                </h4>
                <div class="flex shrink-0 items-center gap-1.5">
                  <span
                    v-if="isCardDirty(row.group.id, row.model)"
                    class="rounded-full bg-[var(--studio-accent,#c45100)] px-2 py-0.5 text-[10px] font-medium text-white"
                  >
                    未保存
                  </span>
                  <span class="rounded-full px-2 py-0.5 text-[11px] font-medium" :class="modeInfo(row).cls">
                    {{ modeInfo(row).label }}
                  </span>
                </div>
              </div>
              <p v-if="row.config?.description" class="line-clamp-2 text-xs text-gray-500 dark:text-stone-400">
                {{ row.config.description }}
              </p>
            </div>

            <!-- Upstream cost & live effective prices strip -->
            <div class="space-y-1 rounded-xl border border-stone-200/70 bg-[var(--studio-soft,#f7f7f2)] px-3 py-2 text-xs tabular-nums dark:border-stone-700/70 dark:bg-stone-800/50">
              <div class="flex items-center justify-between gap-2 text-gray-500 dark:text-stone-400">
                <span>上游成本参考</span>
                <span class="font-medium text-gray-700 dark:text-stone-200">
                  {{ upstreamCostOf(row) !== null ? `$${upstreamCostOf(row)} / 次` : '未探测' }}
                </span>
              </div>
              <div class="flex flex-wrap items-center justify-between gap-1.5 text-gray-500 dark:text-stone-400">
                <span>当前生效</span>
                <div v-if="Object.keys(pricesFor(row.group, row.model)).length" class="flex flex-wrap items-center gap-2 font-medium text-gray-800 dark:text-stone-100">
                  <span v-for="t in TIERS" :key="t.key">
                    <template v-if="pricesFor(row.group, row.model)[t.key] !== undefined">
                      {{ t.label }} ${{ pricesFor(row.group, row.model)[t.key] }}
                    </template>
                  </span>
                </div>
                <span v-else class="text-gray-400">未配置（走默认/Token）</span>
              </div>
            </div>

            <!-- Three individual numeric inputs: 1K / 2K / 4K -->
            <div class="grid grid-cols-3 gap-2.5">
              <label
                v-for="t in TIERS"
                :key="t.key"
                class="flex flex-col gap-1 text-xs font-medium text-gray-700 dark:text-stone-300"
              >
                <span class="flex items-center justify-between">
                  <span>{{ t.label }} ($)</span>
                </span>
                <input
                  v-model="draftFor(row.group.id, row.model)[t.key]"
                  :aria-label="`${row.model} ${t.label} 价格`"
                  :data-tier="t.key"
                  type="number"
                  min="0"
                  step="0.0001"
                  placeholder="默认"
                  class="input px-2.5 py-1.5 text-sm tabular-nums"
                >
              </label>
            </div>

            <!-- Card Footer Actions -->
            <div class="flex flex-wrap items-center justify-between gap-2 border-t border-stone-200/70 pt-3 dark:border-stone-700/60">
              <div class="flex items-center gap-1.5">
                <button
                  type="button"
                  class="rounded-lg border border-stone-200 px-2.5 py-1 text-xs text-gray-600 transition hover:border-stone-400 hover:text-gray-900 disabled:opacity-40 dark:border-stone-700 dark:text-stone-300 dark:hover:border-stone-500 dark:hover:text-white"
                  :disabled="busy || !hasAnyTierValue(row.group.id, row.model)"
                  title="将 1K 价格快速填充到 2K 与 4K"
                  @click="fillUniformFrom1K(row.group.id, row.model)"
                >
                  同价填充
                </button>
                <button
                  type="button"
                  class="rounded-lg border border-stone-200 px-2.5 py-1 text-xs text-gray-600 transition hover:border-stone-400 hover:text-gray-900 disabled:opacity-40 dark:border-stone-700 dark:text-stone-300 dark:hover:border-stone-500 dark:hover:text-white"
                  :disabled="busy || (!hasManualOverride(row.group, row.model) && !isCardDirty(row.group.id, row.model))"
                  @click="resetModelPrice(row)"
                >
                  恢复默认
                </button>
              </div>
              <button
                type="button"
                class="btn btn-primary px-3 py-1.5 text-xs"
                :disabled="busy"
                @click="savePrice(row.group.id, row.model)"
              >
                保存此模型
              </button>
            </div>
          </article>
        </div>

        <p
          v-else-if="selectedGroup"
          class="rounded-xl border border-dashed border-stone-300 py-8 text-center text-sm text-gray-500 dark:border-stone-700 dark:text-stone-400"
        >
          {{ selectedGroupAllRows.length ? '当前筛选条件下没有匹配的模型。' : '该分组尚未获取到生图模型，请确认已绑定包含生图模型的活跃账号，或点击「刷新分组模型」。' }}
        </p>

        <p class="text-xs text-gray-500">
          每个模型可单独设置 1K / 2K / 4K 价格，留空的分辨率将自动回退到该分组默认价；全部留空并保存（或点击「恢复默认」）可清除该模型的手动覆盖。所有修改会立即同步到生图工作台估价与实际扣费。
        </p>
      </div>

      <p v-else class="py-6 text-sm text-gray-500">
        尚无已开启生图的分组或生图模型。请先在「分组管理」开启目标分组的「允许图片生成」，并绑定包含生图模型的上游账号。
      </p>
    </section>

    <details class="card p-5">
      <summary class="cursor-pointer font-semibold">上游生图报价参考（{{ candidates.length }} 项）</summary>
      <p class="mt-3 text-xs text-gray-500">此目录用于查价，不代表已经在本站开放；实际开放范围以绑定账号为准。</p>
      <div class="mt-3 max-h-96 overflow-auto">
        <table class="w-full text-left text-sm">
          <tbody>
            <tr v-for="m in candidates" :key="m.model" class="border-t border-gray-100 dark:border-dark-500">
              <td class="p-2 font-mono text-xs">{{ m.model }}</td>
              <td class="p-2 tabular-nums">{{ m.unit_price }} / 次</td>
              <td class="p-2 text-gray-600 dark:text-stone-400">{{ m.description || '上游未提供说明' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </details>
  </div>
</template>
