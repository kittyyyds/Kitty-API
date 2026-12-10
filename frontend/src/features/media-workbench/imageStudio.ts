import type { ApiKey } from '@/types'
import { normalizeModels, type MediaKind, type MediaModel } from './workbench'
import type { ModelPlazaResponse } from '@/api/modelPlaza'
import type { StudioCatalogGroup } from '@/api/studio'
import { mediaEntries, mediaMoney, type MediaPriceEntry } from '@/components/modelPlaza/mediaPricing'

export interface StudioVariant { key: string; value: string; label: string; field: 'resolution' | 'quality' }

export interface StudioLine {
  id: string
  groupId: number | null
  key?: ApiKey
  group?: StudioCatalogGroup
  name: string
  description?: string
  platform: string
  allowImageGeneration: boolean
  automatic: boolean
}

export function modelName(model: MediaModel | string) {
  const id = typeof model === 'string' ? model : model.id
  if (/^gemini-2\.5.*image/i.test(id)) return 'Nano Banana'
  if (/^gemini-3\.1.*image/i.test(id)) return 'Nano Banana 2'
  if (/^gemini-3.*pro.*image/i.test(id)) return 'Nano Banana Pro'
  if (/^grok-imagine-video-1\.5$/i.test(id)) return 'Grok Imagine Video 1.5'
  if (/^grok-imagine-video$/i.test(id)) return 'Grok Imagine Video'
  if (/seedance/i.test(id)) return id.replace(/^doubao-/i, 'Doubao ').replace(/-/g, ' ')
  return id.replace(/^gpt-image-/i, 'GPT Image ').replace(/^grok-imagine-image/i, 'Grok Imagine Image')
}

export function modelVariants(model: MediaModel): StudioVariant[] {
  if (model.operation === 'describe') return [{ key: model.id, value: '', label: '图片转提示词', field: 'quality' }]
  if (model.family === 'grok-video' || model.family === 'seedance-video') {
    return model.resolutions.map(value => ({
      key: `${model.id}:${value}`,
      value,
      label: `${value.toUpperCase()} · 高清视频`,
      field: 'resolution',
    }))
  }
  if (model.resolutions.length) return model.resolutions.map(value => ({ key: `${model.id}:${value}`, value, label: `${value.toUpperCase()} · 标准`, field: 'resolution' }))
  return [{ key: `${model.id}:auto`, value: 'auto', label: '标准 · 自动画质', field: 'quality' },
    ...['low', 'medium', 'high'].map((value, i) => ({ key: `${model.id}:${value}`, value, label: ['低画质', '标准画质', '高画质'][i]!, field: 'quality' as const }))]
}

export function studioLines(keys: ApiKey[]): StudioLine[] {
  const seen = new Set<string>()
  return keys.flatMap(key => {
    // A multi-group key is an automatic route, not a user-selected single group.
    const identity = key.group_ids && key.group_ids.length > 1 ? `key:${key.id}` : key.group_id ? `group:${key.group_id}` : `key:${key.id}`
    if (seen.has(identity)) return []
    seen.add(identity)
    return [{
      id: String(key.id),
      key,
      groupId: key.group_ids && key.group_ids.length > 1 ? null : key.group_id,
      name: key.group_ids && key.group_ids.length > 1 ? key.name : key.group?.name || key.name,
      description: key.group_ids && key.group_ids.length > 1 ? '' : (key.group?.description || ''),
      platform: key.group?.platform || '',
      allowImageGeneration: key.group?.allow_image_generation !== false,
      automatic: !!key.group_ids && key.group_ids.length > 1,
    }]
  })
}

export function studioLinesFromCatalog(
  groups: StudioCatalogGroup[],
  kind?: MediaKind,
  includeDescribeOnly = false,
): StudioLine[] {
  const mapped = groups.map(group => {
    const normalized = kind ? normalizeModels(group.models || [], kind) : []
    const mediaModels = kind === 'image'
      ? normalized.filter(m => includeDescribeOnly ? m.operation === 'describe' : m.operation !== 'describe')
      : normalized
    return {
      id: String(group.id),
      groupId: group.id,
      group,
      name: group.name,
      description: group.description || '',
      platform: group.platform,
      allowImageGeneration: group.allow_image_generation !== false,
      automatic: false,
      _hasModels: mediaModels.length > 0,
      _usable: mediaModels.length > 0 && (kind !== 'image' || includeDescribeOnly || group.allow_image_generation !== false),
    }
  })
  const filtered = kind
    ? mapped.filter(item => (kind === 'image' && !includeDescribeOnly ? item.allowImageGeneration : item._hasModels))
    : mapped
  const sorted = [...filtered].sort((a, b) => Number(b._usable) - Number(a._usable))
  return sorted.map(({ _hasModels: _h, _usable: _u, ...line }) => line)
}

