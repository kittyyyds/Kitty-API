import type { TestType, TestPlan, PromoCode } from '@/types'
import type { VideoTaskSummary, VideoTaskMetrics } from '@/api/videoTasks'
import type { VideoRuntimeSettings, VideoCatalog } from '@/api/admin/videoUpstream'
import type { ImageAdminState } from '@/api/admin/imageUpstream'
import type { AuditPage } from '@/features/ip-audit/api'
import { paginate } from './fixtures'
import type { GPTDirectConfig } from '@/api/gptDirect'
import type { MCPGrant } from '@/api/mcp'
import type { OpsErrorDetail } from '@/api/admin/ops'
import type { TestResult, TestVoteResult } from '@/types'

/** Read-only simulation for optional endpoints absent from this local backend. */
export function createModuleFixtures(now = Date.now()) {
  const at = (minutes: number) => new Date(now + minutes * 60000).toISOString()
  const definitions: TestType[] = [
    { id:901, name:'逻辑推理与一致性', key:'studio-reasoning', output_kind:'number', prompt:'本地演示，不会发送上游请求。', enabled:true, sort_order:1 },
    { id:902, name:'代码生成与指令遵循', key:'studio-code', output_kind:'text', prompt:'本地演示代码评测。', enabled:true, sort_order:2 },
  ]
  const plans: TestPlan[] = [{ id:901, name:'旗舰线路 · 日常巡检', group_ids:[1,3], model_ids:['claude-sonnet-4-6','gpt-5.4'],
    test_definition_ids:[901,902], test_definitions:definitions, enabled:true, cron_expression:'0 * * * *', target_mode:'group', last_run_at:at(-15), next_run_at:at(45), max_results:50 }]
  const videos: VideoTaskSummary[] = ['completed','processing','failed','completed'].map((status,i)=>({
    id:String(9801+i), task_id:`studio-video-${9801+i}`, user_id:1, api_key_id:2, group_id:3, key_name:'Studio 多模态创作',
    group_name:'创作工作室 · 演示', model:i%2?'veo-3.1':'sora-2', status, resolution:'1080p', seconds:8,
    usage_id:status==='completed'?9801+i:null, actual_cost:status==='completed'?0.8:null, billed:status==='completed',
    usage_recorded:status==='completed', billing_state:status==='completed'?'settled':'pending', hold_amount:status==='processing'?0.8:0,
    created_at:at(-30-i*20),updated_at:at(-10-i*20) }))
  const promos: PromoCode[] = [{id:901,code:'KITTY-STUDIO-DEMO',bonus_amount:5,max_uses:200,used_count:36,status:'active',expires_at:at(43200),notes:'本地模拟活动，不可用于真实站点',created_at:at(-1440),updated_at:at(-30)}]
  const videoSettings: VideoRuntimeSettings = {auto_sync:false,follow_increase:true,follow_decrease:true,interval_seconds:3600,
    markup:{output_per_second:1.2,reference_per_second:1.2,per_request:1.2},reference_retention_hours:24,max_concurrent_tasks:4,reference_user_mb:100,reference_total_mb:1000}
  const videoCatalog: VideoCatalog = {version:'studio-demo',last_attempt:at(-20),last_success:at(-20),last_error:'',changes:[],models:{
    'sora-2':{model:'sora-2',billing_mode:'video',unit_price:0.1,reference_per_second:0},
    'veo-3.1':{model:'veo-3.1',billing_mode:'video',unit_price:0.15,reference_per_second:0}}}
  const image: ImageAdminState = {settings:{auto_sync:false,auto_import_account_models:false,follow_increase:true,follow_decrease:true,interval_seconds:3600,markup:1.2},catalog:{version:'studio-demo',last_attempt:at(-20),last_success:at(-20),last_error:'',models:{'gpt-image-1':{model:'gpt-image-1',unit_price:0.08,description:'本地模拟图像模型',billing_mode:'per_request'}}},groups:[]}
  const audit: AuditPage = {items:[{id:'studio-ip-1',source:'manual',network:'192.0.2.24',scope:'ip',reason:'manual',state:'active',effective:'blocked',duration:'temporary',manual:true,can_release:false,started_at:Math.floor(now/1000)-3600,expires_at:Math.floor(now/1000)+3600,count:24,threshold:20}],sources:[{id:'manual',scope:'ip',storage:'local-demo',enumeration:'complete',can_release:false}],has_more:false,next_cursor:0,unrestricted:false}
  const directConfig: GPTDirectConfig = {enabled:true,purchase_url:'',button_text:'演示兑换流程',description:'本地只读预览，不会联系充值服务；请勿输入真实兑换码、账号或 Session。',support_url:'本地演示环境',lottery_reward_enabled:false,lottery_chances:0,receipt_scope:'kitty-studio-demo'}
  const grants: MCPGrant[] = [{id:'studio-readonly-grant',client_id:'studio-client',client_name:'Kitty Studio · 只读示例',scope:'user',read_only:true,created_at:at(-1440),expires_at:at(43200),last_used_at:at(-5),revoked_at:null,invalidated:false}]
  const testResults: TestResult[] = [
    {id:98031,plan_id:901,test_definition_id:901,test_key:'studio-reasoning',plan_name:'旗舰线路 · 日常巡检',test_name:'逻辑推理与一致性',test_order:0,plan_order:0,group_id:1,group_order:0,group_name:'Claude Max 旗舰直连',account_id:1,account_name:'本地演示账号池 A',model_id:'claude-sonnet-4-6',reasoning_effort:'high',status:'success',quality_verdict:'pass',output_kind:'number',output_numeric:21,latency_ms:1080,created_at:at(-8),finished_at:at(-8)},
    {id:98032,plan_id:901,test_definition_id:902,test_key:'studio-code',plan_name:'旗舰线路 · 日常巡检',test_name:'代码生成与指令遵循',test_order:1,plan_order:0,group_id:3,group_order:1,group_name:'OpenAI Responses 旗舰池',account_id:2,account_name:'本地演示账号池 B',model_id:'gpt-5.4',reasoning_effort:'high',status:'success',quality_verdict:'pass',output_kind:'text',response_text:'本条是 Kitty Studio 本地模拟结果，不会连接上游。',latency_ms:1420,created_at:at(-18),finished_at:at(-18)},
    {id:98033,plan_id:901,test_definition_id:901,test_key:'studio-reasoning',plan_name:'旗舰线路 · 日常巡检',test_name:'逻辑推理与一致性',test_order:0,plan_order:0,group_id:4,group_order:2,group_name:'Gemini 2.5 极速多模态',account_id:3,account_name:'本地演示账号池 C',model_id:'gemini-2.5-pro',reasoning_effort:'high',status:'failed',quality_verdict:'fail',output_kind:'number',output_numeric:19,error_message:'本地演示：答案不一致，非实际推理请求。',latency_ms:1960,created_at:at(-31),finished_at:at(-31)},
  ]
  const testVotes: TestVoteResult[] = testResults.slice(0,2).map(result=>({result,voting:{enabled:true,open:true,pass_count:3,fail_count:0,reject_above:2,pass_at_least:2,reference_answer:'21',account_paused:false}}))
  const errors: OpsErrorDetail[] = [429,502,408].map((status,i)=>({id:99001+i,created_at:at(-5-i*12),phase:'upstream',type:i===0?'rate_limit':'upstream_error',error_owner:'provider',error_source:'upstream_http',severity:'warning',status_code:status,platform:['openai','anthropic','gemini'][i],model:['gpt-5.4','claude-sonnet-4-6','gemini-2.5-pro'][i],resolved:i===1,client_request_id:`studio-client-${i}`,request_id:`studio-request-${i}`,message:['本地模拟：上游限流，已转备用线路','本地模拟：上游短暂不可用','本地模拟：请求超时'][i],user_id:1,user_email:'studio@kitty.local',api_key_id:2,api_key_name:'Studio 演示密钥',account_id:1,account_name:'本地演示账号池',group_id:i+1,group_name:'Studio 模拟线路',request_path:'/v1/responses',stream:true,error_body:'{"demo":true,"message":"Read-only Studio example"}',is_business_limited:false}))
  function filteredVideos(params: Record<string,unknown>) {return videos.filter(v=>(!params.status||v.status===params.status)&&(!params.model||v.model===params.model))}
  function metrics(rows:VideoTaskSummary[]):VideoTaskMetrics {
    const succeeded=rows.filter(v=>v.status==='completed').length
    return {total:rows.length,succeeded,failed:rows.filter(v=>v.status==='failed').length,in_progress:rows.filter(v=>v.status==='processing').length,needs_review:0,success_rate:rows.length?succeeded/rows.length*100:null,successful_seconds:succeeded*8,actual_cost:succeeded*0.8,unreconciled:0,average_completion_seconds:succeeded?85:null}
  }
  return (path:string,params:Record<string,unknown>):unknown=>{
    if(path==='/gpt-direct/config') return directConfig
    if(path==='/user/mcp/config') return {resource:'http://localhost:3005/mcp'}
    if(path==='/user/mcp/grants') return grants
    if(path==='/admin/ops/errors') return paginate(errors.filter(e=>(!params.model||e.model===params.model)&&(!params.status_codes||String(params.status_codes).split(',').includes(String(e.status_code)))&&(!params.q||(e.message+e.request_id).toLowerCase().includes(String(params.q).toLowerCase()))&&(!params.user_id||e.user_id===Number(params.user_id))&&(!params.group_id||e.group_id===Number(params.group_id))&&(!params.api_key_id||e.api_key_id===Number(params.api_key_id))&&(!params.account_id||e.account_id===Number(params.account_id))&&(!params.phase||e.phase===params.phase)&&(!params.category||e.type===params.category)&&(!params.start_time||e.created_at>=String(params.start_time))&&(!params.end_time||e.created_at<=String(params.end_time))),params)
    const errorID = path.match(/^\/admin\/ops\/errors\/(9900[1-3])$/)?.[1]
    if(errorID) return errors.find(e=>e.id===Number(errorID))
    if(path==='/user/test-results') return testResults.slice(0,Math.max(1,Number(params.limit)||3))
    if(path==='/user/test-votes') return testVotes
    const testHistoryID=path.match(/^\/user\/test-results\/(9803[1-3])\/history$/)?.[1]
    if(testHistoryID) return {items:testResults.filter(result=>result.id===Number(testHistoryID)),next_before_id:undefined}
    if(path==='/admin/test-reviews') return []
    if(path==='/admin/test-plans/901/results') return testResults
    if(path==='/admin/scheduled-test-definitions') return definitions
    if(path==='/admin/test-plans') return plans
    if(path==='/admin/promo-codes') return paginate(promos.filter(p=>!params.status||p.status===params.status),params)
    if(path==='/admin/video-upstream') return {settings:videoSettings,catalog:videoCatalog}
    if(path==='/admin/image-upstream') return image
    if(path==='/admin/settings/ip-audit') return audit
    if(['/video-tasks','/admin/video-tasks'].includes(path)) return {...paginate(filteredVideos(params),params),has_more:false}
    if(['/video-tasks/stats','/admin/video-tasks/stats'].includes(path)) {
      const rows=filteredVideos(params)
      return {...metrics(rows),models:[...new Set(rows.map(v=>v.model))].map(model=>({model,...metrics(rows.filter(v=>v.model===model))})),start_at:at(-1440),end_at:at(0)}
    }
    return undefined
  }
}
