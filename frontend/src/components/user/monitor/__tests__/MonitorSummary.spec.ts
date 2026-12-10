import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import MonitorSummary from '../MonitorSummary.vue'
describe('integrated monitor summary', () => {
 it('keeps signal, controls and all four statistics in one paper frame', () => {
  const w=mount(MonitorSummary,{props:{total:10,healthy:9,abnormal:1,availability:87.71},slots:{controls:'<button>刷新</button>'}})
  expect(w.get('h2').text()).toBe('部分异常')
  expect(w.get('[data-testid="monitor-total"]').text()).toBe('10')
  expect(w.get('[data-testid="monitor-availability"]').text()).toBe('87.71%')
  expect(w.find('.studio-monitor-summary__signal .studio-monitor-signal').exists()).toBe(true)
  expect(w.find('.studio-monitor-summary__controls button').exists()).toBe(true)
 })
 it('does not invent availability or mark unknown monitors as healthy',()=>{
  const w=mount(MonitorSummary,{props:{total:3,healthy:0,abnormal:0,unknown:3,availability:null}})
  expect(w.get('h2').text()).toBe('等待采样')
  expect(w.get('[data-testid="monitor-availability"]').text()).toBe('—')
  expect(w.find('.studio-monitor-signal__scanner').exists()).toBe(false)
 })
 it('labels the backend-supported availability range honestly',()=>{
  const w=mount(MonitorSummary,{props:{total:1,healthy:1,abnormal:0,availability:98,rangeLabel:'24 小时'}})
  expect(w.text()).toContain('平均 24 小时可用率')
  expect(w.text()).not.toContain('7 天')
 })
})
