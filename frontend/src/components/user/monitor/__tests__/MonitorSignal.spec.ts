import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import MonitorSignal from '../MonitorSignal.vue'

describe('illustrative monitor signal', () => {
 it('scans an illustrative line, separate from measured monitoring history', () => {
  const wrapper=mount(MonitorSignal)
  expect(wrapper.attributes('aria-hidden')).toBe('true')
  expect(wrapper.find('.studio-monitor-signal__scanner').exists()).toBe(true)
  wrapper.unmount()
 })
 it('does not imply live activity when no data is available', () => {
  const wrapper=mount(MonitorSignal,{props:{active:false,warning:true}})
  expect(wrapper.find('.studio-monitor-signal__scanner').exists()).toBe(false)
  expect(wrapper.classes()).toContain('is-empty')
  expect(wrapper.classes()).toContain('is-warning')
  wrapper.unmount()
 })
})
