import { h, onBeforeUnmount } from 'vue'
import { NButton, useMessage } from 'naive-ui'

export interface UndoableOptions {
  /** Toast text, e.g. `已删除定时任务「每日重启」`. */
  label: string
  /** How long the undo window stays open. Default 6000ms. */
  delayMs?: number
  /** The real (destructive) operation, run when the window expires. */
  execute: () => Promise<unknown>
  /** Put the optimistically-removed item back. */
  restore: () => void
  /** Called after execute() succeeds (e.g. reload the list). */
  onDone?: () => void | Promise<void>
  /** Toast shown if execute() fails; the item is restored either way. */
  failureText?: string
}

/**
 * Delayed-delete with an undo toast.
 *
 * The caller removes the item from its list optimistically, then hands the
 * real API call here. Clicking 撤销 inside the window cancels the call and
 * restores the item; letting the toast expire runs it. If the owning
 * component unmounts first (tab switch, route change) pending operations are
 * flushed immediately so a delete is never silently dropped.
 *
 * Only use this for operations that are safe to delay a few seconds.
 * Security-sensitive revocations (users, share links, bans) and instance
 * deletion keep their immediate confirm dialog instead.
 */
export function useUndoable() {
  const message = useMessage()
  const pending = new Set<() => void>()

  function schedule(options: UndoableOptions) {
    let settled = false
    const toast = message.create(
      () =>
        h('span', { style: 'display:inline-flex;align-items:center;gap:12px' }, [
          h('span', options.label),
          h(
            NButton,
            {
              size: 'tiny',
              type: 'primary',
              ghost: true,
              onClick: () => {
                if (settled) return
                settled = true
                window.clearTimeout(timer)
                pending.delete(flush)
                toast.destroy()
                options.restore()
              },
            },
            { default: () => '撤销' },
          ),
        ]),
      { type: 'info', duration: 0, closable: true },
    )

    const flush = () => {
      if (settled) return
      settled = true
      window.clearTimeout(timer)
      pending.delete(flush)
      toast.destroy()
      void (async () => {
        try {
          await options.execute()
          await options.onDone?.()
        } catch (err) {
          options.restore()
          message.error(
            err instanceof Error ? err.message : (options.failureText ?? '操作失败，已恢复'),
          )
        }
      })()
    }
    const timer = window.setTimeout(flush, options.delayMs ?? 6000)
    pending.add(flush)
    // Closing the toast by hand means "do it now", not "cancel".
    const originalDestroy = toast.destroy.bind(toast)
    toast.destroy = () => {
      if (!settled) flush()
      else originalDestroy()
    }
  }

  onBeforeUnmount(() => {
    for (const flush of [...pending]) flush()
  })

  return { schedule }
}
