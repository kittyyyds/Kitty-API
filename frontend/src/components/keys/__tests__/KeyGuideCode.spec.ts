import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import KeyGuideCode from '../KeyGuideCode.vue'
it('highlights snippets without changing clipboard text or rendering input as HTML', () => {
  const content = 'export BASE="<img src=x>" # note\n{"base": true}\n'
  const code = mount(KeyGuideCode, { props: { content } }).get('code')
  expect(code.element.textContent).toBe(content)
  expect(code.find('img').exists()).toBe(false)
  for (const kind of ['keyword', 'variable', 'string', 'comment', 'operator']) expect(code.find(`.syntax-${kind}`).exists()).toBe(true)
})
