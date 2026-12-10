import { reactive } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import MediaWorkbenchView from '@/views/user/MediaWorkbenchView.vue'
const fake=vi.hoisted(()=>({auth:{} as {user:{id:number}|null},route:{meta:{mediaKind:'image'}},list:vi.fn(),models:vi.fn(),submit:vi.fn(),poll:vi.fn()}))
vi.mock('vue-router',()=>({useRoute:()=>fake.route}))
vi.mock('@/stores/auth',()=>({useAuthStore:()=>fake.auth}))
vi.mock('@/api/keys',()=>({keysAPI:{list:fake.list,getById:vi.fn()}}))
vi.mock('@/api/studio',()=>({getStudioCatalog:vi.fn().mockRejectedValue(new Error('legacy')),createSeedanceTask:vi.fn(),getSeedanceTask:vi.fn()}))
vi.mock('@/api/imageGeneration',()=>({submitAsyncImageGatewayRequest:fake.submit,submitImageGatewayRequest:vi.fn(),isAsyncImageGatewayUnavailableError:()=>false,pollAsyncImageGatewayTask:fake.poll,isAsyncImageTaskError:()=>false}))
vi.mock('@/api/videoGeneration',()=>({submitVideoGatewayRequest:vi.fn(),getVideoGenerationStatus:vi.fn(),createVideoContentURL:vi.fn()}))
vi.mock('../workbench',async()=>({...await vi.importActual<object>('../workbench'),loadMediaModels:fake.models}))
const stubs={AppLayout:{template:'<main><slot /></main>'},Select:{props:['modelValue','options','disabled','ariaLabel'],emits:['update:modelValue'],template:'<select :value="modelValue" :disabled="disabled" :aria-label="ariaLabel" @change="$emit(\'update:modelValue\', $event.target.value)"><option v-for="option in options" :value="option.value">{{option.label}}</option></select>'},BaseDialog:{props:['show','title'],template:'<section v-if="show" role="dialog" :aria-label="title"><h2>{{title}}</h2><slot /><slot name="footer" /></section>'},Icon:true,PlatformIcon:true,RouterLink:{props:['to'],template:'<a :href="to"><slot /></a>'}}
let wrapper:ReturnType<typeof mount>
beforeEach(()=>{vi.resetAllMocks();localStorage.clear();fake.auth=reactive({user:{id:11}});fake.route=reactive({meta:{mediaKind:'image'}});fake.list.mockResolvedValue({items:[{id:1,name:'测试线路',key:'unit-key',secret_available:true,status:'active'}]});fake.models.mockResolvedValue([{id:'gpt-image-1',family:'openai-image',sizes:['1024x1024'],ratios:[],resolutions:[],maxReferences:5,maxCount:8}]);fake.submit.mockResolvedValue({taskId:'image-1'});fake.poll.mockResolvedValue([{url:'https://assets.example/a.png'}])})
afterEach(()=>wrapper?.unmount())
const button=(text:string)=>wrapper.findAll('button').find(item=>item.text().includes(text))!
describe('media workbench integration',()=>{
 it('renders an honest empty archive, correct routes and no auto-submitted demo job',async()=>{wrapper=mount(MediaWorkbenchView,{global:{stubs}});await flushPromises();expect(wrapper.find('[href="/image"]').exists()).toBe(true);expect(wrapper.find('[href="/video"]').exists()).toBe(true);expect(wrapper.text()).toContain('这里不会放入模拟作品');expect(wrapper.findAll('.mw-job')).toHaveLength(0);expect(fake.submit).not.toHaveBeenCalled()})
 it('requires a second click in the fee confirmation dialog before generation',async()=>{wrapper=mount(MediaWorkbenchView,{global:{stubs}});await flushPromises();await wrapper.get('textarea').setValue('一只小猫');await button('生成图片').trigger('click');expect(wrapper.get('[role="dialog"]').attributes('aria-label')).toBe('确认提交生图任务');expect(wrapper.get('[role="dialog"]').text()).toContain('1 个任务 × 每项 1 张');expect(fake.submit).not.toHaveBeenCalled();await button('确认生成').trigger('click');await flushPromises();expect(fake.submit).toHaveBeenCalledTimes(1);expect(wrapper.findAll('.mw-job')).toHaveLength(1);expect(wrapper.text()).toContain('已完成')})
 it('collapses the panel accessibly and keeps gallery visible',async()=>{wrapper=mount(MediaWorkbenchView,{global:{stubs}});await flushPromises();await button('收起').trigger('click');expect(wrapper.get('[aria-controls="media-composer-body"]').attributes('aria-expanded')).toBe('false');expect(wrapper.get('#media-composer-body').attributes('inert')).toBeDefined();expect(wrapper.find('.mw-gallery').exists()).toBe(true)})
 it('explains unsupported tools and account-local history instead of claiming a full upstream clone',async()=>{wrapper=mount(MediaWorkbenchView,{global:{stubs}});await flushPromises();await button('调用与计费说明').trigger('click');expect(wrapper.get('[role="dialog"]').text()).toContain('音频参考');expect(wrapper.get('[role="dialog"]').text()).toContain('只保存在当前浏览器')})
 it('shows video-only parameters and no fake available model when the directory is empty',async()=>{fake.route.meta.mediaKind='video';fake.models.mockResolvedValue([]);wrapper=mount(MediaWorkbenchView,{global:{stubs}});await flushPromises();expect(wrapper.text()).toContain('视频权限');expect(wrapper.find('[aria-label="视频时长"]').exists()).toBe(true);expect(wrapper.find('[aria-label="画质"]').exists()).toBe(false);expect(button('生成视频').attributes('disabled')).toBeDefined();expect(fake.submit).not.toHaveBeenCalled()})
})

