import { HISTORY_LIMIT, type MediaJob, type VideoMode } from './workbench'
const prefix = 'kitty.media-workbench.v1.'
const MAX_TIMESTAMP_MS = 4102444800000 // 2100-01-01
function allowedParams(raw: Record<string, unknown> | undefined): Record<string, string | number> {
  const out: Record<string, string | number> = {}
  for (const key of ['size', 'aspect_ratio', 'resolution', 'duration', 'quality', 'background', 'n', 'output_format', 'video_mode']) {
    const value = raw?.[key]
    if (typeof value === 'string') out[key] = value.slice(0, 40)
    else if (typeof value === 'number' && Number.isFinite(value)) out[key] = value
  }
  return out
}
function storeKey(ownerId: number) { return `${prefix}${ownerId}` }
function validVideoMode(raw: unknown): VideoMode | undefined {
  return raw === 'generate' || raw === 'edit' || raw === 'extend' ? raw : undefined
}
function validAssetIds(raw: unknown): string[] {
  if (!Array.isArray(raw)) return []
  return raw
    .filter((item): item is string => typeof item === 'string' && item.trim().length > 0)
    .map(item => item.trim().slice(0, 120))
    .slice(0, 16)
}
function validIsoDate(raw: unknown): string | undefined {
  if (typeof raw !== 'string') return undefined
  const trimmed = raw.trim().slice(0, 64)
  if (!trimmed) return undefined
  const ms = Date.parse(trimmed)
  return Number.isFinite(ms) && ms > 0 && ms < MAX_TIMESTAMP_MS ? trimmed : undefined
}
export function saveHistory(ownerId: number, jobs: MediaJob[], storage: Pick<Storage, 'setItem'> = localStorage): boolean {
  if (!ownerId) return false
  // Persist metadata only: never save API keys, reference files, error details, or signed media URLs.
  const records = jobs.filter(job => job.ownerId === ownerId).slice(0, HISTORY_LIMIT).map(job => {
    const assetIds = validAssetIds(job.assetIds)
    const expiresAt = validIsoDate(job.expiresAt)
    const extendedDays = typeof job.extendedDays === 'number' && Number.isFinite(job.extendedDays) && job.extendedDays > 0
      ? Math.floor(job.extendedDays)
      : undefined
    return {
      id: job.id, ownerId: job.ownerId, kind: job.kind, keyId: job.keyId, keyName: job.keyName.slice(0, 120),
      groupId: typeof job.groupId === 'number' && job.groupId > 0 ? job.groupId : null,
      groupName: typeof job.groupName === 'string' ? job.groupName.slice(0, 120) : '',
      model: job.model.slice(0, 120), prompt: job.prompt.slice(0, 4000), params: allowedParams(job.params),
      createdAt: job.createdAt, status: job.status, serverId: job.serverId.slice(0, 200), favorite: !!job.favorite,
      operation: job.operation === 'describe' ? 'describe' : job.kind === 'video' || job.operation === 'video' ? 'video' : 'image',
      videoMode: validVideoMode(job.videoMode),
      outputText: job.outputText ? job.outputText.slice(0, 16000) : '',
      ...(assetIds.length ? { assetIds } : {}),
      ...(expiresAt ? { expiresAt } : {}),
      ...(extendedDays ? { extendedDays } : {}),
      ...(job.retentionExpired ? { retentionExpired: true } : {}),
    }
  })
  try { storage.setItem(storeKey(ownerId), JSON.stringify(records)); return true } catch { return false }
}
export function loadHistory(ownerId: number, storage: Pick<Storage, 'getItem'> = localStorage): MediaJob[] {
  if (!ownerId) return []
  try {
    const parsed = JSON.parse(storage.getItem(storeKey(ownerId)) || '[]')
    if (!Array.isArray(parsed)) return []
    return parsed.slice(0, HISTORY_LIMIT).flatMap((raw: any): MediaJob[] => {
      if (!raw || typeof raw !== 'object' || raw.ownerId !== ownerId || (raw.kind !== 'image' && raw.kind !== 'video')) return []
      const id = typeof raw.id === 'string' ? raw.id.trim().slice(0, 120) : ''
      const createdAt = Number(raw.createdAt)
      if (!id || !Number.isFinite(createdAt) || createdAt <= 0 || createdAt >= MAX_TIMESTAMP_MS) return []
      const serverId = typeof raw.serverId === 'string' ? raw.serverId.slice(0, 200) : ''
      const storedStatus = String(raw.status || '')
      const status = storedStatus === 'completed' || storedStatus === 'failed' || storedStatus === 'uncertain' || storedStatus === 'paused'
        ? storedStatus : serverId ? 'paused' : 'uncertain'
      const groupId = typeof raw.groupId === 'number' && raw.groupId > 0 ? raw.groupId : null
      const groupName = typeof raw.groupName === 'string' ? raw.groupName.slice(0, 120) : ''
      const operation = raw.operation === 'describe' ? 'describe' : raw.kind === 'video' || raw.operation === 'video' ? 'video' : 'image'
      const assetIds = validAssetIds(raw.assetIds)
      const expiresAt = validIsoDate(raw.expiresAt)
      const extendedDays = typeof raw.extendedDays === 'number' && Number.isFinite(raw.extendedDays) && raw.extendedDays > 0
        ? Math.floor(raw.extendedDays)
        : undefined
      const retentionExpired = raw.retentionExpired === true || (!!expiresAt && Date.parse(expiresAt) <= Date.now())
      const restoredError = status === 'uncertain'
        ? '上次提交前页面已离开，请先核对使用记录，勿直接重试以免重复计费。'
        : retentionExpired && status === 'completed'
          ? (raw.kind === 'video' ? '临时保存已超过 12 小时并自动清理。' : '临时保存已超过 2 小时并自动清理。')
          : status === 'completed' && !serverId && operation !== 'describe' && assetIds.length === 0
            ? '本次同步任务的结果文件未保存在本机历史中，请使用生成后已下载的文件。'
            : ''
      return [{
        id, ownerId, kind: raw.kind,
        keyId: typeof raw.keyId === 'number' ? raw.keyId : null,
        keyName: String(raw.keyName || groupName || '').slice(0, 120),
        groupId, groupName: groupName || String(raw.keyName || '').slice(0, 120),
        model: String(raw.model || '').slice(0, 120), prompt: String(raw.prompt || '').slice(0, 4000),
        params: allowedParams(raw.params), createdAt, status, serverId,
        favorite: raw.favorite === true,
        operation,
        videoMode: validVideoMode(raw.videoMode),
        outputText: typeof raw.outputText === 'string' ? raw.outputText.slice(0, 16000) : '',
        ...(assetIds.length ? { assetIds } : {}),
        ...(expiresAt ? { expiresAt } : {}),
        ...(extendedDays ? { extendedDays } : {}),
        ...(retentionExpired ? { retentionExpired: true } : {}),
        error: restoredError, outputs: [],
      }]
    })
  } catch { return [] }
}
