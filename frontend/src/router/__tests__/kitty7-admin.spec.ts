import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import router from '@/router'

// Resolve the real lazy route records, without navigating, loading a protected
// page, fetching compliance status or inventing an acknowledgement.
describe('Kitty.7 administrator route contract', () => {
  it.each([
    ['/admin/users', 'AdminUsers', false],
    ['/admin/accounts', 'AdminAccounts', false],
    ['/admin/settings', 'AdminSettings', true],
    ['/admin/plugins', 'AdminPlugins', true],
  ])('preserves baseline access requirements for %s', (path, name, skinCapability) => {
    const route = router.resolve(path as string)
    expect(route.name).toBe(name)
    expect(route.meta.requiresAuth).toBe(true)
    expect(route.meta.requiresAdmin).toBe(true)
    expect(route.meta.requiresSuperAdmin === true).toBe(skinCapability)
  })

  it('continues to enforce both auth capabilities and the existing compliance flow', () => {
    const source = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), '../index.ts'), 'utf8')
    expect(source).toContain('requiresAdmin && !authStore.isAdmin')
    expect(source).toContain('if (to.meta.requiresSuperAdmin)')
    expect(source).toContain("const isSystemAdminPage = to.name === 'AdminSettings' || to.name === 'AdminPlugins'")
    expect(source).toContain('const canAccessSuperAdminRoute = isSystemAdminPage')
    expect(source).toContain('? authStore.canAccessSystemAdminPages')
    expect(source).toContain(': authStore.isSuperAdmin')
    expect(source).toContain('if (!canAccessSuperAdminRoute)')
    expect(source).toContain('await adminComplianceStore.fetchStatus()')
    expect(source).toContain('adminComplianceStore.requireAcknowledgement(err.metadata)')
    expect(source).not.toContain("role === 'super_admin'")
  })
})

describe('Kitty.7 system-page route opt-in scope', () => {
  it('keeps requiresSuperAdmin metadata on exactly the existing settings/plugins routes', () => {
    expect(router.getRoutes().filter(route => route.meta.requiresSuperAdmin).map(route => route.name).sort())
      .toEqual(['AdminPlugins', 'AdminSettings'])
  })
})


describe('administrator editorial route titles', () => {
  it('uses the same records-and-diagnostics title in the header, document and page', () => {
    expect(router.resolve('/admin/qqbot/records').meta.titleKey).toBe('qqbot.workspace.records')
  })
})
