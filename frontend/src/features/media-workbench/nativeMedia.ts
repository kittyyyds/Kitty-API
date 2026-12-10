import { buildGatewayUrl } from '@/api/url'
import { studioMediaAuth, studioMediaUrl } from '@/api/studio'
import { safeMediaURL, validateReferences, type MediaModel } from './workbench'

function checkAbort(signal?: AbortSignal) {
  if (signal?.aborted) throw new DOMException('Aborted', 'AbortError')
}
export async function fileDataURL(file: File, signal?: AbortSignal): Promise<string> {
  checkAbort(signal)
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    const abort = () => { reader.abort(); reject(new DOMException('Aborted', 'AbortError')) }
    const clean = () => signal?.removeEventListener('abort', abort)
    reader.onload = () => { clean(); resolve(String(reader.result)) }
    reader.onerror = () => { clean(); reject(new Error('无法读取参考图片，请重新选择。')) }
    reader.onabort = () => { clean(); reject(new DOMException('Aborted', 'AbortError')) }
    signal?.addEventListener('abort', abort, { once: true })
    reader.readAsDataURL(file)
  })
}
async function post(secret: string, path: string, body: unknown, signal?: AbortSignal, studioGroupId?: number | null) {
  const useStudio = !!(studioGroupId && studioGroupId > 0)
  if (!useStudio && !secret) throw new Error('请先配置调用线路。')
  checkAbort(signal)
  const auth = useStudio
    ? studioMediaAuth(secret, studioGroupId)
    : { headers: { Authorization: `Bearer ${secret}` }, credentials: 'omit' as RequestCredentials }
  const url = useStudio ? studioMediaUrl(path, studioGroupId) : buildGatewayUrl(path)
  // A paid POST is issued exactly once, never retried after a lost response.
  const response = await fetch(url, { method: 'POST', headers: {
    ...auth.headers, 'Content-Type': 'application/json',
  }, body: JSON.stringify(body), signal, credentials: auth.credentials, cache: 'no-store', redirect: 'error' })
  let data: any
  try { data = await response.json() } catch { throw new Error(`接口返回了无效内容（HTTP ${response.status}）。`) }
  if (!response.ok) throw new Error(typeof data?.error?.message === 'string' ? data.error.message : `请求失败（HTTP ${response.status}）。`)
  checkAbort(signal)
  return data
}
async function inlineParts(files: File[], signal?: AbortSignal) {
  return Promise.all(files.map(async file => {
    const url = await fileDataURL(file, signal)
    return { inlineData: { mimeType: file.type, data: url.slice(url.indexOf(',') + 1) } }
  }))
}
export async function submitGeminiImage(secret: string, model: MediaModel, prompt: string,
  options: { references: File[]; resolution: string; ratio: string; signal?: AbortSignal; studioGroupId?: number | null }): Promise<string[]> {
  if (model.family !== 'gemini-image') throw new Error('此模型不支持 Gemini 生图。')
  validateReferences(options.references, model.maxReferences)
  if (!model.resolutions.includes(options.resolution) || !model.ratios.includes(options.ratio)) throw new Error('不支持的图片规格。')
  const parts = [{ text: prompt }, ...await inlineParts(options.references, options.signal)]
  const data = await post(secret, `/v1beta/models/${encodeURIComponent(model.id)}:generateContent`, {
    contents: [{ role: 'user', parts }], generationConfig: {
      responseModalities: ['TEXT', 'IMAGE'], imageConfig: { aspectRatio: options.ratio,
        ...(!/^gemini-2\.5/i.test(model.id) ? { imageSize: options.resolution } : {}) },
    },
  }, options.signal, options.studioGroupId)
  const outputs: string[] = []
  for (const candidate of Array.isArray(data?.candidates) ? data.candidates : []) {
    for (const part of Array.isArray(candidate?.content?.parts) ? candidate.content.parts : []) {
      const inline = part?.inlineData ?? part?.inline_data
      const mime = inline?.mimeType ?? inline?.mime_type
      if (typeof inline?.data !== 'string' || !/^image\/(png|jpeg|webp)$/i.test(mime)) continue
      const url = safeMediaURL(`data:${mime};base64,${inline.data}`)
      if (url) outputs.push(url)
    }
  }
  if (!outputs.length) throw new Error('模型未返回图片，可能受到内容限制。请先核对使用记录，不要重复提交。')
  return outputs
}
const describeInstruction = '请将这张图片转写为可用于图像生成的详细中文提示词。准确描述主体、动作、构图、镜头、光线、颜色、材质、背景与风格。不推测人物身份，不编造画面中没有的内容。只输出可直接使用的提示词。'
export async function describeImage(secret: string, model: MediaModel, file: File, signal?: AbortSignal, studioGroupId?: number | null): Promise<string> {
  validateReferences([file], 1)
  let text = ''
  if (model.family === 'gemini-vision') {
    const data = await post(secret, `/v1beta/models/${encodeURIComponent(model.id)}:generateContent`, {
      contents: [{ role: 'user', parts: [{ text: describeInstruction }, ...await inlineParts([file], signal)] }],
      generationConfig: { maxOutputTokens: 2048 },
    }, signal, studioGroupId)
    text = (data?.candidates?.[0]?.content?.parts ?? []).map((part: any) => typeof part?.text === 'string' ? part.text : '').join('\n')
  } else if (model.family === 'openai-vision') {
    const data = await post(secret, '/v1/chat/completions', { model: model.id, stream: false, max_completion_tokens: 2048,
      messages: [{ role: 'user', content: [{ type: 'text', text: describeInstruction },
        { type: 'image_url', image_url: { url: await fileDataURL(file, signal) } }] }],
    }, signal, studioGroupId)
    const content = data?.choices?.[0]?.message?.content
    text = typeof content === 'string' ? content : Array.isArray(content) ? content.map(part => typeof part?.text === 'string' ? part.text : '').join('\n') : ''
  } else throw new Error('当前线路没有已适配的视觉读图模型。')
  if (!text.trim()) throw new Error('模型没有返回描述，请先核对使用记录。')
  return text.trim().slice(0, 16000)
}
