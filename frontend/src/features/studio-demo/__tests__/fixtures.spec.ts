import { describe, expect, it } from 'vitest'
import { createCouponFixtures, paginate } from '../fixtures'
import { isStudioDemoEnabled } from '../mode'

describe('local studio fixture isolation', () => {
  it('requires the explicit flag and an exact loopback host', () => {
    expect(isStudioDemoEnabled('1', 'localhost')).toBe(true)
    expect(isStudioDemoEnabled(undefined, 'localhost')).toBe(false)
    expect(isStudioDemoEnabled('1', 'kittyapi.xyz')).toBe(false)
    expect(isStudioDemoEnabled('1', 'localhost.evil.example')).toBe(false)
  })
  it('provides populated available, used and expired coupons with matching history', () => {
    const { coupons, usage } = createCouponFixtures(Date.UTC(2026, 10, 26))
    expect(coupons.filter(c => c.status === 'available')).toHaveLength(3)
    expect(coupons.find(c => c.id === usage[0].coupon_id)?.status).toBe('used')
    expect(coupons.some(c => c.status === 'expired')).toBe(true)
  })
  it('does not share mutable fixture state between previews', () => {
    const a = createCouponFixtures(); a.coupons.length = 0
    expect(createCouponFixtures().coupons).toHaveLength(5)
  })
  it('paginates with safe boundaries', () => {
    expect(paginate([1, 2, 3], { page: 2, page_size: 2 })).toEqual({ items: [3], total: 3, page: 2, page_size: 2, pages: 2 })
    expect(paginate([], { page: -3, page_size: -1 }).page).toBe(1)
  })
})
