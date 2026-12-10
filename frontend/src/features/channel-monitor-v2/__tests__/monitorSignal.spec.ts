import { describe, expect, it } from 'vitest'
import { monitorSignalState } from '../monitorSignal'
import type { MonitorMatrixRow, MonitorMetric } from '@/api/channelMonitorV2'
const row = (data: Partial<MonitorMatrixRow>) => ({ metrics: {request_count:0}, health:{overall:'unknown'}, buckets:[], ...data } as MonitorMatrixRow)
describe('decorative signal data gate',()=>{
 it('does not animate an empty matrix or mark unknown as an outage',()=>{
  expect(monitorSignalState([])).toEqual({active:false,warning:false})
  expect(monitorSignalState([row({})])).toEqual({active:false,warning:false})
 })
 it('uses actual aggregate traffic',()=>{
  expect(monitorSignalState([], {request_count:4} as MonitorMetric)).toEqual({active:true,warning:false})
 })
 it('uses recent evidence even when selected-range traffic is empty',()=>{
  const r=row({recent_requests:[{}] as MonitorMatrixRow['recent_requests']})
  expect(monitorSignalState([r]).active).toBe(true)
 })
 it('keeps explicit warning state without fabricating availability',()=>{
  const r=row({health:{overall:'critical'} as MonitorMatrixRow['health'],recent_requests:[{}] as MonitorMatrixRow['recent_requests']})
  expect(monitorSignalState([r])).toEqual({active:true,warning:true})
  expect(r.metrics.request_count).toBe(0)
 })
})
