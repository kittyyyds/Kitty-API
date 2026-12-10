import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const testDir = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(testDir, '../AppSidebar.vue'), 'utf8')
const adminMenu = source.slice(source.indexOf('const adminNavItems = computed'), source.indexOf('// Use exactly the visible navigation'))

// Source contracts only: mounting the sidebar would fetch protected settings.
// The real frontend capability values are covered separately by auth.kitty7.spec.ts.
describe('Kitty.7 Editorial administrator navigation contract', () => {
  it('selects the administrator sidebar only for an admin on an admin route', () => {
    expect(source).toContain("const showAdminSidebar = computed(() => isAdmin.value && route.path.startsWith('/admin'))")
  })

  it('retains the existing header entry to administration from the customer console', () => {
    const header = readFileSync(resolve(testDir, '../AppHeader.vue'), 'utf8')
    const adminSwitch = header.slice(header.indexOf('v-if="authStore.isAdmin"'), header.indexOf('v-if="authStore.isAdmin"') + 550)
    expect(adminSwitch).toContain(":to=\"isCustomer ? '/admin/dashboard' : '/dashboard'\"")
    expect(adminSwitch).toContain("isCustomer ? '进入管理后台' : '返回用户前台'")
    expect(source).toContain("const homePath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))")
  })
  it('preserves user management in standard mode and upstream accounts in both modes', () => {
    expect(adminMenu).toContain("{ path: '/admin/users', label: t('nav.users'), icon: UsersIcon, hideInSimpleMode: true }")
    expect(adminMenu).toContain("{ path: '/admin/accounts', label: t('nav.accounts'), icon: GlobeIcon }")
    expect(adminMenu).toContain('visible.filter(item => !item.hideInSimpleMode)')
  })

  it('uses the system-page capability for settings in standard and simple mode', () => {
    expect(adminMenu).toContain("if (authStore.canAccessSystemAdminPages) filtered.push({ path: '/admin/settings'")
    expect(adminMenu).toContain("if (authStore.canAccessSystemAdminPages) visible.push({ path: '/admin/settings'")
    expect(adminMenu).not.toContain("role === 'super_admin'")
  })

  it('preserves the plugin feature flag as well as the system-page capability', () => {
    expect(adminMenu).toContain("path: '/admin/plugins', label: t('nav.plugins'), icon: PluginIcon, featureFlag: flagPluginManagement")
    expect(adminMenu).toContain("authStore.canAccessSystemAdminPages || item.path !== '/admin/plugins'")
  })

  it('keeps the existing real create-account button and modal wiring', () => {
    const accounts = readFileSync(resolve(testDir, '../../../views/admin/AccountsView.vue'), 'utf8')
    const actions = readFileSync(resolve(testDir, '../../admin/account/AccountTableActions.vue'), 'utf8')
    expect(actions).toContain('@click="$emit(\'create\')"')
    expect(accounts).toContain('@create="showCreate = true"')
    expect(accounts).toContain('<CreateAccountModal :show="showCreate"')
  })
})

describe('Kitty.7 system-page opt-in scope', () => {
  it('does not replace strict super-admin checks inside SettingsView', () => {
    const settings = readFileSync(resolve(testDir, '../../../views/admin/SettingsView.vue'), 'utf8')
    expect(settings.includes('v-if="authStore.isSuperAdmin"')).toBe(true)
    expect(settings.includes('if (!authStore.isSuperAdmin)')).toBe(true)
    expect(settings.includes('canAccessSystemAdminPages')).toBe(false)
  })
})
