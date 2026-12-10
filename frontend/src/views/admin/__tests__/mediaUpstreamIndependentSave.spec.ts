vi.mock('vue-router', () => ({ useRoute: () => ({ query: {} }) }))
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import View from '../VideoUpstreamView.vue'
import ImageUpstreamPanel from '../ImageUpstreamPanel.vue'
import { imageUpstreamAPI, type ImageAdminState } from '@/api/admin/imageUpstream'
import { videoUpstreamAPI } from '@/api/admin/videoUpstream'

vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/api/admin/groups', () => ({ default: {}, list: vi.fn().mockResolvedValue({ items: [] }) }))
vi.mock('@/api/admin/videoUpstream', () => ({
  videoUpstreamAPI: {
    get: vi.fn().mockResolvedValue({ settings: { markup: {}, interval_seconds: 60 }, catalog: { models: {}, changes: [] } }),
    save: vi.fn().mockResolvedValue({}),
    sync: vi.fn(),
    import: vi.fn(),
  },
}))
vi.mock('@/api/admin/imageUpstream', () => ({
  imageUpstreamAPI: {
    get: vi.fn().mockResolvedValue({
      settings: { auto_sync: false, auto_import_account_models: false, markup: 0, follow_increase: true, follow_decrease: false, interval_seconds: 60 },
      catalog: { version: '1', last_attempt: '', last_success: '', last_error: '', models: {} },
      groups: [],
    }),
    save: vi.fn().mockResolvedValue({}),
    sync: vi.fn().mockResolvedValue({}),
    price: vi.fn().mockResolvedValue({}),
    saveGroupPrices: vi.fn().mockResolvedValue({}),
  },
}))

const sampleImageState = (): ImageAdminState => ({
  settings: {
    auto_sync: false,
    auto_import_account_models: true,
    markup: 0.01,
    follow_increase: true,
    follow_decrease: false,
    interval_seconds: 3600,
  },
  catalog: {
    version: '1',
    last_attempt: '2026-11-27T10:00:00Z',
    last_success: '2026-11-27T10:00:00Z',
    last_error: '',
    models: {
      'gpt-image-1': { model: 'gpt-image-1', unit_price: 0.015, billing_mode: 'per_request', description: 'OpenAI 生图' },
    },
  },
  groups: [
    {
      id: 10,
      name: 'Kityy线路①',
      description: '主力高速图片分组',
      platform: 'openai',
      allow_image_generation: true,
      rate_multiplier: 1.2,
      image_rate_independent: true,
      image_rate_multiplier: 1,
      image_count_billing: true,
      image_price_1k: 0.05,
      image_price_2k: 0.1,
      image_price_4k: 0.2,
      pricing: [
        {
          models: ['gpt-image-1'],
          image: {
            provider: 'openai',
            upstream_model: 'gpt-image-1',
            auto_price: false,
            cost: 0.015,
            applied_markup: 0.01,
            applied_prices: { '1k': 0.02, '2k': 0.04, '4k': 0.08 },
          },
        },
        {
          models: ['gpt-image-2'],
          image: {
            provider: 'openai',
            upstream_model: 'gpt-image-2',
            auto_price: false,
            cost: 0,
            applied_markup: 0.01,
            applied_prices: { '1k': 0.05, '2k': 0.1, '4k': 0.2 },
          },
        },
      ],
      prices: {
        'gpt-image-1': { '1k': 0.02, '2k': 0.04, '4k': 0.08 },
        'gpt-image-2': { '1k': 0.05, '2k': 0.1, '4k': 0.2 },
      },
      manual_prices: {
        'gpt-image-1': { '1k': 0.02, '2k': 0.04, '4k': 0.08 },
      },
    },
    {
      id: 20,
      name: 'Gemini 生图分组',
      platform: 'gemini',
      allow_image_generation: true,
      rate_multiplier: 1,
      pricing: [
        {
          models: ['nano-banana-pro'],
          image: {
            provider: 'gemini',
            upstream_model: 'nano-banana-pro',
            auto_price: false,
            cost: 0,
            applied_markup: 0.01,
            applied_prices: { '1k': 0.03, '2k': 0.06, '4k': 0.12 },
          },
        },
      ],
      prices: {
        'nano-banana-pro': { '1k': 0.03, '2k': 0.06, '4k': 0.12 },
      },
      manual_prices: {},
    },
  ],
})

