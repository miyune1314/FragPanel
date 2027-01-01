import {
  ApiError,
  localizeErrorMessage,
  noteRequestOutcome,
} from './client'

/**
 * API for the second wave of features (players, match presets, demos,
 * metrics, nodes, webhook notifications, crash auto-restart).
 * Kept separate from features.ts so it can land independently.
 * Response shapes are parsed defensively where the contract allows
 * either a bare array or a wrapped object.
 */

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(path, {
      ...init,
      headers: {
        ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
        ...init?.headers,
      },
    })
  } catch {
    noteRequestOutcome(false)
    throw new ApiError(0, '无法连接服务器，请确认 FragPanel 正在运行')
  }
  noteRequestOutcome(true)
  if (!res.ok) {
    let message = `请求失败（HTTP ${res.status}）`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) message = localizeErrorMessage(body.error)
    } catch {
      // Non-JSON error body; keep the generic message.
    }
    throw new ApiError(res.status, message)
  }
  const text = await res.text()
  if (!text) return {} as T
  try {
    return JSON.parse(text) as T
  } catch {
    return {} as T
  }
}

function post<T>(path: string, body?: unknown): Promise<T> {
  return request<T>(path, {
    method: 'POST',
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

function put<T>(path: string, body: unknown): Promise<T> {
  return request<T>(path, { method: 'PUT', body: JSON.stringify(body) })
}

const inst = (id: string) => `/api/instances/${encodeURIComponent(id)}`

/** Accepts a bare array or an object wrapping it under one of `keys`. */
function asArray<T>(body: unknown, keys: string[]): T[] {
  if (Array.isArray(body)) return body as T[]
  if (body && typeof body === 'object') {
    for (const key of keys) {
      const value = (body as Record<string, unknown>)[key]
      if (Array.isArray(value)) return value as T[]
    }
  }
  return []
}

// --- Players -------------------------------------------------------------

export interface Player {
  /** Server slot id from RCON status; stable row key while connected. */
  userId: number
  name: string
  /** Empty for bots and for players whose SteamID is not known yet. */
  steamId: string
  ping: number | null
  /** Packet loss percent from RCON status. */
  loss: number | null
  /** Connection state, e.g. "active" / "challenging" / "connecting". */
  state: string
  isBot: boolean
  connectedSeconds: number | null
  address: string
}

export interface PlayersResult {
  players: Player[]
  running: boolean
}

export interface BanEntry {
  steamId?: string
  name?: string
  address?: string
  reason?: string
  bannedAt?: string
  expiresAt?: string | null
  minutes?: number
}

// --- Match presets -------------------------------------------------------

export interface Preset {
  key: string
  name: string
  description: string
}

// --- Demos ---------------------------------------------------------------

export interface DemoFile {
  name: string
  size: number
  modifiedAt: string
}

export interface DemosResult {
  demos: DemoFile[]
  autoRecord: boolean
}

// --- Metrics -------------------------------------------------------------

export interface MetricSample {
  /** ISO timestamp or epoch milliseconds, depending on backend. */
  at: string | number
  cpuPercent: number | null
  memoryBytes: number | null
  tickRate: number | null
}

export interface InstanceMetrics {
  samples: MetricSample[]
  running: boolean
  retentionDays?: number
}

export type MetricsRange = 'live' | '1h' | '6h' | '24h' | '3d' | '7d' | '30d'

/** Shape is intentionally loose; the UI shows whichever fields arrive. */
export interface SystemMetrics {
  cpuPercent?: number | null
  memoryBytes?: number | null
  memoryUsedBytes?: number | null
  memoryTotalBytes?: number | null
  uptimeSeconds?: number | null
  samples?: MetricSample[]
  [key: string]: unknown
}

// --- Nodes ---------------------------------------------------------------

export interface PanelNode {
  id: string
  name: string
  url: string
  enabled?: boolean
  status?: string
  [key: string]: unknown
}

export interface NodeInput {
  name: string
  url: string
  token?: string
  enabled?: boolean
}

export interface NodeHealth {
  ok?: boolean
  status?: string
  version?: string
  uptimeSeconds?: number
  instances?: number
  running?: number
  message?: string
  [key: string]: unknown
}

export interface NodeInstance {
  id?: string
  name?: string
  status?: string
  map?: string | null
  players?: number | null
  maxPlayers?: number | null
  port?: number
  [key: string]: unknown
}

// --- Webhook -------------------------------------------------------------

export interface WebhookSettings {
  enabled: boolean
  url: string
  type: string
  events: string[]
}

export const WEBHOOK_TYPE_OPTIONS = [
  { label: '通用 JSON', value: 'generic' },
  { label: 'Discord', value: 'discord' },
  { label: 'QQ 机器人桥', value: 'qq' },
  { label: '企业微信', value: 'wechat' },
]

export const WEBHOOK_EVENT_OPTIONS = [
  { label: '实例启动', value: 'start' },
  { label: '实例停止', value: 'stop' },
  { label: '实例崩溃', value: 'crash' },
  { label: '实例自动重启', value: 'restart' },
]

// --- Auto-restart --------------------------------------------------------

export interface AutoRestartSettings {
  enabled: boolean
  maxRestarts: number
  windowMinutes: number
}

export const features2Api = {
  // Players
  async players(id: string): Promise<PlayersResult> {
    const body = await request<unknown>(`${inst(id)}/players`)
    const players = asArray<Player>(body, ['players'])
    const running =
      body && typeof body === 'object' && !Array.isArray(body)
        ? Boolean((body as { running?: unknown }).running)
        : players.length > 0
    return { players, running }
  },

  kickPlayer(id: string, player: Player, reason = ''): Promise<unknown> {
    return post(`${inst(id)}/players/kick`, {
      name: player.name,
      steamId: player.steamId,
      address: player.address,
      reason,
    })
  },

  banPlayer(
    id: string,
    player: Player,
    minutes: number,
    reason = '',
  ): Promise<unknown> {
    return post(`${inst(id)}/players/ban`, {
      name: player.name,
      steamId: player.steamId,
      address: player.address,
      minutes,
      reason,
    })
  },

  unban(id: string, ban: BanEntry): Promise<unknown> {
    return post(`${inst(id)}/players/unban`, {
      name: ban.name ?? '',
      steamId: ban.steamId ?? '',
      address: ban.address ?? '',
    })
  },

  async bans(id: string): Promise<BanEntry[]> {
    const body = await request<unknown>(`${inst(id)}/bans`)
    return asArray<BanEntry>(body, ['bans', 'items'])
  },

  // Referee (match admin)
  referee(
    id: string,
    action: string,
    params: Record<string, unknown> = {},
  ): Promise<{ action: string; commands: string[]; outputs: string[] }> {
    return post(`${inst(id)}/referee`, { action, params })
  },

  refereeStatus(
    id: string,
  ): Promise<{ running: boolean; cvars: Record<string, string>; status: string }> {
    return request(`${inst(id)}/referee/status`)
  },

  // Presets
  async presets(): Promise<Preset[]> {
    const body = await request<unknown>('/api/presets')
    return asArray<Preset>(body, ['presets', 'items'])
  },

  applyPreset(id: string, preset: string): Promise<unknown> {
    return post(`${inst(id)}/preset`, { preset })
  },

  // Demos
  async demos(id: string): Promise<DemosResult> {
    const body = await request<unknown>(`${inst(id)}/demos`)
    const demos = asArray<DemoFile>(body, ['demos', 'items', 'files'])
    const autoRecord =
      body && typeof body === 'object' && !Array.isArray(body)
        ? Boolean(
            (body as { autoRecord?: unknown }).autoRecord ??
              (body as { auto?: unknown }).auto,
          )
        : false
    return { demos, autoRecord }
  },

  startDemo(id: string): Promise<unknown> {
    return post(`${inst(id)}/demos/start`)
  },

  stopDemo(id: string): Promise<unknown> {
    return post(`${inst(id)}/demos/stop`)
  },

  setDemoAutoRecord(id: string, enabled: boolean): Promise<unknown> {
    return post(`${inst(id)}/demos/auto`, { enabled, autoRecord: enabled })
  },

  deleteDemo(id: string, name: string): Promise<unknown> {
    return request(`${inst(id)}/demos/${encodeURIComponent(name)}`, {
      method: 'DELETE',
    })
  },

  /** Downloads a demo file; surfaces backend errors instead of a blank page. */
  async downloadDemo(id: string, name: string): Promise<void> {
    const res = await fetch(
      `${inst(id)}/demos/${encodeURIComponent(name)}/download`,
    ).catch(() => {
      noteRequestOutcome(false)
      throw new ApiError(0, '无法连接服务器，请确认 FragPanel 正在运行')
    })
    noteRequestOutcome(true)
    if (!res.ok) {
      let message = `请求失败（HTTP ${res.status}）`
      try {
        const body = (await res.json()) as { error?: string }
        if (body.error) message = localizeErrorMessage(body.error)
      } catch {
        // keep generic message
      }
      throw new ApiError(res.status, message)
    }
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = name
    anchor.click()
    URL.revokeObjectURL(url)
  },

  // Metrics
  async instanceMetrics(
    id: string,
    range: MetricsRange = 'live',
  ): Promise<InstanceMetrics> {
    const body = await request<unknown>(
      `${inst(id)}/metrics?range=${encodeURIComponent(range)}`,
    )
    const samples = asArray<MetricSample>(body, ['samples', 'items'])
    const running =
      body && typeof body === 'object' && !Array.isArray(body)
        ? Boolean((body as { running?: unknown }).running)
        : samples.length > 0
    const retentionDays =
      body && typeof body === 'object' && !Array.isArray(body)
        ? Number((body as { retentionDays?: unknown }).retentionDays) || undefined
        : undefined
    return { samples, running, retentionDays }
  },

  systemMetrics(): Promise<SystemMetrics> {
    return request<SystemMetrics>('/api/system/metrics')
  },

  // Nodes
  async nodes(): Promise<PanelNode[]> {
    const body = await request<unknown>('/api/nodes')
    const raw = asArray<Record<string, unknown>>(body, ['nodes', 'items'])
    return raw.map((node) => ({
      ...node,
      id: String(node.id ?? node.nodeId ?? ''),
      name: String(node.name ?? ''),
      url: String(node.url ?? node.address ?? node.baseUrl ?? ''),
    }))
  },

  createNode(input: NodeInput): Promise<PanelNode> {
    return post<PanelNode>('/api/nodes', {
      ...input,
      address: input.url,
      baseUrl: input.url,
    })
  },

  updateNode(nodeId: string, input: NodeInput): Promise<PanelNode> {
    return put<PanelNode>(`/api/nodes/${encodeURIComponent(nodeId)}`, {
      ...input,
      address: input.url,
      baseUrl: input.url,
    })
  },

  deleteNode(nodeId: string): Promise<unknown> {
    return request(`/api/nodes/${encodeURIComponent(nodeId)}`, {
      method: 'DELETE',
    })
  },

  nodeHealth(nodeId: string): Promise<NodeHealth> {
    return request<NodeHealth>(`/api/nodes/${encodeURIComponent(nodeId)}/health`)
  },

  async nodeInstances(nodeId: string): Promise<NodeInstance[]> {
    const body = await request<unknown>(
      `/api/nodes/${encodeURIComponent(nodeId)}/instances`,
    )
    return asArray<NodeInstance>(body, ['instances', 'items'])
  },

  // Webhook
  async webhook(): Promise<WebhookSettings> {
    const body = await request<Partial<WebhookSettings>>('/api/settings/webhook')
    return {
      enabled: Boolean(body.enabled),
      url: body.url ?? '',
      type: body.type ?? 'generic',
      events: Array.isArray(body.events) ? body.events : [],
    }
  },

  updateWebhook(input: WebhookSettings): Promise<WebhookSettings> {
    return put<WebhookSettings>('/api/settings/webhook', input)
  },

  testWebhook(): Promise<unknown> {
    return post('/api/settings/webhook/test')
  },

  // Auto-restart
  async autoRestart(id: string): Promise<AutoRestartSettings> {
    const body = await request<Partial<AutoRestartSettings>>(
      `${inst(id)}/auto-restart`,
    )
    return {
      enabled: Boolean(body.enabled),
      maxRestarts: body.maxRestarts ?? 3,
      windowMinutes: body.windowMinutes ?? 10,
    }
  },

  updateAutoRestart(
    id: string,
    input: AutoRestartSettings,
  ): Promise<AutoRestartSettings> {
    return put<AutoRestartSettings>(`${inst(id)}/auto-restart`, input)
  },
}
