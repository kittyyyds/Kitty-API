import { reactive } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { ref } from 'vue'
import VideoStudioView from '@/views/user/VideoStudioView.vue'

const fake: any = {}
vi.mock('@/features/media-workbench/useMediaWorkbench', () => ({ useMediaWorkbench: () => fake }))
vi.mock('@/api/modelPlaza', () => ({ getModelPlaza: vi.fn().mockResolvedValue({ groups: [] }) }))

const stubs = {
  AppLayout: { template: '<div><slot /></div>' },
  Icon: { props: ['name'], template: '<i :data-icon="name" />' },
  Select: { props: ['modelValue', 'options'], template: '<select :value="modelValue" />' },
  BaseDialog: { props: ['show', 'title'], template: '<div v-if="show" class="stub-dialog"><h3>{{ title }}</h3><slot /><slot name="footer" /></div>' },
  'router-link': { props: ['to'], template: '<a :href="to"><slot /></a>' },
}

describe('VideoStudioView', () => {
  let wrapper: ReturnType<typeof mount> | undefined
  beforeEach(() => {
    setActivePinia(createPinia())
    const catalogGroups = ref([
      {
        id: 21,
        name: 'Grok 视频专线',
        description: '',
        platform: 'grok',
        subscription_type: 'standard',
        is_exclusive: false,
        allow_image_generation: true,
        rate_multiplier: 1,
        image_rate_independent: false,
        image_rate_multiplier: 1,
        video_rate_independent: true,
        video_rate_multiplier: 1,
        video_price_480p: 0.03,
        video_price_720p: 0.05,
        video_price_1080p: 0.08,
        models: ['grok-imagine-video-1.5'],
      },
      {
        id: 22,
        name: 'Seedance 视频专线',
        description: '',
        platform: 'openai',
        subscription_type: 'standard',
        is_exclusive: false,
        allow_image_generation: true,
        rate_multiplier: 1,
        image_rate_independent: false,
        image_rate_multiplier: 1,
        video_rate_independent: true,
        video_rate_multiplier: 1,
        video_price_720p: 0.06,
        models: ['doubao-seedance-1-0-pro-250528'],
      },
    ])
    const grokModel = {
      id: 'grok-imagine-video-1.5',
      family: 'grok-video',
      ratios: ['16:9', '9:16', '1:1', '4:3', '3:4', '3:2', '2:3'],
      resolutions: ['480p', '720p', '1080p'],
      sizes: [],
      maxReferences: 1,
      maxCount: 1,
      minDuration: 1,
      maxDuration: 15,
      defaultDuration: 6,
      supportsEdit: true,
      supportsExtend: true,
    }
    Object.assign(fake, {
      ownerId: ref(7),
      studioMode: ref(true),
      catalogGroups,
      userBalance: ref(12.5),
      extendingAssetId: ref(''),
      mediaConfig: reactive({ imageRetentionHours: 2, imageExtendPricePerDay: 0.01, videoRetentionHours: 12, videoExtendPricePerDay: 0.1 }),
      keys: ref([]),
      selectedKey: ref('21'),
      selectedKeyInfo: ref(undefined),
      models: ref([grokModel]),
      modelId: ref('grok-imagine-video-1.5'),
      model: ref(grokModel),
      keysLoading: ref(false),
      modelsLoading: ref(false),
      error: ref(''),
      storageWarning: ref(false),
      expanded: ref(true),
      submitting: ref(false),
      confirmOpen: ref(false),
      videoMode: ref('generate'),
      sourceVideoUrl: ref(''),
      prompt: ref('一只纸船在晨光湖面漂流'),
      form: reactive({ n: 1, size: '1024x1024', quality: 'auto', background: 'auto', resolution: '720p', aspect_ratio: '16:9', duration: 6, output_format: 'png' }),
      references: ref([]),
      jobs: ref([]),
      search: ref(''),
      filter: ref('all'),
      favoritesOnly: ref(false),
      visibleJobs: ref([]),
      activeCount: ref(0),
      canSubmit: ref(true),
      preview: ref(null),
      previewLoading: ref(''),
      loadKeys: vi.fn(),
      syncServerMedia: vi.fn(),
      extendRetention: vi.fn(),
      inspectLine: vi.fn().mockResolvedValue([
        {
          id: 'doubao-seedance-1-0-pro-250528',
          family: 'seedance-video',
          ratios: ['16:9', '9:16', '1:1', '4:3', '3:4', '21:9'],
          resolutions: ['480p', '720p', '1080p'],
          sizes: [],
          maxReferences: 1,
          maxCount: 1,
          minDuration: 4,
          maxDuration: 12,
          defaultDuration: 5,
          supportsEdit: false,
          supportsExtend: false,
        },
      ]),
      chooseLineModel: vi.fn(),
      addReferences: vi.fn(),
      removeReference: vi.fn(),
      requestConfirmation: vi.fn(() => { fake.confirmOpen.value = true }),
      submit: vi.fn(),
      resumeJob: vi.fn(),
      pauseJob: vi.fn(),
      openPreview: vi.fn(),
      reuseJob: vi.fn(),
      startVideoFollowUp: vi.fn(),
      forgetJob: vi.fn(),
      isPolling: vi.fn(() => false),
      toggleFavorite: vi.fn(),
    })
  })
  afterEach(() => wrapper?.unmount())

  it('renders keyless V2 video composer with duration slider, live estimate, and video edit/extend tabs', async () => {
    wrapper = mount(VideoStudioView, { global: { stubs: { ...stubs, Teleport: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('视频创作')
    expect(wrapper.text()).toContain('生成视频')
    expect(wrapper.text()).toContain('视频编辑')
    expect(wrapper.text()).toContain('视频续写')
    expect(wrapper.text()).toContain('$0.05/秒')
    expect(wrapper.text()).toContain('本条约 $0.3')
    expect(wrapper.find('input[type="range"]').exists()).toBe(true)

    await wrapper.get('button[aria-label="选择线路与视频模型"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Grok 视频专线')
    expect(wrapper.text()).toContain('Seedance 视频专线')
    expect(wrapper.text()).toContain('$0.03 / 秒起')
    expect(wrapper.text()).toContain('$0.06 / 秒起')

    await wrapper.get('button[aria-label="选择画面比例"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('.is-ratio-grid button').length).toBe(7)
  })

  it('shows 12h retention badge on video cards and extends by 1 day for $0.10 after confirmation', async () => {
    const initialExpiry = new Date(Date.now() + 11 * 3600 * 1000).toISOString()
    const extendedExpiry = new Date(Date.now() + 35 * 3600 * 1000).toISOString()
    const asset = {
      id: 'vid-asset-9',
      job_id: 'vjob-1',
      kind: 'video' as const,
      model: 'grok-imagine-video-1.5',
      prompt: '纸船在晨光湖面漂流',
      group_id: 21,
      group_name: 'Grok 视频专线',
      params: { duration: 6, resolution: '720p', aspect_ratio: '16:9' },
      mime_type: 'video/mp4',
      size_bytes: 204800,
      url: 'https://assets.example/signed/vid-9.mp4',
      created_at: new Date().toISOString(),
      expires_at: initialExpiry,
      remaining_seconds: 39600,
      extended_days: 0,
      extension_spent: 0,
      extend_price_per_day: 0.1,
      default_retention_hours: 12,
    }
    const videoJob: any = reactive({
      id: 'vjob-1',
      ownerId: 7,
      kind: 'video',
      keyId: null,
      keyName: 'Grok 视频专线',
      groupId: 21,
      groupName: 'Grok 视频专线',
      model: 'grok-imagine-video-1.5',
      prompt: '纸船在晨光湖面漂流',
      params: { duration: 6, resolution: '720p', aspect_ratio: '16:9' },
      createdAt: Date.now(),
      status: 'completed',
      operation: 'video',
      serverId: '',
      favorite: false,
      error: '',
      outputs: ['https://assets.example/signed/vid-9.mp4'],
      mediaAssets: [asset],
      assetIds: ['vid-asset-9'],
      expiresAt: initialExpiry,
      extendedDays: 0,
      retentionExpired: false,
    })
    fake.jobs.value = [videoJob]
    fake.visibleJobs.value = [videoJob]
    fake.extendRetention.mockImplementation(async (job: any) => {
      job.expiresAt = extendedExpiry
      job.extendedDays = 1
      job.mediaAssets = [{ ...asset, expires_at: extendedExpiry, extended_days: 1 }]
      fake.userBalance.value = 12.4
      return { asset: job.mediaAssets[0], charged: 0.1, days: 1, new_balance: 12.4 }
    })

    wrapper = mount(VideoStudioView, { global: { stubs: { ...stubs, Teleport: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('暂存 12h')
    expect(wrapper.find('.is-retention-badge').text()).toContain('暂存剩余')
    const extendBtn = wrapper.findAll('button').find(b => b.text().includes('续期 +1天 ($0.10)'))!
    expect(extendBtn).toBeDefined()
    await extendBtn.trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('续期保存视频 (+1天)')
    expect(wrapper.text()).toContain('$0.10')
    expect(wrapper.text()).toContain('$12.50')

    const confirmBtn = wrapper.findAll('button').find(b => b.text().includes('确认续期并扣费'))!
    await confirmBtn.trigger('click')
    await flushPromises()
    expect(fake.extendRetention).toHaveBeenCalledWith(videoJob, 'vid-asset-9', 1)
    expect(wrapper.find('.is-retention-badge').text()).toContain('已续期 · 剩余 1天')
  })
})
