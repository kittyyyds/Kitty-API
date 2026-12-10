import { apiClient } from './client'
import { buildApiUrl, buildGatewayUrl } from './url'
import type { PlazaModel } from './modelPlaza'

export interface StudioCatalogGroup {
  id: number
  name: string
  description: string
  platform: string
  subscription_type: string
  is_exclusive: boolean
  studio_only?: boolean
  allow_image_generation: boolean
  rate_multiplier: number
  user_rate_multiplier?: number | null
  image_rate_independent: boolean
  image_rate_multiplier: number
  image_price_1k?: number | null
  image_price_2k?: number | null
  image_price_4k?: number | null
  image_model_prices?: Record<string, Record<string, number>>
  video_rate_independent: boolean
  video_rate_multiplier: number
  video_price_480p?: number | null
  video_price_720p?: number | null
  video_price_1080p?: number | null
  video_model_prices?: Record<string, Record<string, number>>
  models: string[]
  plaza_models?: PlazaModel[]
}

export interface StudioCatalogResponse {
  async_image_enabled: boolean
  user_balance: number
  groups: StudioCatalogGroup[]
}

export interface SeedanceTaskStatus {
  taskId: string
  status: string
  videoUrl: string
  errorMessage: string
  progress?: number
}

export async function getStudioCatalog(signal?: AbortSignal): Promise<StudioCatalogResponse> {
  const { data } = await apiClient.get<StudioCatalogResponse>('/studio/catalog', { signal })
  return {
    async_image_enabled: !!data?.async_image_enabled,
    user_balance: Number(data?.user_balance) || 0,
    groups: Array.isArray(data?.groups) ? data.groups : [],
  }
}

export function getStudioAuthToken(): string {
  try {
    return (localStorage.getItem('auth_token') || '').trim()
  } catch {
    return ''
  }
}

export function studioMediaUrl(gatewayPath: string, studioGroupId?: number | null): string {
  const normalized = gatewayPath.startsWith('/') ? gatewayPath : `/${gatewayPath}`
  if (studioGroupId && studioGroupId > 0) {
    const suffix = normalized.startsWith('/v1/')
      ? normalized.slice(3)
      : normalized === '/v1'
        ? ''
        : normalized
    return buildApiUrl(`/studio/groups/${encodeURIComponent(String(studioGroupId))}${suffix}`)
  }
  return buildGatewayUrl(normalized)
}

export function studioMediaAuth(
  apiKey: string,
  studioGroupId?: number | null,
  sessionId = '',
): { headers: Record<string, string>; credentials: RequestCredentials } {
  if (studioGroupId && studioGroupId > 0) {
    const token = getStudioAuthToken()
    return {
      headers: {
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(sessionId.trim() ? { 'X-Session-Id': sessionId.trim() } : {}),
      },
      credentials: 'same-origin',
    }
  }
  if (!apiKey.trim()) throw new Error('未选择可用的调用线路。')
  return {
    headers: {
      Authorization: `Bearer ${apiKey}`,
      ...(sessionId.trim() ? { 'X-Session-Id': sessionId.trim() } : {}),
    },
    credentials: 'omit',
  }
}

function asRecord(value: unknown): Record<string, unknown> | null {
  return typeof value === 'object' && value !== null ? (value as Record<string, unknown>) : null
}

function asText(value: unknown): string {
  return typeof value === 'string' ? value.trim() : ''
}

function extractSeedanceError(payload: unknown, fallback: string): string {
  const rec = asRecord(payload)
  if (!rec) return fallback
  const errObj = asRecord(rec.error)
  const msg = asText(errObj?.message) || asText(rec.message) || asText(rec.detail) || asText(rec.error) || fallback
  return msg.length > 600 ? `${msg.slice(0, 600)}...` : msg
}

export async function createSeedanceTask(
  apiKey: string,
  body: Record<string, unknown>,
  options: { signal?: AbortSignal; sessionId?: string; studioGroupId?: number | null } = {},
): Promise<{ taskId: string }> {
  const auth = studioMediaAuth(apiKey, options.studioGroupId, options.sessionId)
  const response = await fetch(studioMediaUrl('/v1/contents/generations/tasks', options.studioGroupId), {
    method: 'POST',
    credentials: auth.credentials,
    redirect: 'error',
    cache: 'no-store',
    headers: { ...auth.headers, 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
    signal: options.signal,
  })
  const text = await response.text()
  let payload: unknown = null
  try { payload = text ? JSON.parse(text) : null } catch { payload = { message: text } }
  if (!response.ok) {
    throw new Error(extractSeedanceError(payload, `Seedance 视频任务提交失败（HTTP ${response.status}）。`))
  }
  const rec = asRecord(payload)
  const data = asRecord(rec?.data)
  const taskId = asText(rec?.id) || asText(rec?.task_id) || asText(data?.id) || asText(data?.task_id)
  if (!taskId) throw new Error('Seedance 接口未返回任务 ID，请先核对使用记录。')
  return { taskId }
}

export async function getSeedanceTask(
  apiKey: string,
  taskId: string,
  options: { signal?: AbortSignal; sessionId?: string; studioGroupId?: number | null } = {},
): Promise<SeedanceTaskStatus> {
  const normalized = taskId.trim()
  if (!normalized) throw new Error('缺少 Seedance 视频任务 ID。')
  const auth = studioMediaAuth(apiKey, options.studioGroupId, options.sessionId)
  const response = await fetch(
    studioMediaUrl(`/v1/contents/generations/tasks/${encodeURIComponent(normalized)}`, options.studioGroupId),
    {
      method: 'GET',
      credentials: auth.credentials,
      redirect: 'error',
      cache: 'no-store',
      headers: auth.headers,
      signal: options.signal,
    },
  )
  const text = await response.text()
  let payload: unknown = null
  try { payload = text ? JSON.parse(text) : null } catch { payload = { message: text } }
  if (!response.ok) {
    throw new Error(extractSeedanceError(payload, `Seedance 任务状态查询失败（HTTP ${response.status}）。`))
  }
  const rec = asRecord(payload)
  const data = asRecord(rec?.data)
  const source = data && asText(data.status) ? data : rec
  const content = asRecord(source?.content)
  const output = asRecord(source?.output)
  const status = asText(source?.status).toLowerCase() || 'running'
  const videoUrl = asText(content?.video_url)
    || asText(output?.video_url)
    || asText(source?.video_url)
    || asText(source?.url)
    || ''
  const rawProgress = Number(source?.progress)
  return {
    taskId: asText(source?.id) || normalized,
    status,
    videoUrl,
    errorMessage: extractSeedanceError(source, ''),
    ...(Number.isFinite(rawProgress) && rawProgress >= 0 && rawProgress <= 100 ? { progress: rawProgress } : {}),
  }
}

export const studioAPI = {
  getCatalog: getStudioCatalog,
  createSeedanceTask,
  getSeedanceTask,
}
