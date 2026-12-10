import type { ObjectDirective } from 'vue'

const inputMode = '(hover: hover) and (pointer: fine) and (prefers-reduced-motion: no-preference)'
const detach = new WeakMap<SVGSVGElement, () => void>()

// Animate the drawing inside its stationary hit area so a quick pass still settles naturally.
export const vStudioGreeting: ObjectDirective<SVGSVGElement> = {
  mounted(svg, binding) {
    const control = svg.closest('a, button, [role="button"]')
    const isIcon = binding.arg === 'icon'
    const trigger = isIcon && control ? control : svg
    let playing: Animation | undefined

    function greet(event: Event) {
      if ((event as PointerEvent).pointerType === 'touch' || !window.matchMedia(inputMode).matches) return
      if (playing?.playState === 'running' || trigger.matches(':disabled, [aria-disabled="true"]')) return
      const glyph = svg.dataset.studioIcon ?? svg.dataset.glyph
      if (glyph?.startsWith('chevron') || glyph === 'mcp' || svg.classList.contains('animate-spin')) return
      const art = svg.querySelector<SVGGraphicsElement>(':scope > .studio-greeting-art')
      if (!art?.animate) return
      const angles = isIcon ? [0, -6, 5, -2.5, 0] : [0, -9, 7, -4, 0]
      const scales = [1, 1.045, 1.06, 1.025, 1]
      const offsets = [0, 0.2, 0.45, 0.7, 1]
      playing = art.animate(angles.map((angle, i) => ({
        offset: offsets[i],
        transform: `rotate(${angle}deg) scale(${scales[i]})`,
        transformOrigin: isIcon ? '50% 50%' : '50% 84%',
        easing: 'ease-in-out',
      })), { duration: 600 })
    }

    trigger.addEventListener('pointerenter', greet)
    detach.set(svg, () => {
      trigger.removeEventListener('pointerenter', greet)
      playing?.cancel()
    })
  },
  beforeUnmount(svg) {
    detach.get(svg)?.()
    detach.delete(svg)
  },
}
