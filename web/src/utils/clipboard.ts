/**
 * Copy text to the clipboard; resolves false instead of throwing so callers
 * can show their own feedback.
 *
 * The Clipboard API needs a secure context, and panels are often plain HTTP
 * on the LAN, so fall back to a temporary textarea + execCommand there.
 */
export async function copyToClipboard(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      const textarea = document.createElement('textarea')
      textarea.value = text
      textarea.style.position = 'fixed'
      textarea.style.opacity = '0'
      document.body.appendChild(textarea)
      textarea.select()
      const ok = document.execCommand('copy')
      document.body.removeChild(textarea)
      if (!ok) return false
    }
    return true
  } catch {
    return false
  }
}
