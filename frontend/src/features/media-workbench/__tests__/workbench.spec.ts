import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { batchPrompts, loadMediaModels, normalizeModels, readableError, safeMediaURL, usableSecret, validateReferences } from '../workbench'
import { openAIImage2SizeFor, studioLinesFromCatalog } from '../imageStudio'
import { loadHistory, saveHistory } from '../history'
import type { MediaJob } from '../workbench'
const fixture = (overrides: Partial<MediaJob> = {}): MediaJob => ({ id: 'local-1', ownerId: 17, kind: 'image', keyId: 7, keyName: '创作线路', model: 'gpt-image-1', prompt: 'a cat', params: { n: 1, size: '1024x1024' }, createdAt: 1795700000000, status: 'completed', serverId: 'task-1', favorite: true, error: 'not persisted', outputs: ['https://assets.example/image?signature=private'], ...overrides })
beforeEach(() => localStorage.clear())
afterEach(() => vi.unstubAllGlobals())
describe('real model directory and supported adapters', () => {
  const directory = ['gpt-image-1','gpt-image-1.5','grok-imagine-image','grok-imagine-image-2.0','grok-imagine-image-quality','grok-imagine-video','grok-imagine-video-1.5','MiniMax-Hailuo','gemini-image','gpt-5'].map(id => ({ id }))
  it('offers only image families implemented by this gateway, without fabricated models', () => {
    expect(normalizeModels(directory, 'image').filter(x => x.operation !== 'describe').map(x => x.id)).toEqual(directory.slice(0, 5).map(x => x.id))
    expect(normalizeModels([], 'image')).toEqual([])
    expect(normalizeModels(directory, 'image').find(x => x.id === 'gpt-5')?.operation).toBe('describe')
  })
  it('keeps image/video separate and respects explicit unsupported capability', () => {
    expect(normalizeModels([...directory, { id: 'grok-imagine-video', capabilities: { supported: false } }], 'video')).toHaveLength(2)
    expect(normalizeModels([{ id: 'gpt-image-1', capabilities: { supported: false } }, null, { id: 4 }], 'image')).toEqual([])
    expect(normalizeModels([{ id:'grok-imagine-video-1.5' }], 'video')[0]?.resolutions).toContain('1080p')
  })
  it('exposes 1K/2K/4K tiers and ratio-based sizes for gpt-image-2+ while keeping gpt-image-1 native sizes', () => {
    const models = normalizeModels(['gpt-image-1', 'gpt-image-2', 'gpt-image-2.5-sunburst'], 'image')
    expect(models.find(m => m.id === 'gpt-image-1')?.sizes).toEqual(['1024x1024', '1536x1024', '1024x1536'])
    expect(models.find(m => m.id === 'gpt-image-1')?.resolutions).toEqual([])
    expect(models.find(m => m.id === 'gpt-image-2')?.resolutions).toEqual(['1K', '2K', '4K'])
    expect(models.find(m => m.id === 'gpt-image-2')?.ratios).toHaveLength(8)
    expect(models.find(m => m.id === 'gpt-image-2.5-sunburst')?.resolutions).toEqual(['1K', '2K', '4K'])
    expect(openAIImage2SizeFor('1:1', '1K')).toBe('1024x1024')
    expect(openAIImage2SizeFor('16:9', '2K')).toBe('2048x1152')
    expect(openAIImage2SizeFor('16:9', '4K')).toBe('3840x2160')
  })
  it('hides groups with image generation disabled while keeping vision groups in describe mode', () => {
    const groups = [
      { id: 1, name: 'Claude', description: '', platform: 'anthropic', subscription_type: 'standard', is_exclusive: false, allow_image_generation: false, rate_multiplier: 1, image_rate_independent: false, image_rate_multiplier: 1, video_rate_independent: false, video_rate_multiplier: 1, models: ['claude-sonnet-5'] },
      { id: 4, name: 'Gemini', description: '', platform: 'gemini', subscription_type: 'standard', is_exclusive: false, allow_image_generation: false, rate_multiplier: 1, image_rate_independent: false, image_rate_multiplier: 1, video_rate_independent: false, video_rate_multiplier: 1, models: ['gemini-3-pro-image', 'gemini-2.5-flash'] },
      { id: 3, name: 'OpenAI Image', description: '', platform: 'openai', subscription_type: 'standard', is_exclusive: false, studio_only: true, allow_image_generation: true, rate_multiplier: 0.8, image_rate_independent: false, image_rate_multiplier: 1, video_rate_independent: false, video_rate_multiplier: 1, models: ['gpt-image-2'] },
    ]
    expect(studioLinesFromCatalog(groups, 'image').map(l => l.groupId)).toEqual([3])
    expect(studioLinesFromCatalog(groups, 'image', true).map(l => l.groupId)).toEqual([4])
  })
  it('reads authenticated catalog without cookies/redirects and never calls a creation endpoint', async () => {
    const fetcher = vi.fn().mockResolvedValue(new Response(JSON.stringify({ data: directory }), { status: 200 }))
    vi.stubGlobal('fetch', fetcher)
    expect(await loadMediaModels('secret-for-test', 'video')).toHaveLength(2)
    expect(fetcher).toHaveBeenCalledTimes(1)
    expect(fetcher.mock.calls[0]?.[0]).toMatch(/\/v1\/models$/)
    expect(fetcher.mock.calls[0]?.[1]).toMatchObject({ credentials: 'omit', redirect: 'error', headers: { Authorization: 'Bearer secret-for-test' } })
  })
  it('does not invent available models after unauthorized or malformed responses', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValueOnce(new Response('{"error":{"message":"无权限"}}', { status: 403 })).mockResolvedValueOnce(new Response('<html>', { status: 200 })))
    await expect(loadMediaModels('test','image')).rejects.toThrow('无权限')
    await expect(loadMediaModels('test','image')).rejects.toThrow('无效内容')
  })
})
describe('input and result safety', () => {
  it('never treats a masked key or an unavailable key as usable', () => {
    expect(usableSecret({ secret_available:true, key:'sk-real-for-unit-test' })).toBe('sk-real-for-unit-test')
    for (const key of ['sk-****','sk-…-masked','sk-...-masked','sk- contains spaces']) expect(usableSecret({ secret_available:true,key })).toBe('')
    expect(usableSecret({ key:'sk-real-for-unit-test' })).toBe('')
  })
  it('allows raster data, same-origin blobs and HTTPS; rejects unsafe or credential-bearing URLs', () => {
    const origin='https://test.kittyapi.xyz'
    for (const url of ['https://assets.example/a.png','data:image/png;base64,YQ==',`blob:${origin}/id`]) expect(safeMediaURL(url,origin)).toBe(url)
    for (const url of ['javascript:alert(1)','data:image/svg+xml;base64,YQ==','data:text/html;base64,YQ==','https://name:secret@assets.example/a.png','//assets.example/a.png','blob:https://elsewhere.example/id','http://assets.example/a.png']) expect(safeMediaURL(url,origin)).toBe('')
  })
  it('caps batches at six non-empty prompts and validates reference type/size/count', () => {
    expect(batchPrompts(' cat \n\n dog ')).toEqual(['cat','dog'])
    expect(() => batchPrompts('')).toThrow()
    expect(() => batchPrompts(Array(7).fill('cat').join('\n'))).toThrow('6')
    const good=new File(['x'],'reference.png',{ type:'image/png' })
    expect(() => validateReferences([good],1)).not.toThrow()
    expect(() => validateReferences([good,good],1)).toThrow()
    expect(() => validateReferences([new File(['x'],'payload.svg',{type:'image/svg+xml'})],1)).toThrow()
    expect(() => validateReferences([new File([],'empty.png',{type:'image/png'})],1)).toThrow()
    expect(() => validateReferences([{type:'image/png',size:21*1024*1024} as File],1)).toThrow()
    expect(readableError(new Error('Bearer sk-1234567890123456'))).not.toContain('sk-123')
  })
})
describe('account-isolated, metadata-only local history', () => {
  it('serializes only allowlisted metadata, never credentials, files or output URLs', () => {
    const job=fixture({ params:{n:1,apiKey:'never-save-key',reference:'data:image/png;base64,YQ=='} })
    expect(saveHistory(17,[Object.assign(job,{secret:'never-save-secret'})])).toBe(true)
    const raw=localStorage.getItem('kitty.media-workbench.v1.17')!
    for (const value of ['never-save-key','never-save-secret','signature=private','data:image','not persisted','apiKey','outputs']) expect(raw).not.toContain(value)
    expect(loadHistory(17)[0]).toMatchObject({favorite:true,outputs:[],params:{n:1}})
  })
  it('does not expose another account and limits history to 60 entries', () => {
    saveHistory(17,Array.from({length:75},(_,i)=>fixture({id:String(i)})).concat(fixture({ownerId:18})))
    expect(loadHistory(17)).toHaveLength(60)
    expect(loadHistory(18)).toEqual([])
    expect(saveHistory(0,[fixture()])).toBe(false)
  })
  it('restores pending GET-only tasks as paused and incomplete POSTs as uncertain', () => {
    saveHistory(17,[fixture({status:'submitting',serverId:''}),fixture({id:'2',status:'processing'}),fixture({id:'3',status:'submitting'}),fixture({id:'4',status:'processing',serverId:''})])
    expect(loadHistory(17).map(x=>x.status)).toEqual(['uncertain','paused','paused','uncertain'])
  })
  it('normalizes video history operation to video on save and load', () => {
    saveHistory(17,[fixture({id:'v1',kind:'video',operation:'image',params:{duration:6,resolution:'720p',aspect_ratio:'16:9'}})])
    expect(loadHistory(17)[0]).toMatchObject({id:'v1',kind:'video',operation:'video'})
  })
  it('handles corrupted/hostile history and storage denial without breaking creation UI', () => {
    localStorage.setItem('kitty.media-workbench.v1.17',JSON.stringify([{},fixture({ownerId:18}),fixture({createdAt:1e30}),fixture()]))
    expect(loadHistory(17)).toHaveLength(1)
    localStorage.setItem('kitty.media-workbench.v1.17','{broken')
    expect(loadHistory(17)).toEqual([])
    const denied={ getItem:()=>{throw new Error('denied')},setItem:()=>{throw new Error('full')} } as unknown as Storage
    expect(loadHistory(17,denied)).toEqual([])
    expect(saveHistory(17,[fixture()],denied)).toBe(false)
  })
})
