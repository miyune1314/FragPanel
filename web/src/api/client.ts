import { reactive } from 'vue'

export type InstanceStatus =
  | 'stopped'
  | 'starting'
  | 'running'
  | 'stopping'
  | 'updating'

export interface Instance {
  id: string
  name: string
  dir: string
  executable: string
  args: string[]
  port: number
  /** Write-only: always "" in responses, see hasRconPassword. */
  rconPassword: string
  hasRconPassword: boolean
  gslt: string
  steamcmdPath: string
  status: InstanceStatus
  pid: number
  startedAt: string | null
  players: number | null
  maxPlayers: number | null
  map: string | null
}

export interface InstanceInput {
  name: string
  dir: string
  port: number
  rconPassword: string
  gslt: string
  executable: string
  args: string[]
  steamcmdPath: string
}

export interface SystemInfo {
  version: string
  uptimeSeconds: number
  instances: number
  running: number
}

export interface ConfigFile {
  path: string
  size: number
}

/** Shared auth state, kept in sync by the router guard and login/logout. */
export const authState = reactive({
  checked: false,
  authenticated: false,
})

let onUnauthorized: (() => void) | null = null

/** Registered by the router so a mid-session 401 lands back on /login. */
export function setUnauthorizedHandler(handler: () => void) {
  onUnauthorized = handler
}

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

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
    throw new ApiError(0, '无法连接服务器，请确认 FragPanel 正在运行')
  }
  if (!res.ok) {
    let message = `请求失败（HTTP ${res.status}）`
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) message = body.error
    } catch {
      // Non-JSON error body; keep the generic message.
    }
    if (res.status === 401 && path !== '/api/login' && path !== '/api/me') {
      authState.authenticated = false
      onUnauthorized?.()
    }
    throw new ApiError(res.status, message)
  }
  return (await res.json()) as T
}

function post<T>(path: string, body?: unknown): Promise<T> {
  return request<T>(path, {
    method: 'POST',
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

export const api = {
  async login(password: string): Promise<void> {
    await post('/api/login', { password })
    authState.checked = true
    authState.authenticated = true
  },

  async logout(): Promise<void> {
    try {
      await post('/api/logout')
    } finally {
      authState.authenticated = false
    }
  },

  /** Resolves true when the session cookie is valid. */
  async me(): Promise<boolean> {
    try {
      await request('/api/me')
      authState.authenticated = true
    } catch {
      authState.authenticated = false
    }
    authState.checked = true
    return authState.authenticated
  },

  system(): Promise<SystemInfo> {
    return request<SystemInfo>('/api/system')
  },

  async listInstances(): Promise<Instance[]> {
    const body = await request<{ instances: Instance[] }>('/api/instances')
    return body.instances ?? []
  },

  createInstance(input: InstanceInput): Promise<Instance> {
    return post<Instance>('/api/instances', input)
  },

  getInstance(id: string): Promise<Instance> {
    return request<Instance>(`/api/instances/${encodeURIComponent(id)}`)
  },

  updateInstance(id: string, input: InstanceInput): Promise<Instance> {
    return request<Instance>(`/api/instances/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(input),
    })
  },

  deleteInstance(id: string): Promise<{ ok: boolean }> {
    return request(`/api/instances/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
  },

  startInstance(id: string): Promise<Instance> {
    return post<Instance>(`/api/instances/${encodeURIComponent(id)}/start`)
  },

  stopInstance(id: string): Promise<Instance> {
    return post<Instance>(`/api/instances/${encodeURIComponent(id)}/stop`)
  },

  restartInstance(id: string): Promise<Instance> {
    return post<Instance>(`/api/instances/${encodeURIComponent(id)}/restart`)
  },

  updateGame(id: string): Promise<Instance> {
    return post<Instance>(`/api/instances/${encodeURIComponent(id)}/update`)
  },

  /** Instance with players/map refreshed via RCON when running. */
  instanceStatus(id: string): Promise<Instance> {
    return request<Instance>(`/api/instances/${encodeURIComponent(id)}/status`)
  },

  async rcon(id: string, command: string): Promise<string> {
    const body = await post<{ output: string }>(
      `/api/instances/${encodeURIComponent(id)}/rcon`,
      { command },
    )
    return body.output ?? ''
  },

  async listFiles(id: string): Promise<ConfigFile[]> {
    const body = await request<{ files: ConfigFile[] }>(
      `/api/instances/${encodeURIComponent(id)}/files`,
    )
    return body.files ?? []
  },

  getFile(
    id: string,
    path: string,
  ): Promise<{ path: string; content: string }> {
    return request(
      `/api/instances/${encodeURIComponent(id)}/files/content?path=${encodeURIComponent(path)}`,
    )
  },

  putFile(id: string, path: string, content: string): Promise<{ ok: boolean }> {
    return request(`/api/instances/${encodeURIComponent(id)}/files/content`, {
      method: 'PUT',
      body: JSON.stringify({ path, content }),
    })
  },
}

export const STATUS_LABELS: Record<InstanceStatus, string> = {
  stopped: '已停止',
  starting: '启动中',
  running: '运行中',
  stopping: '停止中',
  updating: '更新中',
}
