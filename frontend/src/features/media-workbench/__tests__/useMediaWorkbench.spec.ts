import { effectScope, nextTick, reactive, ref, type EffectScope } from 'vue'
import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ApiKey } from '@/types'
import type { MediaKind } from '../workbench'
import { useMediaWorkbench } from '../useMediaWorkbench'
import { loadHistory } from '../history'
const mocks=vi.hoisted(()=>({ auth: {} as {user:{id:number;balance?:number}|null}, list:vi.fn(), get:vi.fn(), catalog:vi.fn(), seedanceCreate:vi.fn(), seedanceGet:vi.fn(), models:vi.fn(), image:vi.fn(), direct:vi.fn(), pollImage:vi.fn(), video:vi.fn(), statusVideo:vi.fn(), content:vi.fn(), describe:vi.fn(), gemini:vi.fn(), fileData:vi.fn(), listMedia:vi.fn(), archiveFile:vi.fn(), archiveSource:vi.fn(), extendMedia:vi.fn(), deleteMedia:vi.fn() }))
vi.mock('@/stores/auth',()=>({useAuthStore:()=>mocks.auth}))
vi.mock('@/api/keys',()=>({keysAPI:{list:mocks.list,getById:mocks.get}}))
vi.mock('@/api/studio',()=>({getStudioCatalog:mocks.catalog,createSeedanceTask:mocks.seedanceCreate,getSeedanceTask:mocks.seedanceGet}))
vi.mock('@/api/studioMedia',()=>({
  DEFAULT_IMAGE_RETENTION_HOURS: 2,
  DEFAULT_IMAGE_EXTEND_PRICE_PER_DAY: 0.01,
  DEFAULT_VIDEO_RETENTION_HOURS: 12,
  DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY: 0.1,
  listStudioMedia: mocks.listMedia,
  archiveStudioMediaFile: mocks.archiveFile,
  archiveStudioMediaSource: mocks.archiveSource,
  extendStudioMedia: mocks.extendMedia,
  deleteStudioMedia: mocks.deleteMedia,
}))
vi.mock('@/api/imageGeneration',()=>({submitAsyncImageGatewayRequest:mocks.image,submitImageGatewayRequest:mocks.direct,isAsyncImageGatewayUnavailableError:(e:unknown)=>(e as {name?:string})?.name==='AsyncImageGatewayUnavailableError',pollAsyncImageGatewayTask:mocks.pollImage,isAsyncImageTaskError:(e:unknown)=>(e as {name?:string})?.name==='AsyncImageTaskError'}))
vi.mock('../nativeMedia',()=>({describeImage:mocks.describe,submitGeminiImage:mocks.gemini,fileDataURL:mocks.fileData}))
vi.mock('@/api/videoGeneration',()=>({submitVideoGatewayRequest:mocks.video,getVideoGenerationStatus:mocks.statusVideo,createVideoContentURL:mocks.content}))
vi.mock('../workbench',async()=>({...await vi.importActual<object>('../workbench'),loadMediaModels:mocks.models}))
const imageModel={id:'gpt-image-1',family:'openai-image',ratios:[],resolutions:[],sizes:['1024x1024','1536x1024','1024x1536'],maxReferences:5,maxCount:8}
const videoModel={id:'grok-imagine-video',family:'grok-video',ratios:['16:9','9:16'],resolutions:['480p','720p'],sizes:[],maxReferences:1,maxCount:1}
const key=(id=7):ApiKey=>({id,name:`key-${id}`,key:`unit-key-${id}`,secret_available:true,status:'active'} as ApiKey)
const deferred=<T>()=>{let resolve!:(value:T)=>void;let reject!:(cause:unknown)=>void;const promise=new Promise<T>((a,b)=>{resolve=a;reject=b});return {promise,resolve,reject}}
let scope:EffectScope
function setup(kind:MediaKind='image') { const selected=ref<MediaKind>(kind); scope=effectScope();const vm=scope.run(()=>useMediaWorkbench(selected))!; return {vm,kind:selected} }
beforeEach(()=>{
 vi.resetAllMocks();localStorage.clear();mocks.auth=reactive({user:{id:101}})
 mocks.catalog.mockRejectedValue(new Error('legacy mode in default tests'))
 mocks.fileData.mockResolvedValue('data:image/png;base64,YQ==')
 mocks.listMedia.mockResolvedValue({ items: [], image_retention_hours: 2, image_extend_price_per_day: 0.01, video_retention_hours: 12, video_extend_price_per_day: 0.1 })
 mocks.archiveFile.mockResolvedValue(null)
 mocks.archiveSource.mockResolvedValue(null)
 mocks.deleteMedia.mockResolvedValue({ deleted: true })
 mocks.list.mockResolvedValue({items:[key()]});mocks.get.mockResolvedValue(key());mocks.models.mockResolvedValue([imageModel]);mocks.image.mockResolvedValue({taskId:'server-image-1'});mocks.direct.mockResolvedValue([{url:'data:image/png;base64,YQ=='}]);mocks.pollImage.mockResolvedValue([{url:'https://assets.example/a.png'}]);mocks.video.mockResolvedValue({requestId:'server-video-1'});mocks.statusVideo.mockResolvedValue({status:'done'});mocks.content.mockResolvedValue('blob:http://localhost:3000/video')
 vi.stubGlobal('URL',Object.assign(URL,{createObjectURL:vi.fn(()=> 'blob:http://localhost:3000/reference'),revokeObjectURL:vi.fn()}))
})
afterEach(()=>{scope?.stop();vi.unstubAllGlobals()})
describe('real creation flow without automatic paid calls',()=>{
 it('loads keys/catalog, but requires prompt and explicit confirmation before a POST',async()=>{
  const {vm}=setup();await flushPromises();expect(vm.keys.value).toHaveLength(1);expect(vm.models.value).toHaveLength(1);expect(mocks.image).not.toHaveBeenCalled();expect(vm.canSubmit.value).toBe(false)
  vm.prompt.value='a cat';await nextTick();expect(vm.canSubmit.value).toBe(true);vm.requestConfirmation();expect(vm.confirmOpen.value).toBe(true);expect(mocks.image).not.toHaveBeenCalled()
  await vm.submit();await flushPromises();expect(mocks.image).toHaveBeenCalledTimes(1);expect(mocks.image.mock.calls[0]?.slice(0,3)).toEqual(['unit-key-7','/v1/images/generations/async',expect.objectContaining({model:'gpt-image-1',prompt:'a cat',n:1})]);expect(vm.jobs.value[0]).toMatchObject({status:'completed',serverId:'server-image-1',outputs:['https://assets.example/a.png']})
 })
 it('uses multipart references only in edit mode and validates a required reference',async()=>{
  const {vm}=setup();await flushPromises();vm.mode.value='edit';vm.prompt.value='change background';await nextTick();vm.requestConfirmation();expect(vm.confirmOpen.value).toBe(false)
  vm.addReferences([new File(['x'],'cat.png',{type:'image/png'})]);await nextTick();vm.requestConfirmation();expect(vm.confirmOpen.value).toBe(true);await vm.submit();expect(mocks.image.mock.calls[0]?.[1]).toBe('/v1/images/edits/async');expect(mocks.image.mock.calls[0]?.[3].referenceImages).toHaveLength(1)
 })
 it('keeps empty directories honest and disables submission',async()=>{
  mocks.models.mockResolvedValue([]);const {vm}=setup();await flushPromises();vm.prompt.value='cat';expect(vm.models.value).toEqual([]);await vm.submit();expect(mocks.image).not.toHaveBeenCalled()
 })
 it('asks for a manually saved key when a full secret is unavailable',async()=>{
  mocks.list.mockResolvedValue({items:[{...key(),key:'sk-****',secret_available:false}]});mocks.get.mockResolvedValue({...key(),key:'sk-****',secret_available:false});const {vm}=setup();await flushPromises();expect(vm.error.value).toContain('手动输入密钥');expect(mocks.models).not.toHaveBeenCalled()
  vm.selectedKey.value='manual';await nextTick();vm.manualSecret.value='my-custom-secret';await nextTick();await vm.loadCatalog();expect(mocks.models).toHaveBeenLastCalledWith('my-custom-secret','image',expect.any(AbortSignal));vm.manualSecret.value='different-key';await nextTick();expect(vm.models.value).toEqual([]);vm.prompt.value='cat';expect(vm.canSubmit.value).toBe(false)
 })
 it('rejects invalid parameters, unsupported files and oversized batches before charging',async()=>{
  const {vm}=setup();await flushPromises();vm.prompt.value='cat';vm.form.size='999x999';vm.requestConfirmation();expect(vm.error.value).toContain('尺寸');vm.form.size='1024x1024';vm.mode.value='batch';vm.prompt.value=Array(7).fill('cat').join('\n');await nextTick();vm.requestConfirmation();expect(vm.error.value).toContain('6');vm.addReferences([new File(['x'],'bad.svg',{type:'image/svg+xml'})]);expect(vm.references.value).toEqual([]);expect(mocks.image).not.toHaveBeenCalled()
 })
 it('does not automatically retry an unknown POST result, including remaining batch prompts',async()=>{
  mocks.image.mockRejectedValue(new Error('connection lost'));const {vm}=setup();await flushPromises();vm.mode.value='batch';vm.prompt.value='first\nsecond\nthird';await nextTick();await vm.submit();expect(mocks.image).toHaveBeenCalledTimes(1);expect(vm.jobs.value).toHaveLength(1);expect(vm.jobs.value[0]?.status).toBe('uncertain');expect(vm.jobs.value[0]?.error).toContain('重复计费');expect(mocks.pollImage).not.toHaveBeenCalled()
 })
 it('pauses GET polling without cancelling upstream, resumes without another POST',async()=>{
  mocks.pollImage.mockImplementationOnce((_key,_id,options:{signal:AbortSignal})=>new Promise((_resolve,reject)=>options.signal.addEventListener('abort',()=>reject(new DOMException('Aborted','AbortError')))))
  const {vm}=setup();await flushPromises();vm.prompt.value='cat';await vm.submit();await flushPromises();const job=vm.jobs.value[0]!;expect(vm.isPolling(job)).toBe(true);vm.pauseJob(job);await flushPromises();expect(job.status).toBe('paused');expect(job.error).toContain('未取消');expect(vm.isPolling(job)).toBe(false);await vm.resumeJob(job);expect(mocks.image).toHaveBeenCalledTimes(1);expect(job.status).toBe('completed')
 })
 it('uses synchronous compatibility only after the exact pre-execution disabled response',async()=>{
  mocks.image.mockRejectedValue(Object.assign(new Error('async image tasks are not enabled'),{name:'AsyncImageGatewayUnavailableError'}));const {vm}=setup();await flushPromises();vm.prompt.value='cat';await vm.submit();await flushPromises();expect(mocks.image).toHaveBeenCalledTimes(1);expect(mocks.direct).toHaveBeenCalledTimes(1);expect(mocks.pollImage).not.toHaveBeenCalled();expect(vm.jobs.value[0]).toMatchObject({status:'completed',serverId:'',outputs:['data:image/png;base64,YQ==']});expect(loadHistory(101)[0]?.error).toContain('同步任务')
 })
 it('never falls back on an arbitrary 404 or a poll failure after acceptance',async()=>{
  mocks.image.mockRejectedValueOnce(Object.assign(new Error('upstream model not found'),{name:'AsyncImageGatewayUnavailableError'}));const {vm}=setup();await flushPromises();vm.prompt.value='cat';await vm.submit();expect(mocks.direct).not.toHaveBeenCalled();mocks.pollImage.mockRejectedValue(new Error('not found'));await vm.submit();await flushPromises();expect(mocks.direct).not.toHaveBeenCalled();expect(vm.jobs.value[0]?.status).toBe('paused')
 })
 it('does not retry a timed-out synchronous generation or pretend its result is recoverable',async()=>{
  mocks.image.mockRejectedValue(Object.assign(new Error('async image tasks are not enabled'),{name:'AsyncImageGatewayUnavailableError'}));mocks.direct.mockRejectedValue(new Error('timeout'));const {vm}=setup();await flushPromises();vm.prompt.value='cat';await vm.submit();expect(mocks.direct).toHaveBeenCalledTimes(1);expect(vm.jobs.value[0]?.status).toBe('uncertain');const job=vm.jobs.value[0]!;job.status='completed';await vm.openPreview(job);expect(vm.error.value).toContain('重新生成会另行计费');expect(mocks.pollImage).not.toHaveBeenCalled()
 })
 it('uses original key for restored tasks and does not re-create them',async()=>{
  const {vm}=setup();await flushPromises();vm.prompt.value='cat';await vm.submit();await flushPromises();const job=vm.jobs.value[0]!;job.outputs=[];job.status='paused';vm.selectedKey.value='manual';await nextTick();await vm.resumeJob(job);expect(vm.error.value).toContain('原密钥');expect(mocks.image).toHaveBeenCalledTimes(1)
 })
 it('uses authenticated video task/status/content APIs and only loads video on preview',async()=>{
  mocks.models.mockResolvedValue([videoModel]);const {vm}=setup('video');await flushPromises();vm.prompt.value='a moving cat';await vm.submit();await flushPromises();expect(mocks.video.mock.calls[0]?.slice(0,3)).toEqual(['unit-key-7','/v1/videos/generations',expect.objectContaining({duration:6,resolution:'480p',aspect_ratio:'16:9'})]);expect(mocks.video.mock.calls[0]?.[3].idempotencyKey).toBeTruthy();expect(vm.jobs.value[0]?.status).toBe('completed');expect(mocks.content).not.toHaveBeenCalled();await vm.openPreview(vm.jobs.value[0]!);expect(mocks.content).toHaveBeenCalledWith('unit-key-7','server-video-1',expect.any(AbortSignal));expect(vm.preview.value?.outputs).toHaveLength(1)
 })
 it('retains explicit upstream task failure rather than showing fake completed media',async()=>{
  mocks.models.mockResolvedValue([videoModel]);mocks.statusVideo.mockResolvedValue({status:'failed',errorMessage:'upstream failed'});const {vm}=setup('video');await flushPromises();vm.prompt.value='a cat';await vm.submit();await flushPromises();expect(vm.jobs.value[0]).toMatchObject({status:'failed',outputs:[],error:'upstream failed'})
 })
})
describe('isolation, stale-response and persistence boundaries',()=>{
 it('ignores stale model catalogs after switching keys',async()=>{
  mocks.list.mockResolvedValue({items:[key(7),key(8)]});const old=deferred<typeof imageModel[]>();mocks.models.mockReturnValueOnce(old.promise).mockResolvedValueOnce([{...imageModel,id:'gpt-image-1.5'}]);const {vm}=setup();await flushPromises();vm.selectedKey.value='8';await flushPromises();old.resolve([imageModel]);await flushPromises();expect(vm.modelId.value).toBe('gpt-image-1.5');vm.prompt.value='cat';await vm.submit();expect(mocks.image.mock.calls[0]?.[0]).toBe('unit-key-8')
 })
 it('ignores a stale keys list, clears manual credentials and isolates old-owner jobs',async()=>{
  const old=deferred<{items:ApiKey[]}>();mocks.list.mockReturnValueOnce(old.promise).mockResolvedValueOnce({items:[key(9)]});const {vm}=setup();mocks.auth.user={id:202};await flushPromises();old.resolve({items:[key(7)]});await flushPromises();expect(vm.keys.value.map(x=>x.id)).toEqual([9]);expect(vm.ownerId.value).toBe(202);vm.selectedKey.value='manual';await nextTick();vm.manualSecret.value='private-manual';await nextTick();mocks.auth.user=null;await nextTick();expect(vm.manualSecret.value).toBe('');expect(vm.models.value).toEqual([]);expect(vm.jobs.value).toEqual([])
 })
 it('does not append an old result/preview to a different owner',async()=>{
  const old=deferred<Array<{url:string}>>();mocks.pollImage.mockReturnValueOnce(old.promise);const {vm}=setup();await flushPromises();vm.prompt.value='cat';await vm.submit();mocks.auth.user={id:202};await flushPromises();old.resolve([{url:'https://assets.example/private-owner-101.png'}]);await flushPromises();expect(vm.jobs.value).toEqual([]);expect(vm.preview.value).toBeNull();expect(loadHistory(202)).toEqual([])
 })
 it('leaves a pending submission uncertain on detach and never follows it with another POST',async()=>{
  const pending=deferred<{taskId:string}>();mocks.image.mockReturnValueOnce(pending.promise);const {vm}=setup();await flushPromises();vm.prompt.value='cat';const running=vm.submit();await flushPromises();scope.stop();expect(loadHistory(101)[0]?.status).toBe('uncertain');pending.resolve({taskId:'late-task'});await running;expect(mocks.image).toHaveBeenCalledTimes(1);expect(mocks.pollImage).not.toHaveBeenCalled()
 })
 it('redacts even custom non-sk secrets echoed by an upstream error',async()=>{
  mocks.models.mockRejectedValue(new Error('invalid unit-key-7'));const {vm}=setup();await flushPromises();expect(vm.error.value).not.toContain('unit-key-7');expect(vm.error.value).toContain('密钥已隐藏')
 })
 it('persists favorites and safely removes only local metadata',async()=>{
  const {vm}=setup();await flushPromises();vm.prompt.value='cat';await vm.submit();await flushPromises();const job=vm.jobs.value[0]!;vm.toggleFavorite(job);expect(loadHistory(101)[0]?.favorite).toBe(true);vm.forgetJob(job);expect(vm.jobs.value).toEqual([]);expect(loadHistory(101)).toEqual([]);expect(mocks.image).toHaveBeenCalledTimes(1)
 })
})

