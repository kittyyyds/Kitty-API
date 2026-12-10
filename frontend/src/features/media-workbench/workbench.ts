import { buildGatewayUrl } from '@/api/url'
import type { StudioMediaAsset } from '@/api/studioMedia'
import type { ApiKey } from '@/types'

export type MediaKind = 'image' | 'video'
export type JobStatus = 'submitting' | 'processing' | 'paused' | 'completed' | 'failed' | 'uncertain'
export type VideoMode = 'generate' | 'edit' | 'extend'
export interface MediaModel {
  id: string
  family: 'openai-image' | 'grok-image' | 'grok-video' | 'seedance-video' | 'gemini-image' | 'openai-vision' | 'gemini-vision'
  ratios: string[]
  resolutions: string[]
  sizes: string[]
  maxReferences: number
  maxCount: number
  minDuration?: number
  maxDuration?: number
  defaultDuration?: number
  supportsEdit?: boolean
  supportsExtend?: boolean
  formats?: string[]
  operation?: 'image' | 'describe'
  disabledReason?: string
}
export interface MediaJob {
  id: string
  ownerId: number
  kind: MediaKind
  keyId: number | null
  keyName: string
  groupId?: number | null
  groupName?: string
  model: string
  prompt: string
  params: Record<string, string | number>
  createdAt: number
  status: JobStatus
  serverId: string
  favorite: boolean
  error: string
  // Preview data stays in memory. Results are recovered using authenticated GETs or server archive.
  outputs: string[]
  mediaAssets?: StudioMediaAsset[]
  assetIds?: string[]
  expiresAt?: string
  extendedDays?: number
  retentionExpired?: boolean
  operation?: 'image' | 'describe' | 'video'
  videoMode?: VideoMode
  sourceVideoUrl?: string
  progress?: number
  outputText?: string
}
export interface RetentionDisplay {
  expired: boolean
  urgent: boolean
  extended: boolean
  label: string
}
export function formatRetentionRemaining(
  expiresAt: string | undefined,
  nowMs: number,
  extendedDays = 0,
): RetentionDisplay | null {
  if (!expiresAt) return null
  const expiryMs = Date.parse(expiresAt)
  if (!Number.isFinite(expiryMs)) return null
  const diffMs = expiryMs - nowMs
  if (diffMs <= 0) {
    return { expired: true, urgent: false, extended: false, label: '已过期自动清理' }
  }
  const totalMinutes = Math.max(1, Math.floor(diffMs / 60_000))
  const days = Math.floor(totalMinutes / (24 * 60))
  const hours = Math.floor((totalMinutes % (24 * 60)) / 60)
  const minutes = totalMinutes % 60
  let span = ''
  if (days > 0) span = hours > 0 ? `${days}天${hours}小时` : `${days}天`
  else if (hours > 0) span = minutes > 0 ? `${hours}小时${minutes}分` : `${hours}小时`
  else span = `${minutes}分钟`
  const extended = extendedDays > 0
  return {
    expired: false,
    urgent: diffMs < 30 * 60_000,
    extended,
    label: extended ? `已续期 · 剩余 ${span}` : `暂存剩余 ${span}`,
  }
}
export const IMAGE_SIZES = ['1024x1024', '1536x1024', '1024x1536']
export const GEMINI_IMAGE_RATIOS = ['1:1', '2:3', '3:2', '3:4', '4:3', '9:16', '16:9', '21:9']
export const GROK_RATIOS = ['1:1', '2:3', '3:2', '3:4', '4:3', '9:16', '16:9', '2:1', '1:2', '19.5:9', '9:19.5', '20:9', '9:20']
export const VIDEO_RATIOS = ['16:9', '9:16', '1:1', '4:3', '3:4', '3:2', '2:3']
export const SEEDANCE_RATIOS = ['16:9', '9:16', '1:1', '4:3', '3:4', '21:9']
export const HISTORY_LIMIT = 60

export function readableError(error: unknown): string {
  const raw = error instanceof Error
    ? error.message
    : error && typeof error === 'object' && typeof (error as { message?: unknown }).message === 'string' && (error as { message: string }).message.trim()
      ? (error as { message: string }).message
      : '请求未能完成，请稍后重试。'
  return raw
    .replace(/(?:Bearer\s+)?(?:sk|lt-img|lt-vid)-[\w-]{8,}/gi, '[密钥已隐藏]').slice(0, 500)
}

export function usableSecret(key: Partial<ApiKey> | null | undefined): string {
  if (!key || key.secret_available !== true) return ''
  const value = String(key.key || '').trim()
  return value && !/[\s*…]/u.test(value) && !value.includes('...') ? value : ''
}

export async function loadMediaModels(secret: string, kind: MediaKind, signal?: AbortSignal): Promise<MediaModel[]> {
  if (!secret.trim()) throw new Error('请先选择可用的密钥。')
  const response = await fetch(buildGatewayUrl('/v1/models'), {
    headers: { Authorization: `Bearer ${secret}` }, signal, cache: 'no-store', credentials: 'omit', redirect: 'error',
  })
  const text = await response.text()
  let data: unknown
  try { data = JSON.parse(text) } catch { throw new Error(`模型目录返回了无效内容（HTTP ${response.status}）。`) }
  if (!response.ok) {
    const payload = data as { error?: { message?: string }; message?: string }
    throw new Error(payload.error?.message || payload.message || `模型目录读取失败（HTTP ${response.status}）。`)
  }
  const list = (data as { data?: unknown[] }).data
  return normalizeModels(Array.isArray(list) ? list : [], kind)
}

