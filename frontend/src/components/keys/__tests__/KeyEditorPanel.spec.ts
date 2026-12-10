import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import KeyEditorPanel from '../KeyEditorPanel.vue'
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t:(key:string) => key }) }))
let wrapper: VueWrapper
const render = (title = '创建密钥') => wrapper = mount(KeyEditorPanel, {
  props: { show: true, title },
  slots: { default: '<input aria-label="名称"/>', footer: '<button>确定</button>' },
  global: { stubs: { teleport: true, transition: true } }
})
afterEach(() => wrapper?.unmount())
describe('key editor dialog', () => {
  it.each(['创建密钥', '编辑密钥'])('keeps %s in one centered dialog; footer is outside the scroll region', title => {
    const w = render(title)
    expect(w.get('[role=dialog]').attributes('aria-modal')).toBe('true')
    expect(w.get('.modal-title').text()).toBe(title)
    expect(w.find('.key-editor-dialog.drawer-content').exists()).toBe(false)
    expect(w.find('.modal-body input').exists()).toBe(true)
    expect(w.find('.modal-body .modal-footer').exists()).toBe(false)
    expect(w.get('.modal-footer button').text()).toBe('确定')
  })
  it('closes without submitting and removes all hidden form controls', async () => {
    const w = render()
    await w.get('[aria-label="common.close"]').trigger('click')
    expect(w.emitted('close')).toHaveLength(1)
    await w.setProps({ show: false })
    expect(w.find('input').exists()).toBe(false)
    expect(w.find('[role=dialog]').exists()).toBe(false)
  })
})
