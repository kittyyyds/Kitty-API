import { computed, onScopeDispose, reactive, ref, shallowReactive, watch, type Ref } from 'vue'
import { keysAPI } from '@/api/keys'
import { createSeedanceTask, getSeedanceTask, getStudioCatalog, type StudioCatalogGroup } from '@/api/studio'
import { submitAsyncImageGatewayRequest, submitImageGatewayRequest, pollAsyncImageGatewayTask, isAsyncImageTaskError, isAsyncImageGatewayUnavailableError } from '@/api/imageGeneration'
import { submitVideoGatewayRequest, getVideoGenerationStatus, createVideoContentURL } from '@/api/videoGeneration'
import { describeImage, fileDataURL, submitGeminiImage } from './nativeMedia'
import { useAuthStore } from '@/stores/auth'
import type { ApiKey } from '@/types'
import { loadHistory, saveHistory } from './history'
import { openAIImage2SizeFor } from './imageStudio'
import {
  archiveStudioMediaFile,
  archiveStudioMediaSource,
  deleteStudioMedia,
  extendStudioMedia,
  listStudioMedia,
  DEFAULT_IMAGE_EXTEND_PRICE_PER_DAY,
  DEFAULT_IMAGE_RETENTION_HOURS,
  DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY,
  DEFAULT_VIDEO_RETENTION_HOURS,
  type StudioMediaAsset,
} from '@/api/studioMedia'
import { batchPrompts, HISTORY_LIMIT, isActiveJob, loadMediaModels, normalizeModels, readableError, safeMediaURL, usableSecret, validateReferences, type MediaJob, type MediaKind, type MediaModel, type VideoMode } from './workbench'

