import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import type { User } from '@/types'

// Exercise the real frontend store, without login/API substitutes. These values
// preserve the baseline distinction; they do NOT imply backend super_admin support.
function userWithRole(role: User['role']): User {
  return {
    id: 7,
    username: 'role-contract',
    email: 'role-contract@example.invalid',
    role,
    balance: 0,
    concurrency: 1,
    status: 'active',
    allowed_groups: null,
    balance_notify_enabled: false,
    balance_notify_threshold: null,
    balance_notify_extra_emails: [],
    created_at: '2026-11-27T00:00:00Z',
    updated_at: '2026-11-27T00:00:00Z',
  }
}

const flagName = 'VITE_KITTY_LEGACY_ADMIN_SYSTEM_PAGES'

beforeEach(() => {
  setActivePinia(createPinia())
  vi.stubEnv(flagName, undefined)
})

afterEach(() => vi.unstubAllEnvs())

describe('Kitty.7 baseline frontend role distinction', () => {
  it.each([
    ['admin', true, false],
    ['user', false, false],
    ['super_admin', true, true],
  ] as const)('preserves frontend permissions for role=%s', (role, admin, superAdmin) => {
    const auth = useAuthStore()
    auth.user = userWithRole(role)

    expect(auth.isAdmin).toBe(admin)
    expect(auth.isSuperAdmin).toBe(superAdmin)
    expect(auth.user.role).toBe(role)
  })

  it('does not grant either capability without a user', () => {
    const auth = useAuthStore()
    expect(auth.isAdmin).toBe(false)
    expect(auth.isSuperAdmin).toBe(false)
  })

  it('keeps the distinction reactive without rewriting the backend role', () => {
    const auth = useAuthStore()
    auth.user = userWithRole('admin')
    expect(auth.isAdmin).toBe(true)
    expect(auth.isSuperAdmin).toBe(false)
    expect(auth.user.role).toBe('admin')

    auth.user.role = 'super_admin'
    expect(auth.isAdmin).toBe(true)
    expect(auth.isSuperAdmin).toBe(true)

    auth.user.role = 'user'
    expect(auth.isAdmin).toBe(false)
    expect(auth.isSuperAdmin).toBe(false)

    auth.user = null
    expect(auth.isAdmin).toBe(false)
    expect(auth.isSuperAdmin).toBe(false)
  })
})

describe('Kitty.7 opt-in system admin pages', () => {
  // Only the build environment is varied. No API/store modules are substituted.
  it.each([
    ['0', 'user', false],
    ['0', 'admin', false],
    ['0', 'super_admin', true],
    ['1', 'user', false],
    ['1', 'admin', true],
    ['1', 'super_admin', true],
  ] as const)('flag=%s role=%s grants system pages=%s', (flag, role, allowed) => {
    vi.stubEnv(flagName, flag)
    const auth = useAuthStore()
    const user = userWithRole(role)
    auth.user = user

    expect(auth.canAccessSystemAdminPages).toBe(allowed)
    expect(auth.isSuperAdmin).toBe(role === 'super_admin')
    expect(auth.isAdmin).toBe(role === 'admin' || role === 'super_admin')
    expect(auth.user).toEqual(user)
  })

  it.each([undefined, 'true', '01', ' 1'])('does not opt in an admin for flag=%s', (flag) => {
    vi.stubEnv(flagName, flag)
    const auth = useAuthStore()
    auth.user = userWithRole('admin')
    expect(auth.canAccessSystemAdminPages).toBe(false)
    expect(auth.isSuperAdmin).toBe(false)
  })

  it.each(['0', '1'])('grants no system pages without a user when flag=%s', (flag) => {
    vi.stubEnv(flagName, flag)
    const auth = useAuthStore()
    expect(auth.canAccessSystemAdminPages).toBe(false)
  })

  it('revokes opt-in access reactively without broadening the strict super-admin capability', () => {
    vi.stubEnv(flagName, '1')
    const auth = useAuthStore()
    auth.user = userWithRole('admin')
    expect(auth.canAccessSystemAdminPages).toBe(true)
    expect(auth.isSuperAdmin).toBe(false)
    expect(auth.user.role).toBe('admin')

    auth.user.role = 'user'
    expect(auth.canAccessSystemAdminPages).toBe(false)
    auth.user.role = 'super_admin'
    expect(auth.canAccessSystemAdminPages).toBe(true)
    expect(auth.isSuperAdmin).toBe(true)
    auth.user = null
    expect(auth.canAccessSystemAdminPages).toBe(false)
    expect(auth.isSuperAdmin).toBe(false)
  })
})
