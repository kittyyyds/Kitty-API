import type { CouponTemplate, CouponUsage, UserCoupon } from '@/api/coupons'
import type { BasePaginationResponse } from '@/types'

export function paginate<T>(items: T[], params: Record<string, unknown> = {}): BasePaginationResponse<T> {
  const page = Math.max(1, Number(params.page) || 1)
  const pageSize = Math.max(1, Math.min(100, Number(params.page_size) || 20))
  return { items: items.slice((page - 1) * pageSize, page * pageSize), total: items.length,
    page, page_size: pageSize, pages: Math.ceil(items.length / pageSize) }
}

/** Local-only examples for coupon APIs absent from this checkout's backend. No real orders are created. */
export function createCouponFixtures(now = Date.now()) {
  const at = (days: number) => new Date(now + days * 86_400_000).toISOString()
  const templates: CouponTemplate[] = [
    { id: 901, name: '新朋友 · 充值礼遇', kind: 'fixed', currency: 'CNY', min_amount: 100, value: 15, max_discount: 15, valid_days: 30, stackable: false, enabled: true, max_issues: 500, per_user_limit: 1, issued_count: 128 },
    { id: 902, name: '开发者 · 九折通行券', kind: 'percent', currency: 'CNY', min_amount: 200, value: 90, max_discount: 60, valid_days: 30, stackable: false, enabled: true, max_issues: 200, per_user_limit: 2, issued_count: 46 },
    { id: 903, name: '灵感补给 · 赠金券', kind: 'bonus', currency: 'CNY', min_amount: 300, value: 5, max_discount: 0, valid_days: 14, stackable: true, enabled: true, max_issues: 100, per_user_limit: 1, issued_count: 23 },
  ]
  const coupons: UserCoupon[] = ['available', 'available', 'available', 'used', 'expired'].map((status, i) => ({
    id: 9101 + i, template_id: templates[i % 3].id, user_id: 1, user_email: 'studio@kitty.local',
    snapshot: { ...templates[i % 3] }, source: 'admin', status: status as UserCoupon['status'],
    order_id: status === 'used' ? 9001 : null, order_status: status === 'used' ? 'completed' : '',
    discount_amount: status === 'used' ? 15 : 0, bonus_amount: 0,
    expires_at: at(status === 'expired' ? -2 : 14 + i), used_at: status === 'used' ? at(-3) : null, created_at: at(-7),
  }))
  const usage: CouponUsage[] = [{ order_id: 9001, coupon_id: 9104, user_id: 1, user_email: 'studio@kitty.local',
    name: templates[0].name, status: 'used', order_status: 'completed', original_amount: 100,
    discount_amount: 15, bonus_amount: 0, currency: 'CNY', created_at: at(-3), used_at: at(-3) }]
  return { templates, coupons, usage }
}