export function useMediaWorkbench(kind: Ref<MediaKind>) {
  const auth = useAuthStore()
  const ownerId = computed(() => auth.user?.id || 0)
  const studioMode = ref(false)
  const catalogGroups = ref<StudioCatalogGroup[]>([])
  const asyncImageEnabled = ref(false)
  const userBalance = ref(0)
  const keys = ref<ApiKey[]>([])
  const selectedKey = ref<string>('')
  const manualSecret = ref('')
  const credential = ref('')
  const models = ref<MediaModel[]>([])
  const modelId = ref('')
  const model = computed(() => models.value.find(item => item.id === modelId.value))
  const selectedKeyInfo = computed(() => keys.value.find(key => String(key.id) === selectedKey.value))
  const selectedGroup = computed(() => studioMode.value
    ? catalogGroups.value.find(group => String(group.id) === selectedKey.value) ?? null
    : null)
  const selectedGroupId = computed(() => selectedGroup.value?.id ?? selectedKeyInfo.value?.group_id ?? null)
  const keysLoading = ref(false)
  const modelsLoading = ref(false)
  const error = ref('')
  const storageWarning = ref(false)
  const expanded = ref(true)
  const submitting = ref(false)
  const confirmOpen = ref(false)
  const mode = ref<'generate' | 'edit' | 'batch' | 'describe'>('generate')
  const videoMode = ref<VideoMode>('generate')
  const sourceVideoUrl = ref('')
  const batchRows = ref<Array<{ id: string; prompt: string; n: number; references: Array<{ file: File; url: string }> }>>([])
  const prompt = ref('')
  const form = reactive({ n: 1, size: '1024x1024', quality: 'auto', background: 'auto', resolution: '', aspect_ratio: kind.value === 'video' ? '16:9' : '1:1', duration: 6, output_format: 'png' })
  const imageReferences = ref<Array<{ file: File; url: string }>>([])
  const descriptionReferences = ref<Array<{ file: File; url: string }>>([])
  const references = computed({
    get: () => mode.value === 'describe' ? descriptionReferences.value : imageReferences.value,
    set: value => { if (mode.value === 'describe') descriptionReferences.value = value; else imageReferences.value = value },
  })
  const jobs = ref<MediaJob[]>([])
  const search = ref('')
  const filter = ref('all')
  const favoritesOnly = ref(false)
  const preview = ref<MediaJob | null>(null)
  const previewLoading = ref('')
  const mediaConfig = reactive({
    imageRetentionHours: DEFAULT_IMAGE_RETENTION_HOURS,
    imageExtendPricePerDay: DEFAULT_IMAGE_EXTEND_PRICE_PER_DAY,
    videoRetentionHours: DEFAULT_VIDEO_RETENTION_HOURS,
    videoExtendPricePerDay: DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY,
  })
  const extendingAssetId = ref('')
  const controllers = shallowReactive(new Map<string, AbortController>())
  const blobURLs = new Set<string>()
  const archivedAtMs = new WeakMap<MediaJob, number>()
  let catalogController: AbortController | undefined
  let keysController: AbortController | undefined
  let inspectionController: AbortController | undefined
  let mediaSyncController: AbortController | undefined
  let pendingModel: { key: string; model: string } | undefined
  let catalogVersion = 0
  let keysVersion = 0
  let mediaSyncVersion = 0
  let sessionVersion = 0
  let disposed = false
  const keyId = computed(() => studioMode.value ? null : (selectedKey.value === 'manual' ? null : Number(selectedKey.value) || null))
  const visibleJobs = computed(() => jobs.value.filter(job => job.kind === kind.value
    && (!favoritesOnly.value || job.favorite)
    && (filter.value === 'all' || (filter.value === 'active' ? isActiveJob(job) : job.status === filter.value))
    && (!search.value.trim() || `${job.prompt} ${job.model}`.toLowerCase().includes(search.value.trim().toLowerCase()))))
  const activeCount = computed(() => jobs.value.filter(job => job.kind === kind.value && isActiveJob(job)).length)
  const hasAuthTarget = computed(() => studioMode.value ? !!selectedGroup.value : !!credential.value)
  const canSubmit = computed(() => {
    if (!ownerId.value || !hasAuthTarget.value || !model.value || model.value.disabledReason || modelsLoading.value || submitting.value) {
      return false
    }
    if (kind.value === 'video') {
      if (!prompt.value.trim()) return false
      if (videoMode.value === 'edit') return !!model.value.supportsEdit && !!safeMediaURL(sourceVideoUrl.value.trim())
      if (videoMode.value === 'extend') return !!model.value.supportsExtend && !!safeMediaURL(sourceVideoUrl.value.trim())
      return true
    }
    if (mode.value === 'describe') return model.value.operation === 'describe' && references.value.length === 1
    if (model.value.operation === 'describe') return false
    const hasPrompt = mode.value === 'batch' && batchRows.value.length
      ? batchRows.value.some(row => row.prompt.trim())
      : !!prompt.value.trim()
    return hasPrompt && (mode.value !== 'edit' || references.value.length > 0)
  })
  const basePrice = computed(() => {
    const group = selectedGroup.value || selectedKeyInfo.value?.group
    if (!group) return ''
    if (kind.value === 'video') {
      const field = `video_price_${form.resolution}` as 'video_price_480p' | 'video_price_720p' | 'video_price_1080p'
      const price = (group as any)[field]
      return typeof price === 'number' ? `分组基准约 $${price}/秒（按实际倍率与时长结算）` : ''
    }
    const field = `image_price_${(form.resolution || '1k').toLowerCase()}` as 'image_price_1k' | 'image_price_2k' | 'image_price_4k'
    const price = (group as any)[field]
    return typeof price === 'number' ? `分组基准约 $${price}/张（按实际倍率结算）` : ''
  })

  function stillOwner(owner: number) { return !disposed && owner > 0 && owner === ownerId.value }
  function persist() { storageWarning.value = ownerId.value > 0 && !saveHistory(ownerId.value, jobs.value) }
  function abortAll() {
    catalogController?.abort(); keysController?.abort(); inspectionController?.abort(); mediaSyncController?.abort()
    for (const controller of controllers.values()) controller.abort()
    controllers.clear()
    for (const url of blobURLs) URL.revokeObjectURL(url)
    blobURLs.clear()
    preview.value = null
  }
  function earliestExpiry(assets: StudioMediaAsset[]): string | undefined {
    let earliest: { iso: string; ms: number } | undefined
    for (const asset of assets) {
      if (!asset.expires_at) continue
      const ms = Date.parse(asset.expires_at)
      if (!Number.isFinite(ms)) continue
      if (!earliest || ms < earliest.ms) earliest = { iso: asset.expires_at, ms }
    }
    return earliest?.iso
  }
  function applyAssetsToJob(job: MediaJob, assets: StudioMediaAsset[], mergedOutputs?: string[]) {
    const assetUrls = assets.map(a => safeMediaURL(a.url)).filter(Boolean)
    const nextOutputs = mergedOutputs && mergedOutputs.length ? mergedOutputs : assetUrls
    const nextSet = new Set(nextOutputs)
    for (const oldUrl of job.outputs) {
      if (!nextSet.has(oldUrl) && blobURLs.delete(oldUrl)) URL.revokeObjectURL(oldUrl)
    }
    job.mediaAssets = assets
    job.assetIds = assets.map(a => a.id)
    if (nextOutputs.length) job.outputs = nextOutputs
    job.expiresAt = earliestExpiry(assets)
    const maxExtended = Math.max(0, ...assets.map(a => Number(a.extended_days) || 0))
    job.extendedDays = maxExtended > 0 ? maxExtended : undefined
    job.retentionExpired = false
    if (
      job.status === 'completed'
      && (job.error.includes('同步接口') || job.error.includes('未保存在本机历史') || job.error.includes('临时保存已超过'))
    ) {
      job.error = ''
    }
  }
  function markJobRetentionExpired(job: MediaJob) {
    for (const oldUrl of job.outputs) {
      if (blobURLs.delete(oldUrl)) URL.revokeObjectURL(oldUrl)
    }
    job.mediaAssets = []
    job.outputs = []
    job.retentionExpired = true
    job.error = job.kind === 'video'
      ? `临时保存已超过 ${mediaConfig.videoRetentionHours} 小时并自动清理。`
      : `临时保存已超过 ${mediaConfig.imageRetentionHours} 小时并自动清理。`
  }
  async function syncServerMedia() {
    if (!ownerId.value) return
    const owner = ownerId.value
    const session = sessionVersion
    const currentKind = kind.value
    const version = ++mediaSyncVersion
    const syncStartedAt = Date.now()
    mediaSyncController?.abort()
    const controller = new AbortController()
    mediaSyncController = controller
    try {
      const res = await listStudioMedia(currentKind, controller.signal)
      if (!stillOwner(owner) || session !== sessionVersion || version !== mediaSyncVersion || kind.value !== currentKind) return
      if (res.image_retention_hours > 0) mediaConfig.imageRetentionHours = res.image_retention_hours
      if (res.image_extend_price_per_day > 0) mediaConfig.imageExtendPricePerDay = res.image_extend_price_per_day
      if (res.video_retention_hours > 0) mediaConfig.videoRetentionHours = res.video_retention_hours
      if (res.video_extend_price_per_day > 0) mediaConfig.videoExtendPricePerDay = res.video_extend_price_per_day

      const items = Array.isArray(res.items) ? res.items : []
      const byJobId = new Map<string, StudioMediaAsset[]>()
      const byAssetId = new Map<string, StudioMediaAsset>()
      for (const asset of items) {
        if (asset.kind !== currentKind) continue
        byAssetId.set(asset.id, asset)
        const key = asset.job_id || asset.id
        const list = byJobId.get(key)
        if (list) list.push(asset)
        else byJobId.set(key, [asset])
      }

      const consumed = new Set<string>()
      let changed = false
      for (const job of jobs.value) {
        if (job.kind !== currentKind) continue
        const matched: StudioMediaAsset[] = []
        const seen = new Set<string>()
        // Preserve previously persisted assetIds ordering first, then append any additional server assets chronologically.
        for (const id of job.assetIds || []) {
          const asset = byAssetId.get(id)
          if (asset && !seen.has(asset.id)) { seen.add(asset.id); matched.push(asset) }
        }
        const jobAssets = [...(byJobId.get(job.id) || [])].sort(
          (a, b) => (Date.parse(a.created_at) || 0) - (Date.parse(b.created_at) || 0),
        )
        for (const asset of jobAssets) {
          if (!seen.has(asset.id)) { seen.add(asset.id); matched.push(asset) }
        }
        if (matched.length) {
          for (const asset of matched) consumed.add(asset.id)
          applyAssetsToJob(job, matched)
          if (job.status !== 'completed') job.status = 'completed'
          changed = true
        } else if (
          job.status === 'completed'
          && (archivedAtMs.get(job) ?? 0) < syncStartedAt
          && ((job.assetIds && job.assetIds.length > 0) || (job.expiresAt && Date.parse(job.expiresAt) <= Date.now()))
        ) {
          markJobRetentionExpired(job)
          changed = true
        }
      }

      const remainingByJob = new Map<string, StudioMediaAsset[]>()
      for (const asset of items) {
        if (asset.kind !== currentKind || consumed.has(asset.id)) continue
        const key = asset.job_id || `media-${asset.id}`
        const list = remainingByJob.get(key)
        if (list) list.push(asset)
        else remainingByJob.set(key, [asset])
      }

      for (const [reconstructedId, rawGroup] of remainingByJob.entries()) {
        const group = [...rawGroup].sort((a, b) => (Date.parse(a.created_at) || 0) - (Date.parse(b.created_at) || 0))
        const primary = group[0]!
        const createdMs = Number.isFinite(Date.parse(primary.created_at)) ? Date.parse(primary.created_at) : Date.now()
        const restored = reactive<MediaJob>({
          id: reconstructedId,
          ownerId: owner,
          kind: primary.kind,
          keyId: null,
          keyName: primary.group_name || '服务端暂存',
          groupId: primary.group_id ?? null,
          groupName: primary.group_name || '服务端暂存',
          model: primary.model || '',
          prompt: primary.prompt || '',
          params: primary.params && typeof primary.params === 'object' ? { ...primary.params } : {},
          createdAt: createdMs,
          status: 'completed',
          operation: primary.kind === 'video' ? 'video' : 'image',
          serverId: '',
          favorite: false,
          error: '',
          outputs: [],
        })
        applyAssetsToJob(restored, group)
        jobs.value.push(restored)
        changed = true
      }

      if (changed) {
        jobs.value = [...jobs.value].sort((a, b) => b.createdAt - a.createdAt).slice(0, HISTORY_LIMIT)
        persist()
      }
    } catch {
      // Non-fatal: keep local history usable if server media sync fails or is aborted.
    }
  }
  async function archiveSingleOutput(
    job: MediaJob,
    output: string,
    signal?: AbortSignal,
  ): Promise<StudioMediaAsset | null> {
    const meta = {
      kind: job.kind,
      job_id: job.id,
      model: job.model,
      prompt: job.prompt,
      group_id: job.groupId ?? selectedGroupId.value ?? null,
      group_name: job.groupName || job.keyName || '',
      params: { ...job.params },
    }
    if (output.startsWith('data:') || output.startsWith('blob:')) {
      try {
        const res = await fetch(output)
        if (!res.ok) throw new Error('blob fetch failed')
        const blob = await res.blob()
        const asset = await archiveStudioMediaFile({ ...meta, file: blob }, signal)
        if (asset) return asset
      } catch {
        // Fall through to data_url fallback when fetch fails on data URLs.
      }
      if (output.startsWith('data:')) {
        return archiveStudioMediaSource({ ...meta, data_url: output }, signal)
      }
      return null
    }
    if (output.startsWith('https://') || output.startsWith('http://')) {
      return archiveStudioMediaSource({ ...meta, source_url: output }, signal)
    }
    return null
  }
  async function archiveJobOutputs(job: MediaJob, owner: number, session: number, rawOutputs: string[]) {
    if (!rawOutputs.length || !stillOwner(owner) || session !== sessionVersion) return
    try {
      const results = await Promise.all(rawOutputs.map(output => archiveSingleOutput(job, output)))
      if (!stillOwner(owner) || session !== sessionVersion) return
      const archivedAssets = results.filter((item): item is StudioMediaAsset => item !== null)
      if (!archivedAssets.length) return
      const mergedOutputs = rawOutputs
        .map((orig, idx) => {
          const asset = results[idx]
          return asset ? (safeMediaURL(asset.url) || orig) : orig
        })
        .filter(Boolean)
      archivedAtMs.set(job, Date.now())
      applyAssetsToJob(job, archivedAssets, mergedOutputs)
      persist()
    } catch {
      // Keep original outputs if archiving fails.
    }
  }
  async function archiveGrokVideoContent(
    job: MediaJob,
    secret: string,
    studioGroupId: number | null | undefined,
    owner: number,
    session: number,
  ) {
    if (!job.serverId || !stillOwner(owner) || session !== sessionVersion) return
    const key = `archive:${job.id}`
    const controller = new AbortController()
    controllers.set(key, controller)
    let blobUrl = ''
    try {
      blobUrl = studioGroupId
        ? await createVideoContentURL(secret, job.serverId, controller.signal, { studioGroupId })
        : await createVideoContentURL(secret, job.serverId, controller.signal)
      if (!stillOwner(owner) || session !== sessionVersion || controller.signal.aborted) {
        URL.revokeObjectURL(blobUrl)
        return
      }
      const asset = await archiveSingleOutput(job, blobUrl, controller.signal)
      if (!stillOwner(owner) || session !== sessionVersion) {
        URL.revokeObjectURL(blobUrl)
        return
      }
      if (asset) {
        URL.revokeObjectURL(blobUrl)
        archivedAtMs.set(job, Date.now())
        applyAssetsToJob(job, [asset])
        persist()
      } else {
        blobURLs.add(blobUrl)
        job.outputs = [blobUrl]
      }
    } catch {
      if (blobUrl) URL.revokeObjectURL(blobUrl)
    } finally {
      controllers.delete(key)
    }
  }
  async function extendRetention(job: MediaJob, assetId?: string, days = 1) {
    const targetId = assetId || job.mediaAssets?.[0]?.id || job.assetIds?.[0] || ''
    if (!targetId) throw new Error('该作品尚未保存到服务端暂存区，无法续期。')
    if (extendingAssetId.value) throw new Error('正在处理续期请求，请稍候。')
    extendingAssetId.value = targetId
    try {
      const res = await extendStudioMedia(targetId, days)
      if (res.asset) {
        const nextAssets = Array.isArray(job.mediaAssets) ? [...job.mediaAssets] : []
        const idx = nextAssets.findIndex(item => item.id === res.asset.id)
        const prevUrl = idx >= 0 ? safeMediaURL(nextAssets[idx]!.url) : ''
        const nextUrl = safeMediaURL(res.asset.url)
        if (idx >= 0) nextAssets[idx] = res.asset
        else nextAssets.push(res.asset)
        const mergedOutputs = job.outputs.length > nextAssets.length && prevUrl && nextUrl
          ? job.outputs.map(out => (safeMediaURL(out) === prevUrl ? nextUrl : out))
          : undefined
        applyAssetsToJob(job, nextAssets, mergedOutputs)
      }
      if (typeof res.new_balance === 'number' && Number.isFinite(res.new_balance)) {
        userBalance.value = res.new_balance
        if (auth.user && typeof auth.user === 'object') {
          (auth.user as { balance?: number }).balance = res.new_balance
        }
      }
      persist()
      return res
    } finally {
      extendingAssetId.value = ''
    }
  }
  function clearReferences(all = false) {
    const lists = all ? [imageReferences, descriptionReferences] : [references]
    for (const list of lists) {
      for (const item of list.value) URL.revokeObjectURL(item.url)
      list.value = []
    }
  }
  function clearBatchRows() {
    for (const row of batchRows.value) for (const item of row.references) URL.revokeObjectURL(item.url)
    batchRows.value = []
  }
  function addBatchRow() {
    if (batchRows.value.length >= 6) { error.value = '批量生成最多添加 6 条任务。'; return }
    batchRows.value.push({ id: `row-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`, prompt: '', n: 1, references: [] })
  }
  function removeBatchRow(id: string) {
    const row = batchRows.value.find(item => item.id === id)
    if (row) for (const item of row.references) URL.revokeObjectURL(item.url)
    batchRows.value = batchRows.value.filter(item => item.id !== id)
  }
  function addBatchReferences(id: string, files: File[]) {
    const row = batchRows.value.find(item => item.id === id)
    if (!row) return
    try {
      const next = [...row.references.map(item => item.file), ...files]
      validateReferences(next, model.value?.maxReferences || 5)
      row.references = [...row.references, ...files.map(file => ({ file, url: URL.createObjectURL(file) }))]
      error.value = ''
    } catch (cause) { error.value = readableError(cause) }
  }
  function removeBatchReference(id: string, index: number) {
    const row = batchRows.value.find(item => item.id === id)
    const removed = row?.references.splice(index, 1)[0]
    if (removed) URL.revokeObjectURL(removed.url)
  }
  function modelsForCatalogGroup(group: StudioCatalogGroup): MediaModel[] {
    const blocked = kind.value === 'image' && group.allow_image_generation === false
    return normalizeModels(group.models || [], kind.value).map(item => (
      blocked && item.operation !== 'describe'
        ? { ...item, disabledReason: '当前分组未开启图片生成权限，请切换分组或在后台开启。' }
        : item
    ))
  }
  function applyModelsList(list: MediaModel[]) {
    models.value = list
    const pending = pendingModel?.key === selectedKey.value ? pendingModel.model : ''
    pendingModel = undefined
    const preferred = models.value.find(item => item.id === pending)
      || models.value.find(item => (kind.value === 'image' && mode.value === 'describe')
        ? item.operation === 'describe'
        : item.operation !== 'describe' && !item.disabledReason)
      || models.value[0]
    modelId.value = preferred?.id || ''
  }
  function pickInitialCatalogGroup(groups: StudioCatalogGroup[]): StudioCatalogGroup | undefined {
    const withUsable = groups.find(g => modelsForCatalogGroup(g).some(m => !m.disabledReason && m.operation !== 'describe'))
    if (withUsable) return withUsable
    const withAllowed = kind.value === 'image' ? groups.find(g => g.allow_image_generation !== false) : undefined
    if (withAllowed) return withAllowed
    const withAny = groups.find(g => modelsForCatalogGroup(g).length > 0)
    return withAny || groups[0]
  }
  async function loadKeys() {
    if (!ownerId.value) return
    void syncServerMedia()
    const owner = ownerId.value; const version = ++keysVersion
    keysController?.abort(); keysController = new AbortController()
    keysLoading.value = true; error.value = ''
    try {
      // Option B: prefer keyless JWT studio catalog first
      try {
        const catalog = await getStudioCatalog(keysController.signal)
        if (!stillOwner(owner) || version !== keysVersion) return
        if (catalog && Array.isArray(catalog.groups)) {
          studioMode.value = true
          catalogGroups.value = catalog.groups
          asyncImageEnabled.value = !!catalog.async_image_enabled
          userBalance.value = catalog.user_balance
          const existing = catalog.groups.find(g => String(g.id) === selectedKey.value)
          const chosen = existing || pickInitialCatalogGroup(catalog.groups)
          const nextSelection = chosen ? String(chosen.id) : ''
          if (selectedKey.value === nextSelection) {
            if (chosen) applyModelsList(modelsForCatalogGroup(chosen))
            else { models.value = []; modelId.value = '' }
          } else {
            selectedKey.value = nextSelection
          }
          return
        }
      } catch (studioErr) {
        if ((studioErr as Error)?.name === 'AbortError') return
        // Fall back to legacy API-key mode when /api/v1/studio/catalog is unavailable.
        studioMode.value = false
        catalogGroups.value = []
      }

      const response = await keysAPI.list(1, 100, { status: 'active' }, { signal: keysController.signal })
      if (!stillOwner(owner) || version !== keysVersion) return
      const items = [...(response.items || [])]
      for (let page = 2; page <= Math.min(response.pages || 1, 10); page++) {
        if (!stillOwner(owner) || version !== keysVersion) return
        const next = await keysAPI.list(page, 100, { status: 'active' }, { signal: keysController.signal })
        items.push(...(next.items || []))
      }
      if (!stillOwner(owner) || version !== keysVersion) return
      keys.value = items
      if (selectedKey.value === 'manual') return
      if (!keys.value.some(key => String(key.id) === selectedKey.value)) {
        const preferred = keys.value.find(key => usableSecret(key) && (kind.value !== 'image' || key.group?.allow_image_generation !== false))
        selectedKey.value = preferred ? String(preferred.id) : keys.value[0] ? String(keys.value[0].id) : ''
      } else if (selectedKey.value) void loadCatalog()
    } catch (cause) {
      if ((cause as Error)?.name === 'AbortError' || !stillOwner(owner) || version !== keysVersion) return
      error.value = readableError(cause)
    } finally { if (stillOwner(owner) && version === keysVersion) keysLoading.value = false }
  }
  async function loadCatalog() {
    if (!ownerId.value) return
    const owner = ownerId.value; const version = ++catalogVersion
    const selection = selectedKey.value
    catalogController?.abort(); catalogController = new AbortController()
    models.value = []; modelId.value = ''; error.value = ''
    if (!selection) { credential.value = ''; modelsLoading.value = false; return }

    if (studioMode.value) {
      const group = catalogGroups.value.find(g => String(g.id) === selection)
      if (!group) { modelsLoading.value = false; return }
      applyModelsList(modelsForCatalogGroup(group))
      modelsLoading.value = false
      return
    }

    credential.value = ''; modelsLoading.value = true
    let secret = ''
    try {
      let blockedImage = false
      if (selection === 'manual') {
        secret = manualSecret.value.trim()
        if (!secret) { modelsLoading.value = false; return }
      } else {
        const listed = keys.value.find(item => String(item.id) === selection)
        if (!listed) { modelsLoading.value = false; return }
        let key = listed
        secret = usableSecret(key)
        if (!secret) {
          key = await keysAPI.getById(Number(selection), { signal: catalogController.signal })
          if (!stillOwner(owner) || version !== catalogVersion) return
          secret = usableSecret(key)
        }
        blockedImage = kind.value === 'image' && key.group?.allow_image_generation === false
        if (!secret) throw new Error('这把旧密钥只有脱敏掩码，无法自动调用。请切换新建的可用密钥，或选择手动输入密钥。')
      }
      const listed = await loadMediaModels(secret, kind.value, catalogController.signal)
      if (!stillOwner(owner) || version !== catalogVersion) return
      credential.value = secret
      applyModelsList(listed.map(item => (
        blockedImage && item.operation !== 'describe'
          ? { ...item, disabledReason: '当前分组未开启图片生成权限，请切换分组或在后台开启。' }
          : item
      )))
    } catch (cause) {
      if ((cause as Error)?.name === 'AbortError' || !stillOwner(owner) || version !== catalogVersion) return
      error.value = secret ? readableError(cause).split(secret).join('[密钥已隐藏]') : readableError(cause)
    } finally { if (stillOwner(owner) && version === catalogVersion) modelsLoading.value = false }
  }
  async function inspectLine(selection: string): Promise<MediaModel[]> {
    if (!ownerId.value || !selection) return []
    if (studioMode.value) {
      const group = catalogGroups.value.find(g => String(g.id) === selection)
      return group ? modelsForCatalogGroup(group) : []
    }
    if (selection === 'manual') return []
    const owner = ownerId.value
    inspectionController?.abort()
    const controller = new AbortController(); inspectionController = controller
    try {
      let key = keys.value.find(item => String(item.id) === selection)
      if (!key) throw new Error('这条线路不在当前可用密钥列表中。')
      let secret = usableSecret(key)
      if (!secret) {
        key = await keysAPI.getById(Number(selection), { signal: controller.signal })
        if (!stillOwner(owner) || controller.signal.aborted) return []
        secret = usableSecret(key)
      }
      if (!secret) throw new Error('这把旧密钥只有脱敏掩码，请新建密钥或改用完整密钥。')
      const blockedImage = kind.value === 'image' && key.group?.allow_image_generation === false
      const listed = await loadMediaModels(secret, kind.value, controller.signal)
      if (!stillOwner(owner) || controller.signal.aborted) return []
      return listed.map(item => (
        blockedImage && item.operation !== 'describe'
          ? { ...item, disabledReason: '当前分组未启用图片生成权限，请切换分组或在后台开启。' }
          : item
      ))
    } catch (cause) {
      if ((cause as Error)?.name === 'AbortError' || !stillOwner(owner) || controller.signal.aborted) return []
      throw cause
    }
  }
  function chooseLineModel(selection: string, nextModelId: string, patch?: Partial<typeof form>) {
    if (patch) Object.assign(form, patch)
    if (selection === selectedKey.value) {
      if (models.value.some(item => item.id === nextModelId)) modelId.value = nextModelId
      return
    }
    pendingModel = { key: selection, model: nextModelId }
    selectedKey.value = selection
  }
  function addReferences(files: File[]) {
    try {
      const next = [...references.value.map(item => item.file), ...files]
      validateReferences(next, model.value?.maxReferences || 1)
      references.value = [...references.value, ...files.map(file => ({ file, url: URL.createObjectURL(file) }))]
      error.value = ''
    } catch (cause) { error.value = readableError(cause) }
  }
  function removeReference(index: number) {
    const removed = references.value.splice(index, 1)[0]
    if (removed) URL.revokeObjectURL(removed.url)
  }
  function requestConfirmation() {
    error.value = ''
    try {
      if (!model.value || model.value.disabledReason) throw new Error(model.value?.disabledReason || '请先选择已适配的模型。')
      if (kind.value === 'video') {
        if (!prompt.value.trim()) throw new Error('请输入视频提示词。')
        if (model.value.ratios.length && videoMode.value !== 'extend' && !model.value.ratios.includes(form.aspect_ratio)) throw new Error('不支持的画面比例。')
        if ((videoMode.value === 'edit' || videoMode.value === 'extend') && !safeMediaURL(sourceVideoUrl.value.trim())) {
          throw new Error('请填写有效的源视频链接（https://）或从已完成视频中选择编辑/续写。')
        }
        validateReferences(references.value.map(item => item.file), model.value.maxReferences)
      } else if (mode.value === 'describe') {
        if (model.value.operation !== 'describe') throw new Error('当前线路没有已适配的视觉读图模型。')
        if (references.value.length !== 1) throw new Error('图生文字需要上传 1 张图片。')
        validateReferences(references.value.map(item => item.file), 1)
      } else {
        if (model.value.sizes.length && !model.value.sizes.includes(form.size)) throw new Error('不支持的图片尺寸。')
        if (model.value.ratios.length && !model.value.ratios.includes(form.aspect_ratio)) throw new Error('不支持的画面比例。')
        if (mode.value === 'batch' && batchRows.value.length) {
          if (batchRows.value.some(row => row.references.length > 0 && !row.prompt.trim())) {
            throw new Error('带有参考图的批量行必须填写提示词。')
          }
          const active = batchRows.value.filter(row => row.prompt.trim())
          if (!active.length) throw new Error('请至少填写一条批量提示词。')
          if (active.length > 6) throw new Error('每批最多 6 条任务，请分批提交。')
          for (const row of active) validateReferences(row.references.map(item => item.file), model.value.maxReferences)
        } else {
          if (mode.value === 'batch') batchPrompts(prompt.value)
          else if (!prompt.value.trim()) throw new Error('请输入提示词。')
          if (mode.value === 'edit' && !references.value.length) throw new Error('图像编辑模式需要至少添加一张参考图。')
          validateReferences(references.value.map(item => item.file), model.value.maxReferences)
        }
      }
      if (!hasAuthTarget.value) throw new Error('请先选择可用线路。')
      confirmOpen.value = true
    } catch (cause) { error.value = readableError(cause) }
  }
  async function pollJob(job: MediaJob, secret: string, controller: AbortController, studioGroupId?: number | null) {
    const owner = ownerId.value; const session = sessionVersion
    const current = () => stillOwner(owner) && session === sessionVersion
    try {
      if (job.kind === 'image') {
        const images = await pollAsyncImageGatewayTask(secret, job.serverId, { signal: controller.signal, studioGroupId })
        if (!current()) return
        job.outputs = images.map(image => safeMediaURL(image.url)).filter(Boolean)
        if (!job.outputs.length) throw new Error('任务已完成，但未返回可显示的图片地址。')
        job.status = 'completed'; job.error = ''
        void archiveJobOutputs(job, owner, session, [...job.outputs])
      } else if (/seedance/i.test(job.model)) {
        for (let attempt = 0; attempt < 220; attempt++) {
          const status = await getSeedanceTask(secret, job.serverId, { signal: controller.signal, studioGroupId })
          if (!current()) return
          if (status.progress != null) job.progress = status.progress
          if (status.status === 'succeeded' || status.status === 'done' || status.status === 'completed') {
            const safeUrl = safeMediaURL(status.videoUrl)
            if (!safeUrl) throw new Error('视频已完成，但未返回可播放的视频地址。')
            job.sourceVideoUrl = safeUrl
            job.outputs = [safeUrl]
            job.status = 'completed'; job.progress = 100; job.error = ''
            void archiveJobOutputs(job, owner, session, [safeUrl])
            return
          }
          if (status.status === 'failed' || status.status === 'cancelled' || status.status === 'expired') {
            job.status = 'failed'; job.error = status.errorMessage || '视频生成未成功，请核对使用记录。'; return
          }
          job.status = 'processing'
          await delay(4000, controller.signal)
        }
        job.status = 'paused'; job.error = '查询已自动暂停，可点击继续查询，不会重新扣费。'
      } else {
        for (let attempt = 0; attempt < 180; attempt++) {
          const status = studioGroupId
            ? await getVideoGenerationStatus(secret, job.serverId, controller.signal, { studioGroupId })
            : await getVideoGenerationStatus(secret, job.serverId, controller.signal)
          if (!current()) return
          if (status.progress != null) job.progress = status.progress
          if (status.status === 'done' || status.status === 'completed') {
            const safeRemote = status.videoUrl ? safeMediaURL(status.videoUrl) : ''
            if (safeRemote) {
              job.sourceVideoUrl = safeRemote
              job.outputs = [safeRemote]
            }
            job.status = 'completed'; job.progress = 100; job.error = ''
            if (safeRemote) {
              void archiveJobOutputs(job, owner, session, [safeRemote])
            } else if (studioMode.value) {
              void archiveGrokVideoContent(job, secret, studioGroupId, owner, session)
            }
            return
          }
          if (status.status === 'failed' || status.status === 'expired') {
            job.status = 'failed'; job.error = status.errorMessage || '视频生成未成功，请核对使用记录。'; return
          }
          job.status = 'processing'
          await delay(4000, controller.signal)
        }
        job.status = 'paused'; job.error = '查询已自动暂停（服务端任务未取消），可点击继续查询，不会重新扣费。'
      }
    } catch (cause) {
      if (!current()) return
      if ((cause as Error)?.name === 'AbortError') { job.status = 'paused'; job.error = '查询已暂停（服务端任务未取消），可随时继续查询，不会重新提交。' }
      else if (isAsyncImageTaskError(cause)) { job.status = 'failed'; job.error = readableError(cause) }
      else { job.status = 'paused'; job.error = `${readableError(cause)} 可稍后继续查询，不会重新提交。` }
    } finally { controllers.delete(job.id); if (current()) persist() }
  }
  async function submit() {
    confirmOpen.value = false
    if (!canSubmit.value || !model.value) return
    const owner = ownerId.value; const session = sessionVersion
    const current = () => stillOwner(owner) && session === sessionVersion
    const chosen = model.value
    const group = selectedGroup.value
    const studioGroupId = studioMode.value ? group?.id ?? null : null
    const secret = studioMode.value ? '' : credential.value
    const lineName = studioMode.value ? (group?.name || '创作台线路') : (selectedKeyInfo.value?.name || '手动密钥')
    const currentVideoMode = kind.value === 'video' ? videoMode.value : undefined
    const currentSourceVideo = kind.value === 'video' ? sourceVideoUrl.value.trim() : ''
    const tasks = kind.value === 'image' && mode.value === 'batch' && batchRows.value.length
      ? batchRows.value.filter(row => row.prompt.trim()).map(row => ({
          prompt: row.prompt.trim(), n: Math.min(chosen.maxCount, Math.max(1, Number(row.n) || 1)), files: row.references.map(item => item.file),
        }))
      : kind.value === 'image' && mode.value === 'batch'
        ? batchPrompts(prompt.value).map(value => ({ prompt: value, n: Math.min(chosen.maxCount, Math.max(1, Number(form.n) || 1)), files: references.value.map(item => item.file) }))
        : [{ prompt: mode.value === 'describe' ? '图片转提示词' : prompt.value.trim(), n: Math.min(chosen.maxCount, Math.max(1, Number(form.n) || 1)), files: references.value.map(item => item.file) }]
    if (kind.value === 'image' && mode.value === 'describe' && (chosen.operation !== 'describe' || tasks[0].files.length !== 1)) {
      error.value = '图生文字需要选择读图模型并上传 1 张图片。'; return
    }
    submitting.value = true; error.value = ''
    try {
      for (const task of tasks) {
        if (!current()) break
        const value = task.prompt
        const files = task.files
        const taskParams: Record<string, string | number> = {}
        if (kind.value === 'image' && mode.value !== 'describe') {
          if (chosen.family === 'openai-image' && chosen.resolutions.length) {
            taskParams.size = openAIImage2SizeFor(form.aspect_ratio, form.resolution || '1K')
          } else {
            if (chosen.sizes.length) taskParams.size = form.size
            if (chosen.ratios.length) taskParams.aspect_ratio = form.aspect_ratio
            if (chosen.resolutions.length) taskParams.resolution = form.resolution
          }
          if (chosen.family === 'openai-image') {
            taskParams.quality = form.quality
            if (form.background !== 'auto') taskParams.background = form.background
            taskParams.output_format = form.output_format
          }
          if (chosen.family !== 'gemini-image') taskParams.n = task.n
        } else if (kind.value === 'video') {
          if (chosen.ratios.length && currentVideoMode !== 'extend') taskParams.aspect_ratio = form.aspect_ratio
          if (chosen.resolutions.length) taskParams.resolution = form.resolution
          if (currentVideoMode !== 'edit') taskParams.duration = form.duration
          if (currentVideoMode && currentVideoMode !== 'generate') taskParams.video_mode = currentVideoMode
        }
        const job = reactive<MediaJob>({
          id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`, ownerId: owner, kind: kind.value,
          keyId: keyId.value, keyName: lineName, groupId: studioGroupId || selectedGroupId.value, groupName: lineName,
          model: chosen.id, prompt: value,
          params: taskParams, createdAt: Date.now(), status: 'submitting',
          operation: kind.value === 'image' && mode.value === 'describe' ? 'describe' : kind.value,
          videoMode: currentVideoMode,
          sourceVideoUrl: currentSourceVideo || undefined,
          serverId: '', favorite: false, error: '', outputs: [],
        })
        jobs.value.unshift(job); jobs.value = jobs.value.slice(0, 60); persist()
        const controller = new AbortController(); controllers.set(job.id, controller)
        try {
          if (kind.value === 'image' && mode.value === 'describe') {
            job.status = 'processing'
            const text = await describeImage(secret, chosen, files[0]!, controller.signal, studioGroupId)
            if (!current()) break
            job.outputText = text; job.status = 'completed'; job.error = ''
            controllers.delete(job.id); persist(); continue
          }
          if (chosen.family === 'gemini-image') {
            job.status = 'processing'
            const outputs = await submitGeminiImage(secret, chosen, value, {
              references: files, resolution: form.resolution || chosen.resolutions[0] || '1K',
              ratio: form.aspect_ratio || chosen.ratios[0] || '1:1', signal: controller.signal, studioGroupId,
            })
            if (!current()) break
            job.outputs = outputs; job.status = 'completed'
            job.error = '本次通过同步接口完成，请及时预览和下载，刷新或离开后不会保留图片文件。'
            controllers.delete(job.id); persist()
            void archiveJobOutputs(job, owner, session, [...outputs])
            continue
          }
          if (kind.value === 'image') {
            const useEdit = files.length > 0
            const useSyncDirectly = studioMode.value && !asyncImageEnabled.value
            if (useSyncDirectly) {
              job.status = 'processing'
              const images = await submitImageGatewayRequest(
                secret,
                useEdit ? '/v1/images/edits' : '/v1/images/generations',
                { model: chosen.id, prompt: value, ...taskParams },
                { referenceImages: files, signal: controller.signal, studioGroupId },
              )
              if (!current()) break
              if (controller.signal.aborted) throw new DOMException('Aborted', 'AbortError')
              job.outputs = images.map(image => safeMediaURL(image.url)).filter(Boolean)
              if (!job.outputs.length) throw new Error('同步接口已返回，但没有可显示的图片地址。')
              job.status = 'completed'
              job.error = '本次通过同步接口完成，未生成可恢复的任务编号。请及时预览和下载，刷新或离开后不会保留图片文件。'
              controllers.delete(job.id); persist()
              void archiveJobOutputs(job, owner, session, [...job.outputs])
              continue
            }
            try {
              const submitted = await submitAsyncImageGatewayRequest(
                secret,
                useEdit ? '/v1/images/edits/async' : '/v1/images/generations/async',
                { model: chosen.id, prompt: value, ...taskParams },
                { referenceImages: files, signal: controller.signal, studioGroupId },
              )
              if (!current()) break
              job.serverId = submitted.taskId
            } catch (asyncCause) {
              // Only fall back when the gateway explicitly reports async image tasks disabled (404).
              if (!isAsyncImageGatewayUnavailableError(asyncCause) || !/async image tasks are not enabled/i.test(asyncCause.message)) throw asyncCause
              if (!current() || controller.signal.aborted) throw new DOMException('Aborted', 'AbortError')
              job.status = 'processing'
              const images = await submitImageGatewayRequest(
                secret,
                useEdit ? '/v1/images/edits' : '/v1/images/generations',
                { model: chosen.id, prompt: value, ...taskParams },
                { referenceImages: files, signal: controller.signal, studioGroupId },
              )
              if (!current()) break
              if (controller.signal.aborted) throw new DOMException('Aborted', 'AbortError')
              job.outputs = images.map(image => safeMediaURL(image.url)).filter(Boolean)
              if (!job.outputs.length) throw new Error('同步接口已返回，但没有可显示的图片地址。')
              job.status = 'completed'
              job.error = '本次通过同步接口完成，未生成可恢复的任务编号。请及时预览和下载，刷新或离开后不会保留图片文件。'
              controllers.delete(job.id); persist()
              void archiveJobOutputs(job, owner, session, [...job.outputs])
              continue
            }
          } else if (chosen.family === 'seedance-video') {
            const content: Array<Record<string, unknown>> = [{ type: 'text', text: value }]
            if (files[0]) {
              content.push({ type: 'image_url', image_url: { url: await fileDataURL(files[0], controller.signal) } })
            }
            const created = await createSeedanceTask(secret, {
              model: chosen.id,
              content,
              ratio: form.aspect_ratio,
              resolution: form.resolution,
              duration: form.duration,
            }, { signal: controller.signal, studioGroupId })
            if (!current()) break
            job.serverId = created.taskId
          } else if (currentVideoMode === 'edit') {
            const response = await submitVideoGatewayRequest(secret, '/v1/videos/edits', {
              model: chosen.id,
              prompt: value,
              video: { url: currentSourceVideo },
              ...(form.resolution ? { resolution: form.resolution } : {}),
              ...(form.aspect_ratio ? { aspect_ratio: form.aspect_ratio } : {}),
            }, { signal: controller.signal, idempotencyKey: job.id, studioGroupId })
            if (!current()) break
            job.serverId = response.requestId
          } else if (currentVideoMode === 'extend') {
            const response = await submitVideoGatewayRequest(secret, '/v1/videos/extensions', {
              model: chosen.id,
              prompt: value,
              video: { url: currentSourceVideo },
              duration: form.duration,
              ...(form.resolution ? { resolution: form.resolution } : {}),
            }, { signal: controller.signal, idempotencyKey: job.id, studioGroupId })
            if (!current()) break
            job.serverId = response.requestId
          } else {
            const response = await submitVideoGatewayRequest(secret, '/v1/videos/generations',
              { model: chosen.id, prompt: value, ...taskParams, ...(files[0] ? { image: files[0] } : {}) },
              { signal: controller.signal, idempotencyKey: job.id, studioGroupId })
            if (!current()) break
            job.serverId = response.requestId
          }
          job.status = 'processing'; persist()
          void pollJob(job, secret, controller, studioGroupId)
        } catch (cause) {
          controllers.delete(job.id)
          if (!current()) break
          const msg = secret ? readableError(cause).split(secret).join('[密钥已隐藏]') : readableError(cause)
          job.status = 'uncertain'; job.error = `${msg} 请先核对使用记录；不要反复提交，以免重复计费。`
          persist(); break // Never automatically retry a potentially accepted paid request.
        }
      }
    } finally { if (current()) submitting.value = false }
  }
  function resolveJobAuth(job: MediaJob): { secret: string; studioGroupId: number | null } {
    if (studioMode.value) {
      const gid = job.groupId || selectedGroupId.value
      if (!gid) throw new Error('当前缺少任务所属线路，请重新选择线路后再操作。')
      return { secret: '', studioGroupId: gid }
    }
    if (!credential.value || keyId.value !== job.keyId) {
      throw new Error(`请先选用原密钥“${job.keyName}”并读取模型，再查询或下载这项任务。`)
    }
    return { secret: credential.value, studioGroupId: null }
  }
  async function resumeJob(job: MediaJob) {
    if (controllers.has(job.id) || !job.serverId) return
    try {
      const { secret, studioGroupId } = resolveJobAuth(job)
      const controller = new AbortController(); controllers.set(job.id, controller)
      job.status = 'processing'; job.error = ''; persist()
      await pollJob(job, secret, controller, studioGroupId)
    } catch (cause) { error.value = readableError(cause) }
  }
  function pauseJob(job: MediaJob) { controllers.get(job.id)?.abort() }
  async function openPreview(job: MediaJob) {
    if (previewLoading.value) return
    const owner = ownerId.value; const session = sessionVersion
    const current = () => stillOwner(owner) && session === sessionVersion
    previewLoading.value = job.id; error.value = ''
    try {
      if (job.operation === 'describe' && job.outputText) { preview.value = job; return }
      if (job.retentionExpired && !job.outputs.length) {
        throw new Error(job.error || (job.kind === 'video' ? `临时保存已超过 ${mediaConfig.videoRetentionHours} 小时并自动清理。` : `临时保存已超过 ${mediaConfig.imageRetentionHours} 小时并自动清理。`))
      }
      if (!job.outputs.length && !job.serverId) throw new Error('同步结果未保留在本机历史中，请使用生成后已下载的文件。重新生成会另行计费。')
      if (job.kind === 'image' && !job.outputs.length) await resumeJob(job)
      if (!current()) return
      if (job.kind === 'video' && !job.outputs.length) {
        if (/seedance/i.test(job.model)) {
          await resumeJob(job)
        } else {
          const { secret, studioGroupId } = resolveJobAuth(job)
          const controller = new AbortController(); controllers.set('preview:' + job.id, controller)
          try {
            const url = studioGroupId
              ? await createVideoContentURL(secret, job.serverId, controller.signal, { studioGroupId })
              : await createVideoContentURL(secret, job.serverId, controller.signal)
            if (!current() || controller.signal.aborted) { URL.revokeObjectURL(url); return }
            blobURLs.add(url); job.outputs = [url]
            if (!job.mediaAssets?.length) void archiveJobOutputs(job, owner, session, [url])
          } finally { controllers.delete('preview:' + job.id) }
        }
      }
      if (!job.outputs.length) throw new Error(job.error || '暂未取得可预览的结果，请先查询任务状态。')
      preview.value = job
    } catch (cause) {
      if (current()) error.value = credential.value ? readableError(cause).split(credential.value).join('[密钥已隐藏]') : readableError(cause)
    } finally { if (current()) previewLoading.value = '' }
  }
  function forgetJob(job: MediaJob) {
    if (controllers.has(job.id) || previewLoading.value === job.id) return
    if (preview.value?.id === job.id) preview.value = null
    for (const url of job.outputs) if (blobURLs.delete(url)) URL.revokeObjectURL(url)
    const idsToDelete = new Set<string>([
      ...(job.mediaAssets?.map(a => a.id) || []),
      ...(job.assetIds || []),
    ])
    for (const id of idsToDelete) {
      void deleteStudioMedia(id).catch(() => {})
    }
    jobs.value = jobs.value.filter(item => item.id !== job.id); persist()
  }
  function reuseJob(job: MediaJob) {
    prompt.value = job.operation === 'describe' ? job.outputText || '' : job.prompt; expanded.value = true
    mode.value = 'generate'; videoMode.value = 'generate'; clearReferences()
    if (models.value.some(item => item.id === job.model)) modelId.value = job.model
    Object.assign(form, job.params)
    error.value = '已复用提示词和可用参数。原参考图不会保存在浏览器中，如需图像编辑请重新添加；不会自动提交。'
  }
  function startVideoFollowUp(job: MediaJob, nextMode: 'edit' | 'extend') {
    if (!job.sourceVideoUrl) { error.value = '这条视频记录没有可用的源视频地址，无法直接编辑或续写。'; return }
    videoMode.value = nextMode
    sourceVideoUrl.value = job.sourceVideoUrl
    expanded.value = true
    error.value = ''
  }
  watch(ownerId, () => {
    abortAll(); pendingModel = undefined; catalogVersion++; keysVersion++; sessionVersion++; keysLoading.value = false; modelsLoading.value = false; previewLoading.value = ''; credential.value = ''; manualSecret.value = ''; selectedKey.value = ''
    studioMode.value = false; catalogGroups.value = []; models.value = []; keys.value = []; jobs.value = loadHistory(ownerId.value)
    clearReferences(true); clearBatchRows(); prompt.value = ''; sourceVideoUrl.value = ''; videoMode.value = 'generate'; error.value = ''; submitting.value = false; confirmOpen.value = false
    if (ownerId.value) void loadKeys()
  }, { immediate: true })
  watch([selectedKey, kind], () => {
    if (pendingModel?.key !== selectedKey.value) pendingModel = undefined
    catalogVersion++; catalogController?.abort(); modelsLoading.value = false
    models.value = []; credential.value = ''; modelId.value = ''; manualSecret.value = ''
    confirmOpen.value = false
    if (selectedKey.value !== 'manual') void loadCatalog()
  })
  watch(manualSecret, () => {
    if (selectedKey.value === 'manual') {
      catalogVersion++; catalogController?.abort(); models.value = []; credential.value = ''; modelsLoading.value = false
    }
  })
  watch(mode, value => {
    confirmOpen.value = false
    const available = models.value.filter(item => value === 'describe' ? item.operation === 'describe' : item.operation !== 'describe')
    if (!available.some(item => item.id === modelId.value)) modelId.value = available[0]?.id || ''
  })
  watch(model, value => {
    if (!value) return
    if (!value.resolutions.includes(form.resolution)) form.resolution = value.resolutions[0] || ''
    if (!value.ratios.includes(form.aspect_ratio)) form.aspect_ratio = value.ratios[0] || '1:1'
    if (!value.sizes.includes(form.size)) form.size = value.sizes[0] || '1024x1024'
    if (value.family !== 'openai-image' && form.background !== 'auto') form.background = 'auto'
    if (kind.value === 'video') {
      const minD = value.minDuration ?? 1
      const maxD = value.maxDuration ?? 15
      const defD = value.defaultDuration ?? 6
      if (!Number.isInteger(form.duration) || form.duration < minD || form.duration > maxD) form.duration = defD
      if (videoMode.value === 'edit' && !value.supportsEdit) videoMode.value = 'generate'
      if (videoMode.value === 'extend' && !value.supportsExtend) videoMode.value = 'generate'
    }
    form.n = Math.min(value.maxCount, Math.max(1, form.n))
    if (value.operation !== 'describe') batchRows.value.forEach(row => {
      row.n = Math.min(value.maxCount, Math.max(1, row.n))
      while (row.references.length > value.maxReferences) removeBatchReference(row.id, row.references.length - 1)
    })
    while (references.value.length > value.maxReferences) removeReference(references.value.length - 1)
  })
  watch(mode, value => { if (kind.value === 'image' && value === 'generate') clearReferences() })
  onScopeDispose(() => {
    for (const job of jobs.value) {
      if (job.status === 'processing') job.status = job.serverId ? 'paused' : 'uncertain'
      if (job.status === 'submitting') job.status = 'uncertain'
    }
    persist(); disposed = true; abortAll(); clearReferences(true); clearBatchRows(); credential.value = ''; manualSecret.value = ''
  })
  watch(kind, () => {
    if (ownerId.value) void syncServerMedia()
  })
  return {
    ownerId, studioMode, catalogGroups, asyncImageEnabled, userBalance, mediaConfig, extendingAssetId,
    keys, selectedKey, selectedKeyInfo, selectedGroup, selectedGroupId, manualSecret, models, modelId, model,
    keysLoading, modelsLoading, error, storageWarning, expanded, submitting, confirmOpen,
    mode, videoMode, sourceVideoUrl, prompt, form,
    batchRows, addBatchRow, removeBatchRow, addBatchReferences, removeBatchReference,
    references, jobs, search, filter, favoritesOnly, visibleJobs, activeCount, canSubmit, basePrice,
    preview, previewLoading, loadKeys, loadCatalog, syncServerMedia, extendRetention, inspectLine, chooseLineModel, addReferences, removeReference,
    requestConfirmation, submit, resumeJob, pauseJob, openPreview, reuseJob, startVideoFollowUp, forgetJob, persist,
    isPolling: (job: MediaJob) => controllers.has(job.id),
    toggleFavorite: (job: MediaJob) => { job.favorite = !job.favorite; persist() },
  }
}

function delay(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve, reject) => {
    const cleanup = () => signal.removeEventListener('abort', abort)
    const timer = setTimeout(() => { cleanup(); resolve() }, ms)
    const abort = () => { clearTimeout(timer); cleanup(); reject(new DOMException('Aborted', 'AbortError')) }
    if (signal.aborted) abort()
    else signal.addEventListener('abort', abort, { once: true })
  })
}
