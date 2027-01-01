// Shared helpers for the log / RCON consoles: line classification for
// colour coding and search-term highlighting.

export type ConsoleLevel = 'error' | 'warn' | 'chat' | 'system' | 'plain'

const ERROR_RE =
  /\b(error|fatal|failed|failure|exception|crash(?:ed)?|segfault|panic|denied|refused|timeout|timed out|unable to|cannot|not found|no such file)\b|错误|失败|崩溃|拒绝|超时/i
const WARN_RE = /\b(warn(?:ing)?|deprecated|retry(?:ing)?|slow|lag|spike)\b|警告|重试/i
// CS2 server log chat lines look like: "Name<12><STEAM_1:0:123><CT>" say "hi"
// or: [ALL] Name: hi / (Counter-Terrorist) Name: hi
const CHAT_RE =
  /"\s*say(_team)?\s*"|^\s*\[(ALL|CT|T|SPEC|TEAM)\]|^\s*\((Counter-Terrorist|Terrorist|Spectator|Dead)\)/i
const SYSTEM_RE =
  /\b(server (?:is|started|stopped)|connection accepted|client connected|client disconnected|map (?:loaded|change)|round (?:start|end)|match (?:start|end)|steamcmd|downloading|installing|update(?:d)?)\b|已启动|已停止|连接|回合/i

export function classifyLine(line: string): ConsoleLevel {
  if (CHAT_RE.test(line)) return 'chat'
  if (ERROR_RE.test(line)) return 'error'
  if (WARN_RE.test(line)) return 'warn'
  if (SYSTEM_RE.test(line)) return 'system'
  return 'plain'
}

export interface Segment {
  text: string
  hit: boolean
}

// Split a line into plain / search-hit segments for <mark> rendering.
// Case-insensitive; empty query returns the whole line as one segment.
export function highlightSegments(line: string, query: string): Segment[] {
  const needle = query.trim().toLowerCase()
  if (!needle) return [{ text: line, hit: false }]
  const haystack = line.toLowerCase()
  const segments: Segment[] = []
  let from = 0
  for (;;) {
    const at = haystack.indexOf(needle, from)
    if (at === -1) break
    if (at > from) segments.push({ text: line.slice(from, at), hit: false })
    segments.push({ text: line.slice(at, at + needle.length), hit: true })
    from = at + needle.length
  }
  if (from < line.length) segments.push({ text: line.slice(from), hit: false })
  return segments.length ? segments : [{ text: line, hit: false }]
}

export function formatClock(ts: number): string {
  const d = new Date(ts)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}
