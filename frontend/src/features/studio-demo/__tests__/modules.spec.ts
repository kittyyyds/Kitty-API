import { describe,expect,it } from 'vitest'
import { createModuleFixtures } from '../modules'
describe('optional module fixtures',()=>{
  it('does not fabricate unrelated server endpoints',()=>{expect(createModuleFixtures()('/admin/users',{})).toBeUndefined()})
  it('filters video status and keeps statistics consistent',()=>{
    const read=createModuleFixtures(); const page=read('/video-tasks',{status:'completed'}) as {items:unknown[]}
    const stats=read('/video-tasks/stats',{status:'completed'}) as {total:number;succeeded:number;actual_cost:number}
    expect(page.items).toHaveLength(2);expect(stats.total).toBe(page.items.length);expect(stats.succeeded).toBe(2);expect(stats.actual_cost).toBe(1.6)
  })
  it('offers real populated detection type contracts',()=>{
    const read=createModuleFixtures();expect(read('/admin/scheduled-test-definitions',{})).toHaveLength(2);expect(read('/admin/test-plans',{})).toHaveLength(1)
  })
  it('provides read-only connection examples without credentials',()=>{
    const read=createModuleFixtures()
    expect(read('/gpt-direct/config',{})).toMatchObject({enabled:true,purchase_url:''})
    expect(read('/user/mcp/config',{})).toEqual({resource:'http://localhost:3005/mcp'})
    expect(read('/user/mcp/grants',{})).toEqual([expect.objectContaining({read_only:true,scope:'user'})])
  })
  it('filters the explicit simulated error ledger and provides matching detail',()=>{
    const read=createModuleFixtures()
    const page=read('/admin/ops/errors',{model:'gpt-5.4',status_codes:'429'}) as {items:{id:number}[];total:number}
    expect(page.total).toBe(1)
    expect(read(`/admin/ops/errors/${page.items[0].id}`,{})).toMatchObject({model:'gpt-5.4',status_code:429})
    expect(read('/admin/ops/errors/123',{})).toBeUndefined()
    expect(read('/admin/ops/errors',{q:'not a demo error'})).toMatchObject({total:0})
  })
  it('shows local-only test result and voting fixtures without sending upstream checks',()=>{
    const read=createModuleFixtures()
    expect(read('/user/test-results',{limit:3})).toMatchObject([expect.objectContaining({status:'success',model_id:'claude-sonnet-4-6'}),expect.objectContaining({status:'success',model_id:'gpt-5.4'}),expect.objectContaining({status:'failed',model_id:'gemini-2.5-pro'})])
    expect(read('/user/test-votes',{})).toHaveLength(2)
    expect(read('/user/test-results/98031/history',{})).toMatchObject({items:[expect.objectContaining({id:98031})]})
  })
  it('never grants IP-release ability in the read-only preview',()=>{
    const p=createModuleFixtures()('/admin/settings/ip-audit',{}) as {items:{can_release:boolean}[];unrestricted:boolean}
    expect(p.unrestricted).toBe(false);expect(p.items.every(r=>!r.can_release)).toBe(true)
  })
})
