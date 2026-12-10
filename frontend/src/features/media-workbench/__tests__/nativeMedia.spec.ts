import { afterEach, describe, expect, it, vi } from 'vitest'
import { describeImage, submitGeminiImage } from '../nativeMedia'
import { normalizeModels, type MediaModel } from '../workbench'
const image=()=>normalizeModels([{id:'gemini-3-pro-image-preview'}],'image')[0]!
const vision:MediaModel={id:'gpt-4.1',family:'openai-vision',operation:'describe',ratios:[],sizes:[],resolutions:[],maxCount:1,maxReferences:1}
const file=()=>new File(['test'],'ref.png',{type:'image/png'})
afterEach(()=>vi.unstubAllGlobals())
describe('native media adapters',()=>{
 it('sends the native Gemini model/ratio/tier and safely extracts raster data',async()=>{
  const request=vi.fn().mockResolvedValue(new Response(JSON.stringify({candidates:[{content:{parts:[{inlineData:{mimeType:'image/png',data:'YQ=='}},{inlineData:{mimeType:'image/svg+xml',data:'YQ=='}}]}}]})));vi.stubGlobal('fetch',request)
  expect(await submitGeminiImage('secret',image(),'cat',{references:[],resolution:'4K',ratio:'1:1'})).toEqual(['data:image/png;base64,YQ=='])
  expect(request).toHaveBeenCalledTimes(1);expect(request.mock.calls[0]?.[0]).toMatch(/\/v1beta\/models\/gemini-3-pro-image-preview:generateContent$/)
  const options=request.mock.calls[0]?.[1];expect(options).toMatchObject({credentials:'omit',redirect:'error',cache:'no-store'});expect(JSON.parse(options.body)).toMatchObject({generationConfig:{responseModalities:['TEXT','IMAGE'],imageConfig:{aspectRatio:'1:1',imageSize:'4K'}}})
 })
 it('does not retry or cross-route a failed/unknown native paid request',async()=>{
  const request=vi.fn().mockRejectedValue(new Error('network'));vi.stubGlobal('fetch',request);await expect(submitGeminiImage('secret',image(),'cat',{references:[],resolution:'2K',ratio:'1:1'})).rejects.toThrow('network');expect(request).toHaveBeenCalledTimes(1)
 })
 it('rejects invalid tiers before a POST and honours an already aborted signal',async()=>{
  const request=vi.fn();vi.stubGlobal('fetch',request);await expect(submitGeminiImage('secret',image(),'cat',{references:[],resolution:'8K',ratio:'1:1'})).rejects.toThrow('规格')
  const controller=new AbortController();controller.abort();await expect(submitGeminiImage('secret',image(),'cat',{references:[],resolution:'1K',ratio:'1:1',signal:controller.signal})).rejects.toThrow();expect(request).not.toHaveBeenCalled()
 })
 it('sends one image to OpenAI vision, not to an MJ or another site endpoint',async()=>{
  const request=vi.fn().mockResolvedValue(new Response(JSON.stringify({choices:[{message:{content:'一只橘猫'}}]})));vi.stubGlobal('fetch',request);expect(await describeImage('secret',vision,file())).toBe('一只橘猫')
  expect(request).toHaveBeenCalledTimes(1);expect(request.mock.calls[0]?.[0]).toMatch(/\/v1\/chat\/completions$/)
  expect(JSON.parse(request.mock.calls[0]?.[1].body).messages[0].content[1].image_url.url).toMatch(/^data:image\/png;base64,/)
 })
 it('uses Gemini vision text output without requesting IMAGE modality',async()=>{
  const request=vi.fn().mockResolvedValue(new Response(JSON.stringify({candidates:[{content:{parts:[{text:'一幅水彩画'}]}}]})));vi.stubGlobal('fetch',request);expect(await describeImage('secret',{...vision,id:'gemini-2.5-flash',family:'gemini-vision'},file())).toBe('一幅水彩画')
  expect(JSON.parse(request.mock.calls[0]?.[1].body).generationConfig.responseModalities).toBeUndefined()
 })
 it('rejects a non-image file and empty model output without fabricating a result',async()=>{
  const request=vi.fn().mockResolvedValue(new Response(JSON.stringify({choices:[]})));vi.stubGlobal('fetch',request)
  await expect(describeImage('secret',vision,new File(['x'],'bad.svg',{type:'image/svg+xml'}))).rejects.toThrow('PNG');expect(request).not.toHaveBeenCalled()
  await expect(describeImage('secret',vision,file())).rejects.toThrow('没有返回描述');expect(request).toHaveBeenCalledTimes(1)
 })
})
