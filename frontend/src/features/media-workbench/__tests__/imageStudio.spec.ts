import { describe, expect, it } from 'vitest'
import type { ApiKey } from '@/types'
import type { MediaPriceEntry } from '@/components/modelPlaza/mediaPricing'
import { normalizeModels } from '../workbench'
import { aspectForSize, modelName, modelVariants, studioLines, unitPrice } from '../imageStudio'
describe('studio catalog presentation',()=>{
 it('identifies native image and vision models separately without inventing MJ aliases',()=>{
  const result=normalizeModels(['gemini-3-pro-image-preview','gemini-3.1-flash-image-preview','gemini-2.5-flash-image','gemini-2.5-flash','gpt-4o','midjourney','nano-banana','gemini-live-audio'].map(id=>({id})),'image')
  expect(result.filter(m=>m.family==='gemini-image')).toHaveLength(3);expect(result.filter(m=>m.operation==='describe')).toHaveLength(2)
  expect(modelName(result[0]!)).toBe('Nano Banana Pro');expect(modelVariants(result[0]!).map(v=>v.value)).toEqual(['1K','2K','4K']);expect(modelVariants(result[2]!).map(v=>v.value)).toEqual(['1K'])
 })
 it('deduplicates the same group, but never pretends a multi-group key is a fixed line',()=>{
  const keys=[{id:1,name:'a',group_id:7,group:{name:'图片线路'}},{id:2,name:'b',group_id:7},{id:3,name:'auto',group_id:7,group_ids:[7,8]}] as ApiKey[]
  const lines=studioLines(keys);expect(lines).toHaveLength(2);expect(lines[0]?.name).toBe('图片线路');expect(lines[1]).toMatchObject({name:'auto',groupId:null,automatic:true})
 })
 it('does not leak another group quote, take a dynamic price as fixed or pick the cheapest conflicting price',()=>{
  const entry={id:'gpt-image-1',group:{id:7},status:'priced',variableTimePrice:false,pricingConflict:false,tiers:[{name:'1K',price:.1,period:''},{name:'2K',price:.2,period:''}]} as MediaPriceEntry
  expect(unitPrice([entry],7,'gpt-image-1','1K')).toBe(.1);expect(unitPrice([entry],8,'gpt-image-1','1K')).toBeNull();expect(unitPrice([entry],7,'gpt-image-1','4K')).toBeNull();expect(unitPrice([{...entry,variableTimePrice:true}],7,'gpt-image-1','1K')).toBeNull();expect(unitPrice([{...entry,pricingConflict:true}],7,'gpt-image-1','1K')).toBeNull()
 })
 it('renders exact native size ratios, not a fake 4K size for a 1K model',()=>{expect(aspectForSize('1024x1024')).toBe('1:1');expect(aspectForSize('1536x1024')).toBe('3:2');expect(aspectForSize('1024x1536')).toBe('2:3')})
})
