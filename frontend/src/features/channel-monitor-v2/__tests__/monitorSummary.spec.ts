import { describe, it, expect } from 'vitest'
import type { MonitorMatrixRow } from '@/api/channelMonitorV2'
import { summarizeMonitorRows, monitorRowHealth } from '../monitorSummary'
function row(group_id=1,error_rate=0,has_samples=true):MonitorMatrixRow {
 return {platform:'openai',group_id,buckets:[],metrics:{has_samples,request_count:has_samples?10:0,error_rate},health:{overall:has_samples?'healthy':'unknown'}} as MonitorMatrixRow
}
describe('data-derived monitor summary',()=>{
 it('calculates a mean from seven-day rows, not the selected short window',()=>{
  const a=row(1,.8),b=row(2,.7);b.health.overall='critical'
  const s=summarizeMonitorRows([a,b],[row(1,.1),row(2,.2)])
  expect(s.total).toBe(2);expect(s.healthy).toBe(1);expect(s.abnormal).toBe(1)
  expect(s.availability).toBe(85)
  expect(s.availabilityByGroup['openai:1']).toBe(90)
 })
 it('excludes empty, NaN and out-of-domain rates instead of reporting 100%',()=>{
  const s=summarizeMonitorRows([row(1,0,false)],[row(1,0,false),row(2,NaN),row(3,1.2)])
  expect(s.unknown).toBe(1);expect(s.healthy).toBe(0);expect(s.availability).toBeNull()
 })
 it('uses the newest sampled health if the selected short range has no traffic',()=>{
  const r=row(1,0,false)
  r.sample_buckets=[{bucket_start:'2026-11-26T05:00:00Z',metrics:row().metrics,health:{overall:'critical'}}] as MonitorMatrixRow['buckets']
  expect(monitorRowHealth(r)).toBe('critical')
 })
 it('counts no configured rows as zero, not the reference screenshot number',()=>{
  expect(summarizeMonitorRows([])).toMatchObject({total:0,healthy:0,abnormal:0,unknown:0,availability:null})
 })
})
