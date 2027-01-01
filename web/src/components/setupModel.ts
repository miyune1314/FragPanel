import { GAME_MODES, type SetupInput } from '../api/client'

/** Form model shared by the quick-create wizard and the setup modal. */
export interface SetupFormModel {
  hostname: string
  map: string
  maxPlayers: number | null
  /** GAME_MODES value, converted to gameType/gameMode on submit. */
  mode: string
  serverPassword: string
  rconPassword: string
  gslt: string
  /** VAC switch; false launches with -insecure. */
  vac: boolean
}

export function randomPassword(length = 16): string {
  const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789'
  const bytes = new Uint8Array(length)
  crypto.getRandomValues(bytes)
  return Array.from(bytes, (b) => chars[b % chars.length]).join('')
}

export function defaultSetupForm(hostname = ''): SetupFormModel {
  return {
    hostname,
    map: 'de_dust2',
    maxPlayers: 10,
    mode: 'competitive',
    serverPassword: '',
    rconPassword: randomPassword(),
    gslt: '',
    vac: true,
  }
}

export function toSetupInput(form: SetupFormModel): SetupInput {
  const mode = GAME_MODES.find((m) => m.value === form.mode) ?? GAME_MODES[0]
  return {
    hostname: form.hostname.trim(),
    map: form.map,
    maxPlayers: form.maxPlayers ?? 10,
    gslt: form.gslt.trim(),
    rconPassword: form.rconPassword,
    serverPassword: form.serverPassword,
    gameType: mode.gameType,
    gameMode: mode.gameMode,
    vac: form.vac,
  }
}

export function modeLabel(value: string): string {
  return GAME_MODES.find((m) => m.value === value)?.label ?? value
}
