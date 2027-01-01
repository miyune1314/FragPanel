import type { Instance } from '../api/client'

/** Process is up (starting = up but RCON has not answered yet). */
export function isActive(inst: Instance): boolean {
  return inst.status === 'starting' || inst.status === 'running'
}

/**
 * Running but the last RCON refresh failed: players/map on screen are
 * last-known values, not live ones.
 */
export function isStale(inst: Instance): boolean {
  return inst.status === 'running' && !inst.rconOk
}

export function staleText(inst: Instance): string {
  return inst.players === null && inst.map === null
    ? 'RCON 无响应，暂无实时数据'
    : 'RCON 无响应，玩家/地图为上次数据'
}

/** Configured VAC switch disagrees with the runtime state RCON reports. */
export function vacMismatch(inst: Instance): boolean {
  return (
    inst.status === 'running' &&
    inst.vacActive !== null &&
    inst.vacActive !== inst.vac
  )
}

/** "5 / 10（真人 3 · BOT 2）", degrading to whatever is known. */
export function playersText(inst: Instance): string {
  if (inst.players === null) return '—'
  const base =
    inst.maxPlayers === null || inst.maxPlayers <= 0
      ? `${inst.players}`
      : `${inst.players} / ${inst.maxPlayers}`
  if (inst.humans !== null && inst.bots !== null) {
    return `${base}（真人 ${inst.humans} · BOT ${inst.bots}）`
  }
  return base
}

/** Uptime from startedAt, minute granularity: "3 小时 12 分钟". */
export function formatUptime(
  startedAt: string | null,
  now: number = Date.now(),
): string {
  if (!startedAt) return '—'
  const start = new Date(startedAt).getTime()
  if (Number.isNaN(start)) return '—'
  const minutes = Math.floor(Math.max(0, now - start) / 60000)
  if (minutes < 1) return '不到 1 分钟'
  const days = Math.floor(minutes / 1440)
  const hours = Math.floor((minutes % 1440) / 60)
  const mins = minutes % 60
  if (days > 0) return `${days} 天 ${hours} 小时`
  if (hours > 0) return `${hours} 小时 ${mins} 分钟`
  return `${mins} 分钟`
}

/** "刚刚" / "12 秒前" / "3 分钟前" / full date for older stamps. */
export function formatRelativeTime(
  iso: string | null,
  now: number = Date.now(),
): string {
  if (!iso) return '—'
  const at = new Date(iso).getTime()
  if (Number.isNaN(at)) return '—'
  const seconds = Math.floor(Math.max(0, now - at) / 1000)
  if (seconds < 5) return '刚刚'
  if (seconds < 60) return `${seconds} 秒前`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes} 分钟前`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours} 小时前`
  return new Date(at).toLocaleString('zh-CN')
}

/**
 * Address players paste into the game console. The panel is reached at
 * the same host the game server runs on in the common deployment, so
 * the current page hostname is the best guess available.
 */
export function connectAddress(port: number): string {
  return `${window.location.hostname}:${port}`
}

export function connectCommand(port: number): string {
  return `connect ${connectAddress(port)}`
}
