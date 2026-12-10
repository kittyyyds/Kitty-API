import { afterEach,beforeEach,describe,it,expect,vi } from 'vitest'
import { mount,flushPromises } from '@vue/test-utils'
import { useVisiblePolling } from '../useVisiblePolling'
const views:ReturnType<typeof mount>[]=[]
beforeEach(()=>{vi.useFakeTimers();vi.spyOn(document,'hidden','get').mockReturnValue(false)})
afterEach(()=>{views.forEach(w=>w.unmount());views.length=0;vi.restoreAllMocks();vi.useRealTimers()})
function render(refresh:()=>Promise<unknown>){const w=mount({setup(){useVisiblePolling(refresh,60_000);return{}},template:'<div/>'});views.push(w);return w}
describe('visible dashboard polling',()=>{
 it('refreshes each minute and cleans the timer/listeners on unmount',async()=>{
  const refresh=vi.fn().mockResolvedValue(undefined),w=render(refresh)
  await vi.advanceTimersByTimeAsync(60_000);expect(refresh).toHaveBeenCalledTimes(1)
  w.unmount();await vi.advanceTimersByTimeAsync(120_000);window.dispatchEvent(new Event('focus'));await flushPromises();expect(refresh).toHaveBeenCalledTimes(1)
 })
 it('pauses hidden tabs and refreshes when the page becomes visible',async()=>{
  const refresh=vi.fn().mockResolvedValue(undefined);render(refresh)
  vi.spyOn(document,'hidden','get').mockReturnValue(true)
  await vi.advanceTimersByTimeAsync(60_000);expect(refresh).not.toHaveBeenCalled()
  vi.spyOn(document,'hidden','get').mockReturnValue(false);document.dispatchEvent(new Event('visibilitychange'));await flushPromises();expect(refresh).toHaveBeenCalledTimes(1)
 })
 it('never overlaps a timer request with a focus refresh',async()=>{
  let resolve!:()=>void;const refresh=vi.fn(()=>new Promise<void>(done=>{resolve=done}));render(refresh)
  await vi.advanceTimersByTimeAsync(60_000);window.dispatchEvent(new Event('focus'));await vi.advanceTimersByTimeAsync(60_000);expect(refresh).toHaveBeenCalledTimes(1)
  resolve();await flushPromises();window.dispatchEvent(new Event('focus'));await flushPromises();expect(refresh).toHaveBeenCalledTimes(2)
 })
})
