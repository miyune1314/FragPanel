/**
 * Lock page zoom on touch devices.
 *
 * The viewport meta (maximum-scale=1, user-scalable=no) is honoured by
 * Android Chrome but ignored by iOS Safari since iOS 10, so pinch zoom
 * still worked on iPhones. These listeners close that gap:
 * - gesturestart/change/end: Safari's proprietary pinch events.
 * - touchmove with 2+ touches: blocks the pinch itself (single-finger
 *   scrolling is untouched).
 * - dblclick: double-tap zoom fallback on older browsers.
 */
export function installZoomLock(): void {
  const prevent = (event: Event) => event.preventDefault()
  for (const type of ['gesturestart', 'gesturechange', 'gestureend']) {
    document.addEventListener(type, prevent, { passive: false })
  }
  document.addEventListener(
    'touchmove',
    (event: TouchEvent) => {
      if (event.touches.length > 1) event.preventDefault()
    },
    { passive: false },
  )
  document.addEventListener('dblclick', prevent, { passive: false })
}
