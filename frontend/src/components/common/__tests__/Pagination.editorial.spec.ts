import { describe,expect,it,vi } from 'vitest'
import { mount } from '@vue/test-utils'
import Pagination from '../Pagination.vue'
vi.mock('vue-i18n',()=>({useI18n:()=>({t:(key:string)=>key})}))
describe('editorial pagination',()=>{
  it('preserves current page semantics and emits page changes',async()=>{
    const wrapper=mount(Pagination,{props:{total:200,page:4,pageSize:10,showJump:false}})
    expect(wrapper.get('[aria-current=page]').text()).toBe('4')
    const next=wrapper.get('nav button[aria-label="pagination.next"]')
    await next.trigger('click')
    expect(wrapper.emitted('update:page')?.[0]).toEqual([5])
    expect(wrapper.findAll('.is-ellipsis').every(w=>w.attributes('disabled')!==undefined)).toBe(true)
    wrapper.unmount()
  })
  it('disables boundary controls and does not emit invalid pages',async()=>{
    const wrapper=mount(Pagination,{props:{total:1,page:1,pageSize:10,showJump:false}})
    const buttons=wrapper.findAll('nav button')
    expect(buttons[0].attributes('disabled')).toBeDefined()
    expect(buttons.at(-1)?.attributes('disabled')).toBeDefined()
    await buttons[0].trigger('click')
    expect(wrapper.emitted('update:page')).toBeUndefined()
    wrapper.unmount()
  })
})