describe('reference-style image studio modes',()=>{
 it('submits independent batch prompts, counts and references using common model/format',async()=>{
  const {vm}=setup();await flushPromises();vm.mode.value='batch';vm.addBatchRow();vm.addBatchRow();await nextTick()
  vm.batchRows.value[0]!.prompt='first';vm.batchRows.value[0]!.n=2;vm.batchRows.value[1]!.prompt='second';vm.batchRows.value[1]!.n=3
  const reference=new File(['x'],'first.png',{type:'image/png'});vm.addBatchReferences(vm.batchRows.value[0]!.id,[reference]);vm.form.output_format='webp'
  expect(vm.canSubmit.value).toBe(true);vm.requestConfirmation();expect(vm.confirmOpen.value).toBe(true);expect(mocks.image).not.toHaveBeenCalled()
  await vm.submit();await flushPromises();expect(mocks.image).toHaveBeenCalledTimes(2)
  expect(mocks.image.mock.calls[0]?.slice(1,3)).toEqual(['/v1/images/edits/async',expect.objectContaining({prompt:'first',n:2,output_format:'webp'})])
  expect(mocks.image.mock.calls[0]?.[3].referenceImages).toEqual([reference])
  expect(mocks.image.mock.calls[1]?.slice(1,3)).toEqual(['/v1/images/generations/async',expect.objectContaining({prompt:'second',n:3,output_format:'webp'})])
  expect(mocks.image.mock.calls[1]?.[3].referenceImages).toEqual([])
 })
 it('does not silently submit a row which has references but no prompt',async()=>{
  const {vm}=setup();await flushPromises();vm.mode.value='batch';vm.addBatchRow();vm.addBatchRow();await nextTick();vm.batchRows.value[0]!.prompt='first'
  vm.addBatchReferences(vm.batchRows.value[1]!.id,[new File(['x'],'ref.png',{type:'image/png'})]);vm.requestConfirmation();expect(vm.confirmOpen.value).toBe(false);expect(vm.error.value).toContain('提示词');expect(mocks.image).not.toHaveBeenCalled()
 })
 it('routes describe to a real vision adapter, and requires one reference but no prompt',async()=>{
  mocks.models.mockResolvedValue([imageModel,{id:'gpt-4.1',family:'openai-vision',operation:'describe',ratios:[],resolutions:[],sizes:[],maxReferences:1,maxCount:1}]);mocks.describe.mockResolvedValue('暖色调的猫咪插画')
  const {vm}=setup();await flushPromises();vm.mode.value='describe';await nextTick();expect(vm.modelId.value).toBe('gpt-4.1');expect(vm.canSubmit.value).toBe(false)
  vm.addReferences([new File(['x'],'ref.png',{type:'image/png'})]);await nextTick();expect(vm.mode.value).toBe('describe');expect(vm.canSubmit.value).toBe(true);vm.requestConfirmation();expect(mocks.describe).not.toHaveBeenCalled()
  await vm.submit();expect(mocks.describe).toHaveBeenCalledTimes(1);expect(mocks.image).not.toHaveBeenCalled();expect(vm.jobs.value[0]).toMatchObject({operation:'describe',status:'completed',outputText:'暖色调的猫咪插画'})
  await vm.openPreview(vm.jobs.value[0]!);expect(vm.preview.value?.outputText).toBe('暖色调的猫咪插画');expect(loadHistory(101)[0]?.outputText).toBe('暖色调的猫咪插画')
 })
 it('offers Gemini image models only when group permissions allow them and never fabricates MJ',async()=>{
  const gemini={id:'gemini-3-pro-image-preview',family:'gemini-image',operation:'image',ratios:['1:1'],resolutions:['1K','2K','4K'],sizes:[],maxReferences:5,maxCount:1}
  mocks.models.mockResolvedValue([gemini]);mocks.list.mockResolvedValue({items:[{...key(),group:{platform:'gemini',allow_image_generation:false}}]})
  const {vm}=setup();await flushPromises();expect(vm.models.value[0]?.disabledReason).toContain('未开启');vm.prompt.value='cat';expect(vm.canSubmit.value).toBe(false);expect(mocks.gemini).not.toHaveBeenCalled()
 })
 it('uses the native Gemini adapter once, without an async or OpenAI fallback',async()=>{
  const gemini={id:'gemini-3-pro-image-preview',family:'gemini-image',operation:'image',ratios:['1:1'],resolutions:['1K','2K','4K'],sizes:[],maxReferences:5,maxCount:1}
  mocks.models.mockResolvedValue([gemini]);mocks.gemini.mockResolvedValue(['data:image/png;base64,YQ==']);const {vm}=setup();await flushPromises();vm.prompt.value='a cat';vm.form.resolution='4K';await vm.submit();expect(mocks.gemini).toHaveBeenCalledTimes(1);expect(mocks.gemini.mock.calls[0]?.[3]).toMatchObject({ratio:'1:1',resolution:'4K',references:[]});expect(mocks.image).not.toHaveBeenCalled();expect(mocks.direct).not.toHaveBeenCalled();expect(vm.jobs.value[0]?.status).toBe('completed')
 })
 it('preserves batch count when switching to describe and aborts unknown paid results',async()=>{
  mocks.models.mockResolvedValue([imageModel,{id:'gpt-4.1',family:'openai-vision',operation:'describe',ratios:[],resolutions:[],sizes:[],maxReferences:1,maxCount:1}]);const {vm}=setup();await flushPromises();vm.mode.value='batch';vm.addBatchRow();vm.batchRows.value[0]!.n=3;vm.mode.value='describe';await nextTick();expect(vm.batchRows.value[0]!.n).toBe(3)
  vm.mode.value='batch';await nextTick();vm.batchRows.value[0]!.prompt='first';vm.addBatchRow();vm.batchRows.value[1]!.prompt='second';mocks.image.mockRejectedValue(new Error('timeout'));await vm.submit();expect(mocks.image).toHaveBeenCalledTimes(1);expect(vm.jobs.value[0]?.status).toBe('uncertain')
 })
})