export function normalizeModels(items: unknown[], kind: MediaKind): MediaModel[] {
  const models = new Map<string, MediaModel>()
  for (const raw of items) {
    let id = ''
    let supported = true
    if (typeof raw === 'string') {
      id = raw.trim()
    } else if (raw && typeof raw === 'object') {
      const item = raw as { id?: unknown; capabilities?: { supported?: boolean } }
      id = typeof item.id === 'string' ? item.id.trim() : ''
      supported = item.capabilities?.supported !== false
    }
    if (!id || id.length > 200 || !supported) continue
    if (kind === 'image' && /^gpt-image-[\w.-]+$/i.test(id)) {
      const isNextGen = !/^gpt-image-1(?:$|[.-])/i.test(id)
      models.set(id, isNextGen
        ? { id, family: 'openai-image', ratios: GEMINI_IMAGE_RATIOS, resolutions: ['1K', '2K', '4K'], sizes: [], maxReferences: 5, maxCount: 8, operation: 'image' }
        : { id, family: 'openai-image', ratios: [], resolutions: [], sizes: IMAGE_SIZES, maxReferences: 5, maxCount: 8, operation: 'image' })
    } else if (kind === 'image' && /^grok-imagine-image(?:-(?:2\.0|quality))?$/i.test(id)) {
      models.set(id, { id, family: 'grok-image', ratios: GROK_RATIOS, resolutions: ['1k', '2k'], sizes: [], maxReferences: 5, maxCount: 4, operation: 'image' })
    } else if (kind === 'image' && /^gemini-[\w.-]+(?:image)(?:-[\w.-]+)?$/i.test(id)) {
      models.set(id, { id, family: 'gemini-image', ratios: GEMINI_IMAGE_RATIOS, resolutions: /^gemini-2\.5/i.test(id) ? ['1K'] : ['1K', '2K', '4K'], sizes: [], maxReferences: 5, maxCount: 1, operation: 'image' })
    } else if (kind === 'image' && /^gemini-\d[\w.-]*(?:flash|pro)[\w.-]*$/i.test(id) && !/image|tts|audio|live|embedding|robotics|computer-use/i.test(id)) {
      models.set(id, { id, family: 'gemini-vision', ratios: [], resolutions: [], sizes: [], maxReferences: 1, maxCount: 1, operation: 'describe' })
    } else if (kind === 'image' && /^gpt-(?:4o|4\.1|5(?:\.\d+)?)(?:-(?:mini|nano))?(?:-\d{4}-\d{2}-\d{2})?$/i.test(id)) {
      models.set(id, { id, family: 'openai-vision', ratios: [], resolutions: [], sizes: [], maxReferences: 1, maxCount: 1, operation: 'describe' })
    } else if (kind === 'video' && /^grok-imagine-video(?:-1\.5)?$/i.test(id)) {
      models.set(id, {
        id, family: 'grok-video', ratios: VIDEO_RATIOS,
        resolutions: id.endsWith('-1.5') ? ['480p', '720p', '1080p'] : ['480p', '720p'],
        sizes: [], maxReferences: 1, maxCount: 1, minDuration: 1, maxDuration: 15, defaultDuration: 6,
        supportsEdit: true, supportsExtend: true,
      })
    } else if (kind === 'video' && /seedance/i.test(id)) {
      models.set(id, {
        id, family: 'seedance-video', ratios: SEEDANCE_RATIOS,
        resolutions: ['480p', '720p', '1080p'],
        sizes: [], maxReferences: 1, maxCount: 1, minDuration: 4, maxDuration: 12, defaultDuration: 5,
        supportsEdit: false, supportsExtend: false,
      })
    }
  }
  return [...models.values()]
}

export function safeMediaURL(value: string, origin = window.location.origin): string {
  if (!value || !value.trim()) return ''
  if (/^data:image\/(?:png|jpeg|webp|gif|avif);base64,[a-z0-9+/=\r\n]+$/i.test(value)) return value
  if (value.startsWith('blob:')) {
    try { return new URL(value.slice(5)).origin === origin ? value : '' } catch { return '' }
  }
  try {
    const url = new URL(value, origin)
    if (url.username || url.password || value.startsWith('//')) return ''
    if (url.protocol === 'https:' || (url.origin === origin && url.protocol === 'http:')) return url.href
  } catch { /* Unsupported source; never render script/HTML/SVG URLs. */ }
  return ''
}

export function batchPrompts(value: string): string[] {
  const prompts = value.split(/\r?\n/).map(line => line.trim()).filter(Boolean)
  if (!prompts.length) throw new Error('请至少输入一行提示词。')
  if (prompts.length > 6) throw new Error('每批最多 6 条提示词，请分批提交。')
  if (prompts.some(prompt => prompt.length > 64000)) throw new Error('每条提示词不能超过 64000 字。')
  return prompts
}

export function validateReferences(files: File[], maximum: number): void {
  if (files.length > maximum) throw new Error(`最多添加 ${maximum} 张参考图。`)
  if (files.reduce((total, file) => total + file.size, 0) > 50 * 1024 * 1024) throw new Error('参考图总大小不能超过 50 MB。')
  for (const file of files) {
    if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type)) throw new Error('参考图仅支持 PNG、JPG、WebP。')
    if (file.size <= 0 || file.size > 20 * 1024 * 1024) throw new Error('每张参考图需大于 0 且不超过 20 MB。')
  }
}

export function statusLabel(status: JobStatus): string {
  return { submitting: '正在提交', processing: '生成中', paused: '查询已暂停', completed: '已完成', failed: '生成失败', uncertain: '提交待核对' }[status]
}

export function isActiveJob(job: MediaJob): boolean {
  return ['submitting', 'processing', 'paused', 'uncertain'].includes(job.status)
}
