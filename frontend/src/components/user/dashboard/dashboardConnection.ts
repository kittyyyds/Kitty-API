import { resolveApiEndpointFromSettings } from '@/utils/apiEndpoint'

/** Public endpoint only. Never interpolate a user's stored API key into examples. */
export function dashboardConnection(settings?: { api_base_url?: string | null; api_base_url_follow_host?: boolean | null }, currentOrigin?: string) {
  const resolved = resolveApiEndpointFromSettings(settings, currentOrigin)
  let endpoint: URL
  try {
    endpoint = new URL(resolved)
    if (!['http:', 'https:'].includes(endpoint.protocol)) throw new Error('Unsupported endpoint')
  } catch {
    endpoint = new URL(currentOrigin || (typeof window !== 'undefined' ? window.location.origin : 'http://localhost'))
  }
  endpoint.username = ''
  endpoint.password = ''
  endpoint.search = ''
  endpoint.hash = ''
  const root = endpoint.toString().replace(/\/+$/, '')
  const baseUrl = /\/v1$/i.test(root) ? root : `${root}/v1`
  const quoted = `${baseUrl}/models`.replace(/'/g, `'"'"'`)
  const curl = `curl '${quoted}' \\\n  -H 'Authorization: Bearer YOUR_API_KEY'`
  return { baseUrl, curl }
}
