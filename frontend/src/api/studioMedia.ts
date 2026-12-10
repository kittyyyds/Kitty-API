import { apiClient } from './client'
import { getStudioAuthToken } from './studio'

export const DEFAULT_IMAGE_RETENTION_HOURS = 2
export const DEFAULT_IMAGE_EXTEND_PRICE_PER_DAY = 0.01
export const DEFAULT_VIDEO_RETENTION_HOURS = 12
export const DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY = 0.1

export interface StudioMediaAsset {
  id: string
  job_id: string
  kind: 'image' | 'video'
  model: string
  prompt: string
  group_id?: number | null
  group_name?: string
  params?: Record<string, string | number>
  mime_type: string
  size_bytes: number
  url: string
  created_at: string
  expires_at: string
  remaining_seconds: number
  extended_days: number
  extension_spent: number
  extend_price_per_day: number
  default_retention_hours: number
}

export interface StudioMediaListResponse {
  items: StudioMediaAsset[]
  image_retention_hours: number
  image_extend_price_per_day: number
  video_retention_hours: number
  video_extend_price_per_day: number
}

export interface StudioMediaExtendResponse {
  asset: StudioMediaAsset
  charged: number
  days: number
  new_balance: number
}

export interface ArchiveStudioMediaMeta {
  kind: 'image' | 'video'
  job_id: string
  model: string
  prompt: string
  group_id?: number | null
  group_name?: string
  params?: Record<string, string | number>
}

export interface ArchiveStudioMediaFilePayload extends ArchiveStudioMediaMeta {
  file: Blob
  filename?: string
}

export interface ArchiveStudioMediaSourcePayload extends ArchiveStudioMediaMeta {
  data_url?: string
  source_url?: string
}

function toError(cause: unknown, fallback: string): Error {
  if (cause instanceof Error) return cause
  if (cause && typeof cause === 'object' && typeof (cause as { message?: unknown }).message === 'string') {
    const msg = (cause as { message: string }).message.trim()
    if (msg) return new Error(msg)
  }
  return new Error(fallback)
}

function defaultFilename(kind: 'image' | 'video', mimeType?: string): string {
  const mime = (mimeType || '').split(';', 1)[0]?.trim().toLowerCase() || ''
  if (kind === 'video') return mime === 'video/webm' ? 'studio-video.webm' : 'studio-video.mp4'
  if (mime === 'image/jpeg') return 'studio-image.jpg'
  if (mime === 'image/webp') return 'studio-image.webp'
  if (mime === 'image/gif') return 'studio-image.gif'
  if (mime === 'image/avif') return 'studio-image.avif'
  return 'studio-image.png'
}

function normalizeAsset(raw: unknown): StudioMediaAsset | null {
  if (!raw || typeof raw !== 'object') return null
  const a = raw as Record<string, unknown>
  const id = typeof a.id === 'string' ? a.id.trim() : ''
  const url = typeof a.url === 'string' ? a.url.trim() : ''
  const kind = a.kind === 'video' ? 'video' : a.kind === 'image' ? 'image' : null
  if (!id || !url || !kind) return null
  return {
    id,
    job_id: typeof a.job_id === 'string' ? a.job_id : '',
    kind,
    model: typeof a.model === 'string' ? a.model : '',
    prompt: typeof a.prompt === 'string' ? a.prompt : '',
    group_id: typeof a.group_id === 'number' && a.group_id > 0 ? a.group_id : null,
    group_name: typeof a.group_name === 'string' ? a.group_name : '',
    params: a.params && typeof a.params === 'object' && !Array.isArray(a.params)
      ? (a.params as Record<string, string | number>)
      : {},
    mime_type: typeof a.mime_type === 'string' ? a.mime_type : '',
    size_bytes: Number(a.size_bytes) || 0,
    url,
    created_at: typeof a.created_at === 'string' ? a.created_at : new Date().toISOString(),
    expires_at: typeof a.expires_at === 'string' ? a.expires_at : '',
    remaining_seconds: Number(a.remaining_seconds) || 0,
    extended_days: Number(a.extended_days) || 0,
    extension_spent: Number(a.extension_spent) || 0,
    extend_price_per_day: Number(a.extend_price_per_day) || (kind === 'video' ? DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY : DEFAULT_IMAGE_EXTEND_PRICE_PER_DAY),
    default_retention_hours: Number(a.default_retention_hours) || (kind === 'video' ? DEFAULT_VIDEO_RETENTION_HOURS : DEFAULT_IMAGE_RETENTION_HOURS),
  }
}

