/** Preview fixtures require both a deliberate build flag and a loopback origin. */
export function isStudioDemoEnabled(flag: string | undefined, hostname: string): boolean {
  return flag === '1' && ['localhost', '127.0.0.1', '[::1]', '::1'].includes(hostname)
}
export const studioDemo = isStudioDemoEnabled(import.meta.env.VITE_STUDIO_DEMO, window.location.hostname)