it('keeps editing references separate from single-image description references',async()=>{
 mocks.models.mockResolvedValue([imageModel,{id:'gpt-4.1',family:'openai-vision',operation:'describe',ratios:[],resolutions:[],sizes:[],maxReferences:1,maxCount:1}]);const {vm}=setup();await flushPromises();const a=new File(['a'],'a.png',{type:'image/png'}),b=new File(['b'],'b.png',{type:'image/png'}),c=new File(['c'],'c.png',{type:'image/png'});vm.addReferences([a,b]);await nextTick();vm.mode.value='describe';await nextTick();expect(vm.references.value).toHaveLength(0);vm.addReferences([c]);vm.mode.value='edit';await nextTick();expect(vm.references.value.map(x=>x.file)).toEqual([a,b]);vm.mode.value='describe';await nextTick();expect(vm.references.value.map(x=>x.file)).toEqual([c])
})

it('browses other lines without changing the active credential, committing only on model selection',async()=>{
 mocks.list.mockResolvedValue({items:[key(7),key(8)]});const {vm}=setup();await flushPromises();vm.prompt.value='saved prompt';const before=vm.modelId.value;await vm.inspectLine('8');expect(vm.selectedKey.value).toBe('7');expect(vm.modelId.value).toBe(before);expect(vm.prompt.value).toBe('saved prompt');expect(mocks.image).not.toHaveBeenCalled();vm.chooseLineModel('8','gpt-image-1');await flushPromises();expect(vm.selectedKey.value).toBe('8');expect(vm.modelId.value).toBe('gpt-image-1');expect(vm.prompt.value).toBe('saved prompt')
})

