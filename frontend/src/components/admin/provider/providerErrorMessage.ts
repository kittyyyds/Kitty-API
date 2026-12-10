export type ProviderTranslate = (key: string, params?: Record<string, unknown>) => string

export interface ProviderFailureDiagnosis {
  message: string
  suggestTokenMode: boolean
}

/**
 * Normalizes a pasted HTTPS provider URL down to its origin (e.g. stripping
 * /login, /dashboard, /v1, query strings, or hash fragments) while leaving
 * invalid or non-HTTPS inputs untouched so validation reports them clearly.
 */
export function normalizeProviderOrigin(raw: string): string {
  const trimmed = raw.trim()
  if (!trimmed) return ''
  try {
    const parsed = new URL(trimmed)
    if (parsed.protocol === 'https:' && !parsed.username && !parsed.password && parsed.hostname) {
      return parsed.origin
    }
  } catch {
    // Keep raw text so form or server validation reports the exact URL problem.
  }
  return trimmed
}

export function extractRawProviderFailure(error: unknown): string {
  if (typeof error === 'string') {
    return error.trim().slice(0, 350)
  }
  if (typeof error === 'object' && error !== null) {
    const err = error as {
      message?: unknown
      reason?: unknown
      response?: { data?: { message?: unknown; reason?: unknown } }
    }
    const reason = err.response?.data?.message ?? err.response?.data?.reason ?? err.message ?? err.reason
    if (typeof reason === 'string' && reason.trim()) {
      return reason.trim().slice(0, 350)
    }
  }
  return ''
}

export function resolveProviderFailure(
  error: unknown,
  t: ProviderTranslate,
  fallback: string
): ProviderFailureDiagnosis {
  const raw = extractRawProviderFailure(error)
  if (!raw) {
    return { message: fallback, suggestTokenMode: false }
  }
  const lower = raw.toLowerCase()

  if (lower.includes('turnstile')) {
    return { message: t('admin.upstream.errors.turnstile'), suggestTokenMode: true }
  }
  if (
    lower.includes('captcha') ||
    lower.includes('geetest') ||
    raw.includes('验证码') ||
    raw.includes('人机验证') ||
    raw.includes('滑块验证')
  ) {
    return { message: t('admin.upstream.errors.captcha'), suggestTokenMode: true }
  }
  if (
    lower.includes('cloudflare or waf security challenge') ||
    lower.includes('waf security challenge') ||
    lower.includes('provider_challenge_blocked')
  ) {
    return { message: t('admin.upstream.errors.challenge'), suggestTokenMode: true }
  }
  if (
    lower.includes('two-factor') ||
    lower.includes('2fa') ||
    lower.includes('totp') ||
    raw.includes('二步验证') ||
    raw.includes('两步验证')
  ) {
    return { message: t('admin.upstream.errors.twoFactor'), suggestTokenMode: true }
  }
  if (lower.includes('access token has expired') || lower.includes('provider_token_expired')) {
    return { message: t('admin.upstream.errors.tokenExpired'), suggestTokenMode: false }
  }
  if (
    lower.includes('legacy system access tokens have been retired') ||
    lower.includes('provider_token_retired')
  ) {
    return { message: t('admin.upstream.errors.tokenRetired'), suggestTokenMode: false }
  }
  const scopeMatch = raw.match(/lacks the ([a-z0-9_:.-]+) permission/i)
  if (scopeMatch?.[1]) {
    return {
      message: t('admin.upstream.errors.scopeDenied', { scope: scopeMatch[1] }),
      suggestTokenMode: false
    }
  }
  if (lower.includes('lacks a required permission') || lower.includes('provider_scope_denied')) {
    return { message: t('admin.upstream.errors.scopeDeniedGeneric'), suggestTokenMode: false }
  }
  if (lower.includes('invalid or expired dashboard credential') || lower.includes('provider_login_failed')) {
    return { message: t('admin.upstream.errors.authFailed'), suggestTokenMode: false }
  }
  if (lower.includes('returned an unsupported response')) {
    return { message: t('admin.upstream.errors.unsupportedResponse'), suggestTokenMode: false }
  }
  if (lower.includes('could not connect to the provider')) {
    return { message: t('admin.upstream.errors.unreachable'), suggestTokenMode: false }
  }
  if (lower.includes('must use a public https url') || lower.includes('must be an https site origin')) {
    return { message: t('admin.upstream.errors.invalidUrl'), suggestTokenMode: false }
  }
  if (lower.includes('not an sk- model api key')) {
    return { message: t('admin.upstream.errors.newapiSkKey'), suggestTokenMode: false }
  }
  if (lower.includes('legacy new api system access token requires the user id')) {
    return { message: t('admin.upstream.errors.newapiUserIdRequired'), suggestTokenMode: false }
  }

  return { message: raw, suggestTokenMode: false }
}