export function imagePriceEntries(data: ModelPlazaResponse | null) { return mediaEntries(data).filter(entry => entry.kind === 'image') }
export function videoPriceEntries(data: ModelPlazaResponse | null) { return mediaEntries(data).filter(entry => entry.kind === 'video') }

export function plazaResponseFromCatalog(groups: StudioCatalogGroup[]): ModelPlazaResponse {
  return {
    description: '',
    groups: groups.filter(g => g.plaza_models && g.plaza_models.length > 0).map(g => ({
      id: g.id,
      name: g.name,
      description: g.description,
      platform: g.platform,
      subscription_type: g.subscription_type,
      rate_multiplier: g.rate_multiplier,
      user_rate_multiplier: g.user_rate_multiplier ?? undefined,
      peak_rate_enabled: false,
      peak_start: '',
      peak_end: '',
      peak_rate_multiplier: 1,
      is_exclusive: g.is_exclusive,
      image_rate_independent: g.image_rate_independent,
      image_rate_multiplier: g.image_rate_multiplier,
      video_rate_independent: g.video_rate_independent,
      video_rate_multiplier: g.video_rate_multiplier,
      long_context_pricing_enabled: false,
      models: g.plaza_models || [],
    })),
  }
}

export function unitPrice(entries: MediaPriceEntry[], groupId: number | null | undefined, modelId: string, resolution: string): number | null {
  if (!groupId) return null
  const entry = entries.find(item => item.group.id === groupId && item.id === modelId)
  if (!entry || entry.variableTimePrice || entry.pricingConflict || entry.status !== 'priced') return null
  const candidates = entry.tiers.filter(tier => !tier.period)
  const tier = candidates.find(tier => tier.name.toLowerCase() === resolution.toLowerCase())
    || (candidates.length === 1 ? candidates[0] : undefined)
  return tier?.price != null && Number.isFinite(tier.price) && tier.price >= 0 ? tier.price : null
}

function canonicalImagePriceModel(modelId: string): string {
  const m = modelId.trim().toLowerCase()
  const idx = m.lastIndexOf('/')
  return idx >= 0 && idx + 1 < m.length ? m.slice(idx + 1) : m
}

function lookupImageModelTierMap(
  map: Record<string, Record<string, number>> | undefined,
  modelId: string,
  tier: string,
): number | null {
  if (!map || !modelId) return null
  const cm = canonicalImagePriceModel(modelId)
  if (!cm) return null
  const lowerTier = (tier.trim() || '1k').toLowerCase()
  const matchKey = Object.keys(map).find(k => canonicalImagePriceModel(k) === cm)
  if (!matchKey) return null
  const tiers = map[matchKey]
  if (!tiers) return null
  const tierKey = Object.keys(tiers).find(k => k.trim().toLowerCase() === lowerTier)
    || Object.keys(tiers).find(k => k.trim().toLowerCase() === 'default')
  if (!tierKey) return null
  const value = tiers[tierKey]
  return typeof value === 'number' && Number.isFinite(value) && value >= 0 ? value : null
}

function lookupModelTierMap(
  map: Record<string, Record<string, number>> | undefined,
  modelId: string,
  tier: string,
): number | null {
  if (!map || !modelId) return null
  const lowerModel = modelId.toLowerCase()
  const lowerTier = tier.toLowerCase()
  const matchKey = Object.keys(map).find(k => k.toLowerCase() === lowerModel)
    || Object.keys(map).find(k => lowerModel.startsWith(k.toLowerCase()))
  if (!matchKey) return null
  const tiers = map[matchKey]
  if (!tiers) return null
  const tierKey = Object.keys(tiers).find(k => k.toLowerCase() === lowerTier)
    || Object.keys(tiers).find(k => k.toLowerCase() === 'default' || k.toLowerCase() === '1k' || k.toLowerCase() === '720p')
    || Object.keys(tiers)[0]
  if (!tierKey) return null
  const value = tiers[tierKey]
  return typeof value === 'number' && Number.isFinite(value) && value >= 0 ? value : null
}

export function directGroupUnitPrice(
  group: StudioCatalogGroup | null | undefined,
  kind: MediaKind,
  modelId: string,
  tier: string,
): number | null {
  if (!group) return null
  const baseRate = group.user_rate_multiplier != null && Number.isFinite(group.user_rate_multiplier)
    ? group.user_rate_multiplier
    : Number.isFinite(group.rate_multiplier) ? group.rate_multiplier : 1
  if (kind === 'image') {
    const mult = group.image_rate_independent ? (Number.isFinite(group.image_rate_multiplier) ? group.image_rate_multiplier : 1) : baseRate
    const fromModelMap = lookupImageModelTierMap(group.image_model_prices, modelId, tier)
    if (fromModelMap != null) return fromModelMap * mult
    const t = tier.toLowerCase()
    const raw = t === '4k' ? group.image_price_4k : t === '2k' ? group.image_price_2k : group.image_price_1k
    if (raw != null && Number.isFinite(raw) && raw >= 0) return raw * mult
    return null
  }
  const mult = group.video_rate_independent ? (Number.isFinite(group.video_rate_multiplier) ? group.video_rate_multiplier : 1) : baseRate
  const fromModelMap = lookupModelTierMap(group.video_model_prices, modelId, tier)
  if (fromModelMap != null) return fromModelMap * mult
  const t = tier.toLowerCase()
  const raw = t === '1080p' ? group.video_price_1080p : t === '480p' ? group.video_price_480p : group.video_price_720p
  if (raw != null && Number.isFinite(raw) && raw >= 0) return raw * mult
  return null
}