it('omits image-only fields (n and output_format) from video submissions and persists operation=video',async()=>{
 mocks.models.mockResolvedValue([videoModel]);const {vm}=setup('video');await flushPromises()
 vm.prompt.value='ocean waves at sunrise';vm.form.duration=8;vm.form.resolution='720p';vm.form.aspect_ratio='16:9';await nextTick()
 await vm.submit();await flushPromises()
 expect(mocks.video).toHaveBeenCalledTimes(1)
 const payload=mocks.video.mock.calls[0]?.[2] as Record<string,unknown>
 expect(payload).toEqual({model:'grok-imagine-video',prompt:'ocean waves at sunrise',duration:8,resolution:'720p',aspect_ratio:'16:9'})
 expect(payload).not.toHaveProperty('n');expect(payload).not.toHaveProperty('output_format')
 expect(vm.jobs.value[0]).toMatchObject({kind:'video',operation:'video',status:'completed'})
 expect(vm.jobs.value[0]?.params).not.toHaveProperty('output_format')
 expect(loadHistory(101)[0]).toMatchObject({kind:'video',operation:'video'})
})

it('operates keylessly in Option B studio mode for Seedance and Grok video edit/extend',async()=>{
 mocks.catalog.mockResolvedValue({
  async_image_enabled:false,user_balance:50,
  groups:[
   {id:99,name:'Seedance 线路',description:'',platform:'openai',subscription_type:'standard',is_exclusive:false,allow_image_generation:true,rate_multiplier:1,image_rate_independent:false,image_rate_multiplier:1,video_rate_independent:true,video_rate_multiplier:1,video_price_720p:0.06,models:['doubao-seedance-1-0-pro-250528']},
   {id:100,name:'Grok 视频线路',description:'',platform:'grok',subscription_type:'standard',is_exclusive:false,allow_image_generation:true,rate_multiplier:1,image_rate_independent:false,image_rate_multiplier:1,video_rate_independent:true,video_rate_multiplier:1,video_price_720p:0.05,models:['grok-imagine-video-1.5']},
  ],
 })
 mocks.seedanceCreate.mockResolvedValue({taskId:'cgt-seed-1'})
 mocks.seedanceGet.mockResolvedValue({taskId:'cgt-seed-1',status:'succeeded',videoUrl:'https://cdn.example/seed.mp4',errorMessage:''})
 const {vm}=setup('video');await flushPromises()
 expect(vm.studioMode.value).toBe(true);expect(vm.keys.value).toHaveLength(0);expect(vm.selectedKey.value).toBe('99')
 expect(vm.modelId.value).toBe('doubao-seedance-1-0-pro-250528')
 vm.prompt.value='waves at dawn';await nextTick();await vm.submit();await flushPromises()
 expect(mocks.seedanceCreate).toHaveBeenCalledWith('',expect.objectContaining({model:'doubao-seedance-1-0-pro-250528',ratio:'16:9',resolution:'480p',duration:6}),expect.objectContaining({studioGroupId:99}))
 expect(vm.jobs.value[0]).toMatchObject({status:'completed',outputs:['https://cdn.example/seed.mp4']})

 vm.chooseLineModel('100','grok-imagine-video-1.5');await flushPromises()
 vm.videoMode.value='edit';vm.sourceVideoUrl.value='https://cdn.example/src.mp4';vm.prompt.value='make it sunset';await nextTick()
 await vm.submit();await flushPromises()
 expect(mocks.video).toHaveBeenCalledWith('', '/v1/videos/edits', expect.objectContaining({model:'grok-imagine-video-1.5',prompt:'make it sunset',video:{url:'https://cdn.example/src.mp4'}}), expect.objectContaining({studioGroupId:100}))
})