describe('media upstream independent settings', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(imageUpstreamAPI.get).mockResolvedValue({
      settings: { auto_sync: false, auto_import_account_models: false, markup: 0, follow_increase: true, follow_decrease: false, interval_seconds: 60 },
      catalog: { version: '1', last_attempt: '', last_success: '', last_error: '', models: {} },
      groups: [],
    })
  })

  it('saves image settings without sending video settings', async () => {
    const view = mount(View, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
    await flushPromises()
    await view.findAll('[role="tab"]')[1]!.trigger('click')
    const panel = view.get('[data-testid="image-upstream-panel"]')
    await panel.get('[aria-label="图片每次加价"]').setValue('0.17')
    await panel.get('form').trigger('submit')
    await flushPromises()
    expect(imageUpstreamAPI.save).toHaveBeenCalledWith(expect.objectContaining({ markup: 0.17 }))
    expect(videoUpstreamAPI.save).not.toHaveBeenCalled()
  })

  it('read-only price lookup never applies customer prices', async () => {
    const view = mount(View, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
    await flushPromises()
    const button = view.findAll('button').find(x => x.text() === '只读取上游价格')!
    await button.trigger('click')
    await flushPromises()
    expect(imageUpstreamAPI.sync).toHaveBeenCalledWith(false)
    expect(imageUpstreamAPI.save).not.toHaveBeenCalled()
    expect(videoUpstreamAPI.sync).not.toHaveBeenCalled()
  })

  it('selects image group and saves individual 1K / 2K / 4K prices per model card', async () => {
    vi.mocked(imageUpstreamAPI.get).mockResolvedValue(sampleImageState())
    const wrapper = mount(ImageUpstreamPanel)
    await flushPromises()

    // First group auto-selected, showing only its 2 models
    let cards = wrapper.findAll('[data-testid="image-model-card"]')
    expect(cards).toHaveLength(2)
    expect(cards.map(c => c.attributes('data-model'))).toEqual(['gpt-image-1', 'gpt-image-2'])

    // Pre-filled values for gpt-image-1
    expect((wrapper.get('[aria-label="gpt-image-1 1K 价格"]').element as HTMLInputElement).value).toBe('0.02')
    expect((wrapper.get('[aria-label="gpt-image-1 2K 价格"]').element as HTMLInputElement).value).toBe('0.04')
    expect((wrapper.get('[aria-label="gpt-image-1 4K 价格"]').element as HTMLInputElement).value).toBe('0.08')

    // Switch to second group
    await wrapper.get('[data-testid="image-group-pill-20"]').trigger('click')
    cards = wrapper.findAll('[data-testid="image-model-card"]')
    expect(cards).toHaveLength(1)
    expect(cards[0]!.attributes('data-model')).toBe('nano-banana-pro')

    // Edit 1K / 2K / 4K on nano-banana-pro and save this single card
    await wrapper.get('[aria-label="nano-banana-pro 1K 价格"]').setValue('0.025')
    await wrapper.get('[aria-label="nano-banana-pro 2K 价格"]').setValue('0.055')
    await wrapper.get('[aria-label="nano-banana-pro 4K 价格"]').setValue('0.11')
    const saveCardBtn = cards[0]!.findAll('button').find(b => b.text() === '保存此模型')!
    await saveCardBtn.trigger('click')
    await flushPromises()

    expect(imageUpstreamAPI.price).toHaveBeenCalledWith(20, 'nano-banana-pro', null, {
      tiers: { '1k': 0.025, '2k': 0.055, '4k': 0.11 },
      flat_independent: true,
    })
  })

  it('supports uniform fill, batch saving dirty cards, and clearing manual override', async () => {
    vi.mocked(imageUpstreamAPI.get).mockResolvedValue(sampleImageState())
    const wrapper = mount(ImageUpstreamPanel)
    await flushPromises()

    const cards = wrapper.findAll('[data-testid="image-model-card"]')
    const card1 = cards[0]!
    const card2 = cards[1]!

    // Uniform fill on gpt-image-1: change 1K to 0.03 and click 同价填充
    await wrapper.get('[aria-label="gpt-image-1 1K 价格"]').setValue('0.03')
    await card1.findAll('button').find(b => b.text() === '同价填充')!.trigger('click')
    expect((wrapper.get('[aria-label="gpt-image-1 2K 价格"]').element as HTMLInputElement).value).toBe('0.03')
    expect((wrapper.get('[aria-label="gpt-image-1 4K 价格"]').element as HTMLInputElement).value).toBe('0.03')

    // Edit gpt-image-2 distinct tiers
    await wrapper.get('[aria-label="gpt-image-2 1K 价格"]').setValue('0.04')
    await wrapper.get('[aria-label="gpt-image-2 2K 价格"]').setValue('0.09')
    await wrapper.get('[aria-label="gpt-image-2 4K 价格"]').setValue('0.18')

    // Batch save button shows count 2 and calls saveGroupPrices
    const batchBtn = wrapper.get('[data-testid="save-group-dirty-btn"]')
    expect(batchBtn.text()).toContain('2')
    await batchBtn.trigger('click')
    await flushPromises()

    expect(imageUpstreamAPI.saveGroupPrices).toHaveBeenCalledWith(
      10,
      [
        { model: 'gpt-image-1', tiers: { '1k': 0.03, '2k': 0.03, '4k': 0.03 } },
        { model: 'gpt-image-2', tiers: { '1k': 0.04, '2k': 0.09, '4k': 0.18 } },
      ],
      { flat_independent: true },
    )

    // Restore default on gpt-image-1 (which has manual override)
    const resetBtn = wrapper.findAll('[data-testid="image-model-card"]')[0]!
      .findAll('button')
      .find(b => b.text() === '恢复默认')!
    await resetBtn.trigger('click')
    await flushPromises()

    expect(imageUpstreamAPI.price).toHaveBeenCalledWith(10, 'gpt-image-1', null, { clear: true })
  })

  it('preserves unsaved edits on other cards when saving one card, handles $0 uniform fill, and rejects negative prices', async () => {
    vi.mocked(imageUpstreamAPI.get).mockResolvedValue(sampleImageState())
    const wrapper = mount(ImageUpstreamPanel)
    await flushPromises()

    // Edit both cards in the selected group
    await wrapper.get('[aria-label="gpt-image-1 1K 价格"]').setValue('0.03')
    await wrapper.get('[aria-label="gpt-image-2 4K 价格"]').setValue('0.33')

    // Save only card 1
    const card1 = wrapper.findAll('[data-testid="image-model-card"]')[0]!
    await card1.findAll('button').find(b => b.text() === '保存此模型')!.trigger('click')
    await flushPromises()

    // Card 2's unsaved 4K edit must remain intact
    expect((wrapper.get('[aria-label="gpt-image-2 4K 价格"]').element as HTMLInputElement).value).toBe('0.33')
    expect(wrapper.get('[data-testid="save-group-dirty-btn"]').text()).toContain('1')

    // Zero price ($0) enables uniform fill
    await wrapper.get('[aria-label="gpt-image-1 1K 价格"]').setValue('0')
    await wrapper.get('[aria-label="gpt-image-1 2K 价格"]').setValue('')
    await wrapper.get('[aria-label="gpt-image-1 4K 价格"]').setValue('')
    const uniformBtn = wrapper.findAll('[data-testid="image-model-card"]')[0]!
      .findAll('button')
      .find(b => b.text() === '同价填充')!
    expect(uniformBtn.attributes('disabled')).toBeUndefined()
    await uniformBtn.trigger('click')
    expect((wrapper.get('[aria-label="gpt-image-1 2K 价格"]').element as HTMLInputElement).value).toBe('0')
    expect((wrapper.get('[aria-label="gpt-image-1 4K 价格"]').element as HTMLInputElement).value).toBe('0')

    // Negative price rejected client-side without calling API
    vi.mocked(imageUpstreamAPI.price).mockClear()
    await wrapper.get('[aria-label="gpt-image-1 1K 价格"]').setValue('-0.01')
    await wrapper.findAll('[data-testid="image-model-card"]')[0]!
      .findAll('button')
      .find(b => b.text() === '保存此模型')!
      .trigger('click')
    await flushPromises()
    expect(imageUpstreamAPI.price).not.toHaveBeenCalled()
    expect(wrapper.get('[role="alert"]').text()).toContain('非负数字')
  })
})
