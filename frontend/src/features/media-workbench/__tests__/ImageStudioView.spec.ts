import { reactive } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ImageStudioView from '@/views/user/ImageStudioView.vue'
const fake=vi.hoisted(()=>({auth:{} as {user:{id:number;balance?:number}|null},list:vi.fn(),catalog:vi.fn(),models:vi.fn(),plaza:vi.fn(),submit:vi.fn(),poll:vi.fn(),listMedia:vi.fn(),archiveFile:vi.fn(),archiveSource:vi.fn(),extendMedia:vi.fn(),deleteMedia:vi.fn()}))
vi.mock('@/stores/auth',()=>({useAuthStore:()=>fake.auth}))
vi.mock('@/api/keys',()=>({keysAPI:{list:fake.list,getById:vi.fn()}}))
vi.mock('@/api/studio',()=>({getStudioCatalog:fake.catalog,createSeedanceTask:vi.fn(),getSeedanceTask:vi.fn()}))
vi.mock('@/api/studioMedia',()=>({
  DEFAULT_IMAGE_RETENTION_HOURS: 2,
  DEFAULT_IMAGE_EXTEND_PRICE_PER_DAY: 0.01,
  DEFAULT_VIDEO_RETENTION_HOURS: 12,
  DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY: 0.1,
  listStudioMedia: fake.listMedia,
  archiveStudioMediaFile: fake.archiveFile,
  archiveStudioMediaSource: fake.archiveSource,
  extendStudioMedia: fake.extendMedia,
  deleteStudioMedia: fake.deleteMedia,
}))
vi.mock('@/api/modelPlaza',()=>({getModelPlaza:fake.plaza}))
vi.mock('@/api/imageGeneration',()=>({submitAsyncImageGatewayRequest:fake.submit,submitImageGatewayRequest:vi.fn(),isAsyncImageGatewayUnavailableError:()=>false,pollAsyncImageGatewayTask:fake.poll,isAsyncImageTaskError:()=>false}))
vi.mock('@/api/videoGeneration',()=>({submitVideoGatewayRequest:vi.fn(),getVideoGenerationStatus:vi.fn(),createVideoContentURL:vi.fn()}))
vi.mock('../workbench',async()=>({...await vi.importActual<object>('../workbench'),loadMediaModels:fake.models}))
const stubs={AppLayout:{props:['contained','suppressIntro'],template:'<main><slot /></main>'},Select:{props:['modelValue','options','disabled','ariaLabel'],emits:['update:modelValue'],template:'<select :value="modelValue" :disabled="disabled" :aria-label="ariaLabel" @change="$emit(\'update:modelValue\', $event.target.value)"><option v-for="option in options" :value="option.value">{{option.label}}</option></select>'},BaseDialog:{props:['show','title'],template:'<section v-if="show" role="dialog" :aria-label="title"><h2>{{title}}</h2><slot /><slot name="footer" /></section>'},Icon:true,RouterLink:{props:['to'],template:'<a :href="to"><slot /></a>'},Teleport:true}
let wrapper:ReturnType<typeof mount>
const button=(text:string)=>wrapper.findAll('button').find(item=>item.text().includes(text))!
beforeEach(()=>{vi.resetAllMocks();localStorage.clear();fake.auth=reactive({user:{id:11,balance:5.25}});fake.catalog.mockRejectedValue(new Error('legacy test mode'));fake.plaza.mockResolvedValue({groups:[]});fake.listMedia.mockResolvedValue({items:[],image_retention_hours:2,image_extend_price_per_day:0.01,video_retention_hours:12,video_extend_price_per_day:0.1});fake.archiveFile.mockResolvedValue(null);fake.archiveSource.mockResolvedValue(null);fake.deleteMedia.mockResolvedValue({deleted:true});fake.list.mockResolvedValue({items:[{id:1,name:'测试密钥',group_id:7,group:{name:'测试分组',platform:'openai'},key:'unit-key',secret_available:true,status:'active'}]});fake.models.mockResolvedValue([{id:'gpt-image-1',family:'openai-image',sizes:['1024x1024','1536x1024','1024x1536'],ratios:[],resolutions:[],maxReferences:5,maxCount:8},{id:'gpt-4o',operation:'describe',family:'openai-vision',sizes:[],ratios:[],resolutions:[],maxReferences:1,maxCount:1}]);fake.submit.mockResolvedValue({taskId:'image-1'});fake.poll.mockResolvedValue([{url:'https://assets.example/a.png'}])})
afterEach(()=>{wrapper?.unmount();vi.unstubAllGlobals()})
describe('reference-shaped studio',()=>{
 it('places the real archive before a bottom dock and exposes four modes without auto generation',async()=>{
  wrapper=mount(ImageStudioView,{global:{stubs}});await flushPromises();expect(wrapper.find('.is-archive-scroll').exists()).toBe(true);expect(wrapper.find('.is-dock-wrap').exists()).toBe(true)
  expect(wrapper.html().indexOf('is-archive-scroll')).toBeLessThan(wrapper.html().indexOf('is-dock-wrap'));expect(wrapper.findAll('.is-modes button').map(x=>x.text())).toEqual(['生成图像','图像编辑','批量生成','图生文字']);expect(wrapper.text()).toContain('暂无图片任务');expect(wrapper.find('main').attributes('contained')).toBeUndefined();expect(fake.submit).not.toHaveBeenCalled()
 })
 it('uses per-row batch counts and prompts rather than a line-split textarea',async()=>{
  wrapper=mount(ImageStudioView,{global:{stubs}});await flushPromises();await button('批量生成').trigger('click');await button('添加一行').trigger('click');expect(wrapper.findAll('.is-batch-row')).toHaveLength(2)
  await wrapper.get('[aria-label="任务 1 提示词"]').setValue('first');await wrapper.get('[aria-label="任务 1 数量"]').setValue(2);await wrapper.get('[aria-label="任务 2 提示词"]').setValue('second');await wrapper.get('[aria-label="任务 2 数量"]').setValue(3)
  await wrapper.get('[aria-label="提交批量任务"]').trigger('click');expect(wrapper.get('[aria-label="确认提交生图任务"]').text()).toContain('2 个独立任务 · 共 5 张');expect(fake.submit).not.toHaveBeenCalled()
 })
 it('renders two-column line/model picker and graphic ratio chooser with honest model capabilities',async()=>{
  wrapper=mount(ImageStudioView,{global:{stubs}});await flushPromises();await wrapper.get('[aria-label="选择线路与模型"]').trigger('click');expect(wrapper.find('.is-line-list').exists()).toBe(true);expect(wrapper.find('.is-model-group').exists()).toBe(true);expect(wrapper.text()).toContain('标准 · 自动画质');expect(wrapper.text()).not.toContain('成功率 100%')
  await wrapper.get('[aria-label="选择图片尺寸"]').trigger('click');expect(wrapper.findAll('[role="radio"]')).toHaveLength(3);await wrapper.findAll('[role="radio"]')[1]!.trigger('click');expect(wrapper.get('[aria-label="选择图片尺寸"]').text()).toContain('1536x1024')
 })
 it('shows format popup, keyboard Escape, and keeps edit disabled without a reference',async()=>{
  wrapper=mount(ImageStudioView,{global:{stubs}});await flushPromises();await wrapper.get('[aria-label="选择导出格式"]').trigger('click');expect(wrapper.findAll('.is-format-picker [role="option"]')).toHaveLength(3);await wrapper.findAll('.is-format-picker [role="option"]')[2]!.trigger('click');expect(wrapper.get('[aria-label="选择导出格式"]').text()).toContain('WEBP')
  await wrapper.get('[aria-label="选择导出格式"]').trigger('click');await wrapper.get('.is-popover').trigger('keydown',{key:'Escape'});expect(wrapper.find('.is-popover').exists()).toBe(false)
  await button('图像编辑').trigger('click');await wrapper.get('[aria-label="编辑提示词"]').setValue('change sky');expect(wrapper.get('[aria-label="生成图片"]').attributes('disabled')).toBeDefined()
 })
 it('uses the fourth describe mode with its own vision model and no fake MJ capability',async()=>{
  wrapper=mount(ImageStudioView,{global:{stubs}});await flushPromises();await button('图生文字').trigger('click');await flushPromises();expect(wrapper.find('.is-describe').exists()).toBe(true);expect(wrapper.text()).toContain('非 Midjourney');expect(wrapper.get('[aria-label="选择线路与模型"]').text()).toContain('gpt-4o');expect(wrapper.find('[aria-label="选择图片尺寸"]').exists()).toBe(false);expect(wrapper.get('[aria-label="开始读图"]').attributes('disabled')).toBeDefined()
 })
 it('requires explicit fee confirmation and keeps the archive when the dock is collapsed',async()=>{
  wrapper=mount(ImageStudioView,{global:{stubs}});await flushPromises();await wrapper.get('[aria-label="生成提示词"]').setValue('cat');await wrapper.get('[aria-label="生成图片"]').trigger('click');expect(fake.submit).not.toHaveBeenCalled();expect(wrapper.get('[aria-label="确认提交生图任务"]').text()).toContain('以实际用量结算');await button('返回修改').trigger('click');await wrapper.get('[aria-label="收起创作面板"]').trigger('click');expect(wrapper.get('#image-dock-body').isVisible()).toBe(false);expect(wrapper.find('.is-archive-scroll').isVisible()).toBe(true)
 })
 it('toggles transparent background for OpenAI image models and keeps JPEG compatible',async()=>{
  wrapper=mount(ImageStudioView,{global:{stubs}});await flushPromises()
  await wrapper.get('[aria-label="选择导出格式"]').trigger('click');await wrapper.findAll('.is-format-picker [role="option"]')[1]!.trigger('click')
  expect(wrapper.get('[aria-label="选择导出格式"]').text()).toContain('JPEG')
  await wrapper.get('[aria-label="选择背景类型"]').trigger('click');await wrapper.findAll('.is-background-picker [role="option"]')[1]!.trigger('click')
  expect(wrapper.get('[aria-label="选择背景类型"]').text()).toContain('透明')
  expect(wrapper.get('[aria-label="选择导出格式"]').text()).toContain('PNG')
  await wrapper.get('[aria-label="选择导出格式"]').trigger('click');await wrapper.findAll('.is-format-picker [role="option"]')[1]!.trigger('click')
  expect(wrapper.get('[aria-label="选择背景类型"]').text()).toContain('自动')
 })
 it('shows starting prices for non-selected lines and disabled status for blocked groups',async()=>{
  fake.list.mockResolvedValue({items:[
    {id:1,name:'线路A',group_id:7,group:{name:'OpenAI分组',platform:'openai',allow_image_generation:true},key:'unit-key-1',secret_available:true,status:'active'},
    {id:2,name:'线路B',group_id:8,group:{name:'Grok分组',platform:'grok',allow_image_generation:true},key:'unit-key-2',secret_available:true,status:'active'},
    {id:3,name:'线路C',group_id:9,group:{name:'禁用分组',platform:'gemini',allow_image_generation:false},key:'unit-key-3',secret_available:true,status:'active'},
  ]})
  fake.plaza.mockResolvedValue({groups:[
    {id:8,name:'Grok分组',platform:'grok',rate_multiplier:1,image_rate_independent:false,image_rate_multiplier:1,peak_rate_enabled:false,models:[{name:'grok-imagine-image',platform:'grok',pricing:{billing_mode:'image',intervals:[{min_tokens:0,tier_label:'1K',per_request_price:0.04}],final_unit_price:true}}]},
  ]})
  wrapper=mount(ImageStudioView,{global:{stubs}});await flushPromises()
  await wrapper.get('[aria-label="选择线路与模型"]').trigger('click')
  const lineTabs=wrapper.findAll('.is-line-list [role="tab"]')
  expect(lineTabs[1]!.text()).toContain('$0.04 / 张起')
  expect(lineTabs[2]!.text()).toContain('分组未启用生图')
 })
 it('attaches a completed image output as a reference in edit mode without sending credentials',async()=>{
  const fetchMock=vi.fn().mockResolvedValue(new Response(new Blob(['img'],{type:'image/png'}),{status:200,headers:{'Content-Type':'image/png'}}))
  vi.stubGlobal('fetch',fetchMock)
  vi.stubGlobal('URL',Object.assign(URL,{createObjectURL:vi.fn(()=>'blob:http://localhost/ref-1'),revokeObjectURL:vi.fn()}))
  wrapper=mount(ImageStudioView,{global:{stubs}});await flushPromises()
  await wrapper.get('[aria-label="生成提示词"]').setValue('red fox');await wrapper.get('[aria-label="生成图片"]').trigger('click')
  await button('确认生成').trigger('click');await flushPromises()
  await button('作为参考图').trigger('click');await flushPromises()
  expect(fetchMock).toHaveBeenCalledWith('https://assets.example/a.png',{credentials:'omit',referrerPolicy:'no-referrer',redirect:'error'})
  expect(wrapper.find('.is-modes button.active').text()).toBe('图像编辑')
  expect(wrapper.findAll('.is-reference')).toHaveLength(1)
 })
 it('hydrates server-saved images after refresh, displays 2h countdown badge, and supports $0.01/day paid extension',async()=>{
  const initialExpiry=new Date(Date.now()+115*60_000).toISOString()
  const extendedExpiry=new Date(Date.now()+(24*60+115)*60_000).toISOString()
  const asset={
   id:'img-asset-42',job_id:'job-saved-1',kind:'image',model:'gpt-image-1',prompt:'golden retriever in snow',
   group_id:7,group_name:'测试分组',params:{size:'1024x1024',output_format:'png',n:1},mime_type:'image/png',size_bytes:4096,
   url:'https://assets.example/signed/img-asset-42.png',created_at:new Date().toISOString(),expires_at:initialExpiry,
   remaining_seconds:6900,extended_days:0,extension_spent:0,extend_price_per_day:0.01,default_retention_hours:2,
  }
  fake.listMedia.mockResolvedValue({items:[asset],image_retention_hours:2,image_extend_price_per_day:0.01,video_retention_hours:12,video_extend_price_per_day:0.1})
  fake.extendMedia.mockResolvedValue({
   asset:{...asset,expires_at:extendedExpiry,extended_days:1,extension_spent:0.01,url:'https://assets.example/signed/img-asset-42-ext.png'},
   charged:0.01,days:1,new_balance:5.24,
  })
  wrapper=mount(ImageStudioView,{global:{stubs}});await flushPromises()
  expect(wrapper.text()).toContain('暂存 2h')
  expect(wrapper.find('.is-job-preview img').attributes('src')).toBe('https://assets.example/signed/img-asset-42.png')
  expect(wrapper.find('.is-retention-badge').text()).toContain('暂存剩余 1小时')
  await button('续期 +1天 ($0.01)').trigger('click');await flushPromises()
  const dialog=wrapper.get('[aria-label="续期保存图片 (+1天)"]')
  expect(dialog.text()).toContain('$0.01')
  expect(dialog.text()).toContain('$5.25')
  await button('确认续期并扣费').trigger('click');await flushPromises()
  expect(fake.extendMedia).toHaveBeenCalledWith('img-asset-42',1)
  expect(wrapper.find('.is-retention-badge').text()).toContain('已续期 · 剩余 1天')
  expect(fake.auth.user?.balance).toBe(5.24)
 })
})