describe('server media persistence, refresh recovery, and paid retention extension', () => {
 it('archives completed images, survives refresh via listStudioMedia, and reconstructs server-only items', async () => {
  const expiresAt = new Date(Date.now() + 2 * 3600 * 1000).toISOString()
  const archivedAsset = {
   id: 'asset-img-1',
   job_id: '',
   kind: 'image' as const,
   model: 'gpt-image-1',
   prompt: 'sunny kitten',
   group_id: 7,
   group_name: 'key-7',
   params: { size: '1024x1024', n: 1 },
   mime_type: 'image/png',
   size_bytes: 12345,
   url: 'https://assets.example/signed/asset-img-1.png',
   created_at: new Date().toISOString(),
   expires_at: expiresAt,
   remaining_seconds: 7200,
   extended_days: 0,
   extension_spent: 0,
   extend_price_per_day: 0.01,
   default_retention_hours: 2,
  }
  mocks.archiveSource.mockImplementation(async (payload: { job_id: string }) => ({ ...archivedAsset, job_id: payload.job_id }))

  const first = setup('image')
  await flushPromises()
  first.vm.prompt.value = 'sunny kitten'
  await nextTick()
  await first.vm.submit()
  await flushPromises()

  const savedJobId = first.vm.jobs.value[0]!.id
  expect(mocks.archiveSource).toHaveBeenCalledWith(expect.objectContaining({ kind: 'image', job_id: savedJobId, source_url: 'https://assets.example/a.png' }), undefined)
  expect(first.vm.jobs.value[0]).toMatchObject({
   outputs: ['https://assets.example/signed/asset-img-1.png'],
   assetIds: ['asset-img-1'],
   expiresAt,
   retentionExpired: false,
  })
  expect(loadHistory(101)[0]).toMatchObject({ id: savedJobId, assetIds: ['asset-img-1'], expiresAt, error: '' })
  scope.stop()

  // Simulate full browser reload with both matched local job and a server-only item from another device
  mocks.listMedia.mockResolvedValue({
   items: [
    { ...archivedAsset, job_id: savedJobId },
    { ...archivedAsset, id: 'asset-img-remote', job_id: 'remote-job-9', prompt: 'from phone', url: 'https://assets.example/signed/remote.png' },
   ],
   image_retention_hours: 2,
   image_extend_price_per_day: 0.01,
   video_retention_hours: 12,
   video_extend_price_per_day: 0.1,
  })
  const reloaded = setup('image')
  await flushPromises()

  const hydrated = reloaded.vm.jobs.value.find(j => j.id === savedJobId)
  expect(hydrated?.outputs).toEqual(['https://assets.example/signed/asset-img-1.png'])
  expect(hydrated?.mediaAssets).toHaveLength(1)
  expect(hydrated?.error).toBe('')
  const remote = reloaded.vm.jobs.value.find(j => j.id === 'remote-job-9')
  expect(remote).toMatchObject({ prompt: 'from phone', outputs: ['https://assets.example/signed/remote.png'], status: 'completed' })
 })

 it('marks previously archived jobs as retentionExpired when auto-cleaned on server', async () => {
  localStorage.setItem('kitty.media-workbench.v1.101', JSON.stringify([{
   id: 'old-job-1', ownerId: 101, kind: 'image', keyId: 7, keyName: 'key-7',
   model: 'gpt-image-1', prompt: 'expired pic', params: { size: '1024x1024', n: 1 },
   createdAt: Date.now() - 3 * 3600 * 1000, status: 'completed', serverId: '', favorite: false, operation: 'image',
   assetIds: ['asset-gone'], expiresAt: new Date(Date.now() + 600_000).toISOString(),
  }]))
  mocks.listMedia.mockResolvedValue({ items: [], image_retention_hours: 2, image_extend_price_per_day: 0.01, video_retention_hours: 12, video_extend_price_per_day: 0.1 })

  const { vm } = setup('image')
  await flushPromises()
  expect(vm.jobs.value[0]).toMatchObject({ id: 'old-job-1', retentionExpired: true, outputs: [] })
  expect(vm.jobs.value[0]?.error).toContain('2 小时')
 })

 it('extends retention for video assets, updates expiry, signed url, and user balance', async () => {
  const initialExpiry = new Date(Date.now() + 11 * 3600 * 1000).toISOString()
  const extendedExpiry = new Date(Date.now() + 35 * 3600 * 1000).toISOString()
  const videoAsset = {
   id: 'asset-vid-1',
   job_id: 'vid-job-1',
   kind: 'video' as const,
   model: 'doubao-seedance-1-0-pro-250528',
   prompt: 'sunset beach',
   group_id: 99,
   group_name: 'Seedance 线路',
   params: { duration: 6, resolution: '720p' },
   mime_type: 'video/mp4',
   size_bytes: 987654,
   url: 'https://assets.example/signed/vid-1.mp4',
   created_at: new Date().toISOString(),
   expires_at: initialExpiry,
   remaining_seconds: 39600,
   extended_days: 0,
   extension_spent: 0,
   extend_price_per_day: 0.1,
   default_retention_hours: 12,
  }
  mocks.auth = reactive({ user: { id: 101, balance: 10.0 } })
  mocks.listMedia.mockResolvedValue({
   items: [videoAsset],
   image_retention_hours: 2,
   image_extend_price_per_day: 0.01,
   video_retention_hours: 12,
   video_extend_price_per_day: 0.1,
  })
  mocks.extendMedia.mockResolvedValue({
   asset: { ...videoAsset, url: 'https://assets.example/signed/vid-1-ext.mp4', expires_at: extendedExpiry, extended_days: 1, extension_spent: 0.1 },
   charged: 0.1,
   days: 1,
   new_balance: 9.9,
  })

  const { vm } = setup('video')
  await flushPromises()
  const job = vm.jobs.value[0]!
  expect(job.outputs).toEqual(['https://assets.example/signed/vid-1.mp4'])

  const res = await vm.extendRetention(job, 'asset-vid-1', 1)
  expect(mocks.extendMedia).toHaveBeenCalledWith('asset-vid-1', 1)
  expect(res.new_balance).toBe(9.9)
  expect(job.expiresAt).toBe(extendedExpiry)
  expect(job.extendedDays).toBe(1)
  expect(job.outputs).toEqual(['https://assets.example/signed/vid-1-ext.mp4'])
  expect(vm.userBalance.value).toBe(9.9)
  expect(mocks.auth.user?.balance).toBe(9.9)
 })

 it('does not mark active archived jobs as expired when listStudioMedia fails transiently', async () => {
  const futureExpiry = new Date(Date.now() + 3600 * 1000).toISOString()
  localStorage.setItem('kitty.media-workbench.v1.101', JSON.stringify([{
   id: 'active-job-1', ownerId: 101, kind: 'image', keyId: 7, keyName: 'key-7',
   model: 'gpt-image-1', prompt: 'still valid', params: { size: '1024x1024', n: 1 },
   createdAt: Date.now() - 10 * 60_000, status: 'completed', serverId: '', favorite: false, operation: 'image',
   assetIds: ['asset-live-1'], expiresAt: futureExpiry, extendedDays: 1,
  }]))
  mocks.listMedia.mockRejectedValue(new Error('502 Bad Gateway'))

  const { vm } = setup('image')
  await flushPromises()
  expect(vm.jobs.value[0]).toMatchObject({ id: 'active-job-1', extendedDays: 1 })
  expect(vm.jobs.value[0]?.retentionExpired).toBeUndefined()
  expect(loadHistory(101)[0]?.retentionExpired).toBeUndefined()
 })

 it('preserves unarchived outputs when extending one archived asset in a multi-image job', async () => {
  const initialExpiry = new Date(Date.now() + 2 * 3600 * 1000).toISOString()
  const extendedExpiry = new Date(Date.now() + 26 * 3600 * 1000).toISOString()
  const asset2 = {
   id: 'asset-img-2', job_id: 'multi-job', kind: 'image' as const, model: 'gpt-image-1', prompt: 'two cats',
   group_id: 7, group_name: 'key-7', params: { size: '1024x1024', n: 2 }, mime_type: 'image/png', size_bytes: 2048,
   url: 'https://assets.example/signed/img-2.png', created_at: new Date().toISOString(), expires_at: initialExpiry,
   remaining_seconds: 7200, extended_days: 0, extension_spent: 0, extend_price_per_day: 0.01, default_retention_hours: 2,
  }
  mocks.pollImage.mockResolvedValue([{ url: 'https://assets.example/raw-1.png' }, { url: 'https://assets.example/raw-2.png' }])
  mocks.archiveSource.mockResolvedValueOnce(null).mockResolvedValueOnce(asset2)
  mocks.extendMedia.mockResolvedValue({
   asset: { ...asset2, url: 'https://assets.example/signed/img-2-ext.png', expires_at: extendedExpiry, extended_days: 1, extension_spent: 0.01 },
   charged: 0.01, days: 1, new_balance: 4.99,
  })

  const { vm } = setup('image')
  await flushPromises()
  vm.prompt.value = 'two cats'; vm.form.n = 2; await nextTick()
  await vm.submit(); await flushPromises()
  const job = vm.jobs.value[0]!
  expect(job.outputs).toEqual(['https://assets.example/raw-1.png', 'https://assets.example/signed/img-2.png'])

  await vm.extendRetention(job, 'asset-img-2', 1)
  expect(job.outputs).toEqual(['https://assets.example/raw-1.png', 'https://assets.example/signed/img-2-ext.png'])
 })
})