export function resolveStudioUnitPrice(
  entries: MediaPriceEntry[],
  group: StudioCatalogGroup | null | undefined,
  kind: MediaKind,
  modelId: string,
  tier: string,
): number | null {
  const fromPlaza = unitPrice(entries, group?.id, modelId, tier)
  if (fromPlaza != null) return fromPlaza
  return directGroupUnitPrice(group, kind, modelId, tier)
}

const REFERENCE_PIXELS: Record<string, Record<string, string>> = {
  '1k': {
    '1:1': '1024x1024', '2:3': '848x1264', '3:2': '1264x848', '3:4': '896x1200',
    '4:3': '1200x896', '9:16': '768x1376', '16:9': '1376x768', '21:9': '1584x672',
    '2:1': '1440x720', '1:2': '720x1440', '19.5:9': '1560x720', '9:19.5': '720x1560',
    '20:9': '1600x720', '9:20': '720x1600',
  },
  '2k': {
    '1:1': '2048x2048', '2:3': '1696x2528', '3:2': '2528x1696', '3:4': '1792x2400',
    '4:3': '2400x1792', '9:16': '1536x2752', '16:9': '2752x1536', '21:9': '3168x1344',
    '2:1': '2880x1440', '1:2': '1440x2880', '19.5:9': '3120x1440', '9:19.5': '1440x3120',
    '20:9': '3200x1440', '9:20': '1440x3200',
  },
  '4k': {
    '1:1': '4096x4096', '2:3': '2336x3520', '3:2': '3520x2336', '3:4': '2560x3456',
    '4:3': '3456x2560', '9:16': '2176x3840', '16:9': '3840x2176', '21:9': '4608x1920',
  },
}

const OPENAI_IMAGE2_PIXELS: Record<string, Record<string, string>> = {
  '1k': {
    '1:1': '1024x1024', '2:3': '688x1024', '3:2': '1024x688', '3:4': '768x1024',
    '4:3': '1024x768', '9:16': '576x1024', '16:9': '1024x576', '21:9': '1024x432',
  },
  '2k': {
    '1:1': '2048x2048', '2:3': '1360x2048', '3:2': '2048x1360', '3:4': '1536x2048',
    '4:3': '2048x1536', '9:16': '1152x2048', '16:9': '2048x1152', '21:9': '2048x864',
  },
  '4k': {
    '1:1': '4096x4096', '2:3': '2336x3520', '3:2': '3520x2336', '3:4': '2560x3456',
    '4:3': '3456x2560', '9:16': '2160x3840', '16:9': '3840x2160', '21:9': '4096x1728',
  },
}

export function openAIImage2SizeFor(ratio: string, resolution: string): string {
  const tier = (resolution || '1k').toLowerCase()
  return OPENAI_IMAGE2_PIXELS[tier]?.[ratio] || OPENAI_IMAGE2_PIXELS[tier]?.['1:1'] || '1024x1024'
}

export function pixelDimensionsForRatio(ratio: string, resolution: string, family?: MediaModel['family']): string {
  const tier = (resolution || '1k').toLowerCase()
  if (family === 'openai-image') {
    return OPENAI_IMAGE2_PIXELS[tier]?.[ratio] || OPENAI_IMAGE2_PIXELS['1k']?.[ratio] || ''
  }
  return REFERENCE_PIXELS[tier]?.[ratio] || REFERENCE_PIXELS['1k']?.[ratio] || ''
}

export function ratioOrientationLabel(ratio: string): string {
  const [w, h] = ratio.split(':').map(Number)
  if (!w || !h) return ratio
  if (Math.abs(w - h) < 0.05) return `${ratio} 方形`
  return w > h ? `${ratio} 横屏` : `${ratio} 竖屏`
}

export { mediaMoney }

export function aspectForSize(value: string) {
  const [width, height] = value.split('x').map(Number)
  if (!width || !height) return '1:1'
  const gcd = (a: number, b: number): number => b ? gcd(b, a % b) : a
  const div = gcd(width, height)
  return `${width / div}:${height / div}`
}

export function ratioStyle(value: string) {
  const [width, height] = value.split(':').map(Number)
  const maximum = Math.max(width || 1, height || 1)
  return { width: `${Math.round((width || 1) / maximum * 30)}px`, height: `${Math.round((height || 1) / maximum * 30)}px` }
}
