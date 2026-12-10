import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it, vi } from 'vitest'
import { shallowMount } from '@vue/test-utils'
import { ref } from 'vue'
import EditorialAuth from '../HeyRouteAuthLayout.vue'
vi.mock('vue-i18n', async importOriginal => ({ ...(await importOriginal<typeof import('vue-i18n')>()), useI18n: () => ({ locale: ref('zh') }) }))
const layoutSource=readFileSync(resolve(__dirname,'../../layout/AuthLayout.vue'),'utf8')
function mount(mode: 'login'|'register') {
  return shallowMount(EditorialAuth,{props:{mode}, slots:{default:'<input aria-label="Example" />',footer:'<span>Footer action</span>'},
    global:{stubs:{AuthLayout:{template:'<main><slot/><footer><slot name="footer"/></footer></main>'},RouterLink:{template:'<a><slot/></a>'}}}})
}
describe('Editorial account layout',()=>{
  it('renders the login title and retains the form slot',()=>{const w=mount('login');expect(w.get('h1').text()).toBe('欢迎回来');expect(w.find('input').exists()).toBe(true)})
  it('renders registration in the same single-column frame',()=>{expect(mount('register').get('h1').text()).toBe('创建你的账户');expect(layoutSource).toContain('w-full max-w-[440px]')})
  it('retains the named footer slot and account navigation',()=>{const w=mount('register');expect(w.get('footer').text()).toContain('Footer action');expect(w.find('nav[aria-label="账户导航"]').exists()).toBe(true)})
  it('uses the shared brand, locale and theme components',()=>{expect(layoutSource).toContain('<BrandWordmark');expect(layoutSource).toContain('<LocaleSwitcher');expect(layoutSource).toContain('@click="toggleTheme"')})
  it('keeps forms responsive without GPU-only backdrop dependencies',()=>{expect(layoutSource).toContain('p-4 sm:p-6');expect(layoutSource).not.toContain('canvas');expect(layoutSource).not.toContain('startViewTransition')})
})