export async function listStudioMedia(kind: 'image' | 'video', signal?: AbortSignal): Promise<StudioMediaListResponse> {
  if (!getStudioAuthToken()) throw new Error('未登录，无法同步暂存媒体。')
  const { data } = await apiClient.get<StudioMediaListResponse>('/studio/media', {
    params: { kind },
    signal,
  })
  const items = Array.isArray(data?.items)
    ? data.items.map(normalizeAsset).filter((item): item is StudioMediaAsset => item !== null)
    : []
  return {
    items,
    image_retention_hours: Number(data?.image_retention_hours) || DEFAULT_IMAGE_RETENTION_HOURS,
    image_extend_price_per_day: Number(data?.image_extend_price_per_day) || DEFAULT_IMAGE_EXTEND_PRICE_PER_DAY,
    video_retention_hours: Number(data?.video_retention_hours) || DEFAULT_VIDEO_RETENTION_HOURS,
    video_extend_price_per_day: Number(data?.video_extend_price_per_day) || DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY,
  }
}

export async function archiveStudioMediaFile(
  payload: ArchiveStudioMediaFilePayload,
  signal?: AbortSignal,
): Promise<StudioMediaAsset | null> {
  if (!getStudioAuthToken()) return null
  try {
    const form = new FormData()
    form.append('file', payload.file, payload.filename || defaultFilename(payload.kind, payload.file.type))
    form.append('kind', payload.kind)
    form.append('job_id', payload.job_id)
    form.append('model', payload.model)
    form.append('prompt', payload.prompt)
    if (payload.group_id != null && payload.group_id > 0) form.append('group_id', String(payload.group_id))
    if (payload.group_name) form.append('group_name', payload.group_name)
    if (payload.params && Object.keys(payload.params).length) form.append('params', JSON.stringify(payload.params))

    const { data } = await apiClient.post<StudioMediaAsset>('/studio/media/archive', form, {
      headers: { 'Content-Type': 'multipart/form-data' },
      timeout: 120000,
      signal,
    })
    return normalizeAsset(data)
  } catch {
    return null
  }
}

export async function archiveStudioMediaSource(
  payload: ArchiveStudioMediaSourcePayload,
  signal?: AbortSignal,
): Promise<StudioMediaAsset | null> {
  if (!getStudioAuthToken()) return null
  try {
    const body: Record<string, unknown> = {
      kind: payload.kind,
      job_id: payload.job_id,
      model: payload.model,
      prompt: payload.prompt,
      params: payload.params || {},
    }
    if (payload.group_id != null && payload.group_id > 0) body.group_id = payload.group_id
    if (payload.group_name) body.group_name = payload.group_name
    if (payload.data_url) body.data_url = payload.data_url
    if (payload.source_url) body.source_url = payload.source_url

    const { data } = await apiClient.post<StudioMediaAsset>('/studio/media/archive', body, {
      timeout: 120000,
      signal,
    })
    return normalizeAsset(data)
  } catch {
    return null
  }
}

export async function extendStudioMedia(id: string, days = 1): Promise<StudioMediaExtendResponse> {
  if (!getStudioAuthToken()) throw new Error('请先登录后再续期保存。')
  try {
    const { data } = await apiClient.post<StudioMediaExtendResponse>(
      `/studio/media/${encodeURIComponent(id)}/extend`,
      { days },
    )
    const asset = normalizeAsset(data?.asset)
    if (!asset) throw new Error('续期响应无效，请刷新页面核对。')
    return {
      asset,
      charged: Number(data?.charged) || 0,
      days: Number(data?.days) || days,
      new_balance: Number(data?.new_balance) || 0,
    }
  } catch (cause) {
    throw toError(cause, '续期失败，请检查余额或稍后重试。')
  }
}

export async function deleteStudioMedia(id: string): Promise<{ deleted: boolean }> {
  if (!getStudioAuthToken() || !id.trim()) return { deleted: false }
  try {
    const { data } = await apiClient.delete<{ deleted?: boolean }>(`/studio/media/${encodeURIComponent(id)}`)
    return { deleted: !!data?.deleted }
  } catch {
    return { deleted: false }
  }
}
