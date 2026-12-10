import { describe,it,expect } from 'vitest'
import { mount } from '@vue/test-utils'
import BrandProviderIcon from '../BrandProviderIcon.vue'
import PlatformIcon from '../PlatformIcon.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
describe('original brand geometry and colors',()=>{
 it('keeps Claude orange and ChatGPT green independent of inherited theme color',()=>{
  expect(mount(BrandProviderIcon,{props:{provider:'anthropic'}}).get('path').attributes('fill')).toBe('#D97757')
  expect(mount(BrandProviderIcon,{props:{provider:'openai'}}).get('path').attributes('fill')).toBe('#10A37F')
 })
 it('renders the multicolor Gemini layers with collision-free gradient ids',()=>{
  const parent=mount({components:{BrandProviderIcon},template:'<div><BrandProviderIcon provider="gemini"/><BrandProviderIcon provider="gemini"/></div>'})
  const [a,b]=parent.findAllComponents(BrandProviderIcon)
  expect(a.findAll('linearGradient')).toHaveLength(3)
  expect(a.get('path').attributes('fill')).toBe('#3186FF')
  expect(a.get('linearGradient').attributes('id')).not.toBe(b.get('linearGradient').attributes('id'))
 })
 it('preserves official brand colors for DeepSeek, Grok, Kimi, Zhipu, MiniMax, and other platforms',()=>{
  expect(mount(BrandProviderIcon,{props:{provider:'deepseek'}}).get('path').attributes('fill')).toBe('#4D6BFE')
  expect(mount(BrandProviderIcon,{props:{provider:'grok'}}).get('path').attributes('fill')).toContain('--studio-brand-mono')
  expect(mount(BrandProviderIcon,{props:{provider:'zhipu'}}).get('path').attributes('fill')).toBe('#3859FF')
  expect(mount(BrandProviderIcon,{props:{provider:'antigravity'}}).get('path').attributes('fill')).toBe('#9333EA')
  expect(mount(BrandProviderIcon,{props:{provider:'opencode_go'}}).get('path').attributes('fill')).toBe('#D97706')
  expect(mount(BrandProviderIcon,{props:{provider:'cline'}}).get('path').attributes('fill')).toBe('#9F58FA')
  const kimiPaths=mount(BrandProviderIcon,{props:{provider:'kimi'}}).findAll('path')
  expect(kimiPaths).toHaveLength(2)
  expect(kimiPaths[0].attributes('fill')).toBe('#027AFF')
  expect(kimiPaths[1].attributes('fill')).toContain('--studio-brand-mono')
  const mm=mount(BrandProviderIcon,{props:{provider:'minimax'}})
  expect(mm.findAll('linearGradient')).toHaveLength(1)
  expect(mm.get('path').attributes('fill')).toMatch(/^url\(#brand-.*-minimax\)$/)
 })
 it('delegates DeepSeek and Grok through ProviderIcon and PlatformIcon',()=>{
  expect(mount(ProviderIcon,{props:{provider:'deepseek'}}).findComponent(BrandProviderIcon).exists()).toBe(true)
  expect(mount(ProviderIcon,{props:{provider:'grok'}}).findComponent(BrandProviderIcon).exists()).toBe(true)
  expect(mount(PlatformIcon,{props:{platform:'deepseek'}}).findComponent(BrandProviderIcon).exists()).toBe(true)
  expect(mount(PlatformIcon,{props:{platform:'grok'}}).findComponent(BrandProviderIcon).exists()).toBe(true)
 })
})
