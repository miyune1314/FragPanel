// Shared helpers for the log / RCON consoles: ANSI stripping, line
// classification for colour coding, SteamCMD progress parsing, folding of
// progress/duplicate runs, search-term highlighting and log export.

export type ConsoleLevel =
  | 'error'
  | 'warn'
  | 'success'
  | 'chat'
  | 'system'
  | 'noise'
  | 'plain'

// CSI sequences, OSC sequences (BEL- or ST-terminated), two-byte escapes
// and stray control characters. The backend strips these at the source,
// but replayed buffers from older versions and RCON output can still
// carry them, and a literal "[0m" in the console helps nobody.
// eslint-disable-next-line no-control-regex
const ANSI_RE =
  /\u001b\[[0-9;?]*[ -/]*[@-~]|\u001b\][^\u0007\u001b]*(?:\u0007|\u001b\\)|\u001b[@-Z\\-_]|[\u0000-\u0008\u000b\u000c\u000e-\u001f\u007f]/g

export function stripAnsi(line: string): string {
  return line.replace(ANSI_RE, '').replace(/\s+$/, '')
}

const ERROR_RE =
  /\b(error|fatal|failed|failure|exception|crash(?:ed)?|segfault|panic|denied|refused|timeout|timed out|unable to|cannot|not found|no such file)\b|错误|失败|崩溃|拒绝|超时/i
const WARN_RE = /\b(warn(?:ing)?|deprecated|retry(?:ing)?|slow|lag|spike)\b|警告|重试/i
// Key events worth spotting while scrolling: install finished, server up.
const SUCCESS_RE =
  /\bsuccess(?:!|ful|fully)?\b|fully installed|已完成|安装完成|启动成功|更新完成/i
// CS2 server log chat lines look like: "Name<12><STEAM_1:0:123><CT>" say "hi"
// or: [ALL] Name: hi / (Counter-Terrorist) Name: hi
const CHAT_RE =
  /"\s*say(_team)?\s*"|^\s*\[(ALL|CT|T|SPEC|TEAM)\]|^\s*\((Counter-Terrorist|Terrorist|Spectator|Dead)\)/i
const SYSTEM_RE =
  /\b(server (?:is|started|stopped)|connection accepted|client connected|client disconnected|map (?:loaded|change)|round (?:start|end)|match (?:start|end)|steamcmd|downloading|installing|update(?:d)?)\b|已启动|已停止|连接|回合/i
// Known-harmless CS2 / SteamCMD startup noise. A stock dedicated server
// prints all of these on every boot (missing optional gamemode cfg, cvars
// removed in CS2 still present in shipped cfgs, renderdoc/locale/dxlevel
// probes on a headless box, Steam interface touched before init). Painting
// them red buries the real failures, so they render muted grey instead.
// Keep patterns narrow: FATAL ERROR / failed-to-load-module lines must
// stay error, so nothing here may match a generic "failed" or "dlopen".
const NOISE_RES: RegExp[] = [
  // exec: couldn't exec '{*}cfg/gamemode_competitive_server.cfg', ...
  /couldn't exec\b.*\bgamemode_\w+_server\.cfg\b/i,
  // Unknown command 'mp_weapons_glow_on_ground'! (legacy cvars in cfgs)
  /^\s*unknown command\b/i,
  // [S_API FAIL] Tried to access Steam interface SteamUtils010 before
  // SteamAPI_Init succeeded. (server still logs on to Steam right after)
  /\[S_API FAIL\].*before SteamAPI_Init/i,
  // dlopen failed / failed to dlopen ... librenderdoc.so, got (nil)
  /\blibrenderdoc\.so\b/i,
  // WARNING: setlocale('en_US.UTF-8') failed, using locale: 'C'. ...
  /\bsetlocale\(.*\) failed\b/i,
  /^\s*USRLOCAL path not found!?\s*$/i,
  // Trying to set dxlevel (111) which is higher than the card can support
  /\btrying to set dxlevel\b/i,
  // GameTypes: could not find matching game mode value of "" ...
  /\bcould not find matching game mode value\b/i,
  // Entry player was not found in surfaceproperties_footsteps.txt
  /\bwas not found in surfaceproperties_\w+\.txt\b/i,
  // Steam Universe is invalid ... / ResetBreakpadAppId: Universe is 0 ...
  /\bsteam universe is invalid\b|^\s*ResetBreakpadAppId:/i,
  // Looks like steam didn't shutdown cleanly, scheduling immediate update
  /\bsteam didn't shutdown cleanly\b/i,
  // CCompatManager::UpdateInvalidPlatformTracking: ignoring k_nAppIdAll
  /\bUpdateInvalidPlatformTracking\b/i,
]

export function classifyLine(line: string): ConsoleLevel {
  if (CHAT_RE.test(line)) return 'chat'
  if (NOISE_RES.some((re) => re.test(line))) return 'noise'
  if (/^\s*warn(?:ing)?\b/i.test(line)) return 'warn'
  if (ERROR_RE.test(line)) return 'error'
  if (SUCCESS_RE.test(line)) return 'success'
  if (WARN_RE.test(line)) return 'warn'
  if (SYSTEM_RE.test(line)) return 'system'
  return 'plain'
}

// --- SteamCMD / download progress -------------------------------------------

export interface ProgressInfo {
  /** 0-100 */
  percent: number
  /** Human label, e.g. 校验文件 / 下载中 */
  label: string
  doneBytes?: number
  totalBytes?: number
}

// Update state (0x5) verifying install, progress: 7.19 (5116040322 / 71146539492)
// Update state (0x61) downloading, progress: 42.00 (123 / 456)
const STEAM_PROGRESS_RE =
  /Update state \(0x[0-9a-f]+\)\s+([^,]+),\s*progress:\s*([\d.]+)(?:\s*\((\d+)\s*\/\s*(\d+)\))?/i
// [  0%] Checking for available updates... / [----] Verifying installation...
const BRACKET_PROGRESS_RE = /^\[\s*(\d+(?:\.\d+)?)%\]\s*(.*)$/

const STEAM_LABELS: Record<string, string> = {
  'verifying install': '校验文件',
  downloading: '下载中',
  'preallocating': '预分配空间',
  'committing': '写入文件',
  'reconfiguring': '重新配置',
  'validating': '校验文件',
}

export function parseProgress(rawLine: string): ProgressInfo | null {
  const line = stripAnsi(rawLine).trim()
  const steam = STEAM_PROGRESS_RE.exec(line)
  if (steam) {
    const state = steam[1].trim().toLowerCase()
    return {
      percent: clampPercent(parseFloat(steam[2])),
      label: STEAM_LABELS[state] ?? steam[1].trim(),
      doneBytes: steam[3] ? Number(steam[3]) : undefined,
      totalBytes: steam[4] ? Number(steam[4]) : undefined,
    }
  }
  const bracket = BRACKET_PROGRESS_RE.exec(line)
  if (bracket) {
    return {
      percent: clampPercent(parseFloat(bracket[1])),
      label: bracket[2].trim() || '处理中',
    }
  }
  return null
}

function clampPercent(value: number): number {
  if (!Number.isFinite(value)) return 0
  return Math.min(100, Math.max(0, value))
}

export function formatBytes(bytes?: number): string {
  if (bytes === undefined || !Number.isFinite(bytes)) return ''
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let value = bytes
  let unit = 0
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit++
  }
  return `${value >= 100 ? value.toFixed(0) : value.toFixed(1)} ${units[unit]}`
}

// --- Folding progress / duplicate runs --------------------------------------

export interface TimedLine {
  ts: number
  line: string
  fresh?: boolean
}

export type ConsoleRow =
  | { kind: 'line'; key: string; entry: TimedLine; text: string }
  | {
      kind: 'progress'
      key: string
      entries: TimedLine[]
      latest: ProgressInfo
      firstTs: number
      lastTs: number
      /** bytes/sec across the run, when byte counts are available */
      speed?: number
      /** seconds remaining at the current speed */
      etaSeconds?: number
    }
  | { kind: 'dup'; key: string; entries: TimedLine[]; text: string }

// Collapse a raw line list for display: consecutive progress lines become
// one progress row (updated in place as new samples arrive), consecutive
// identical lines become one row with a repeat count. Key events
// (success/error) are never folded into a duplicate run. When `fold` is
// false every line is its own row (still ANSI-stripped).
export function foldLines(entries: TimedLine[], fold = true): ConsoleRow[] {
  const rows: ConsoleRow[] = []
  let i = 0
  while (i < entries.length) {
    const entry = entries[i]
    const text = stripAnsi(entry.line)
    const progress = fold ? parseProgress(text) : null
    if (progress) {
      const run: TimedLine[] = [entry]
      let latest = progress
      let j = i + 1
      while (j < entries.length) {
        const next = parseProgress(entries[j].line)
        if (!next) break
        run.push(entries[j])
        latest = next
        j++
      }
      rows.push(progressRow(run, latest))
      i = j
      continue
    }
    if (fold && classifyLine(text) !== 'success' && classifyLine(text) !== 'error') {
      let j = i + 1
      while (j < entries.length && stripAnsi(entries[j].line) === text) j++
      if (j - i > 1) {
        rows.push({
          kind: 'dup',
          key: `dup-${entry.ts}-${i}`,
          entries: entries.slice(i, j),
          text,
        })
        i = j
        continue
      }
    }
    rows.push({ kind: 'line', key: `line-${entry.ts}-${i}`, entry, text })
    i++
  }
  return rows
}

function progressRow(
  run: TimedLine[],
  latest: ProgressInfo,
): Extract<ConsoleRow, { kind: 'progress' }> {
  const first = parseProgress(run[0].line)
  const firstTs = run[0].ts
  const lastTs = run[run.length - 1].ts
  let speed: number | undefined
  let etaSeconds: number | undefined
  if (
    first?.doneBytes !== undefined &&
    latest.doneBytes !== undefined &&
    latest.totalBytes !== undefined &&
    lastTs > firstTs &&
    latest.doneBytes > first.doneBytes
  ) {
    speed = ((latest.doneBytes - first.doneBytes) / (lastTs - firstTs)) * 1000
    if (speed > 0 && latest.doneBytes < latest.totalBytes) {
      etaSeconds = (latest.totalBytes - latest.doneBytes) / speed
    }
  }
  return {
    kind: 'progress',
    key: `progress-${firstTs}`,
    entries: run,
    latest,
    firstTs,
    lastTs,
    speed,
    etaSeconds,
  }
}

export function formatEta(seconds?: number): string {
  if (seconds === undefined || !Number.isFinite(seconds)) return ''
  if (seconds < 60) return `约 ${Math.ceil(seconds)} 秒`
  if (seconds < 3600) return `约 ${Math.ceil(seconds / 60)} 分钟`
  return `约 ${(seconds / 3600).toFixed(1)} 小时`
}

// --- Search highlighting / export -------------------------------------------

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

// Plain-text rendering for copy/export: timestamps kept, ANSI stripped,
// progress runs kept verbatim (an exported log should show what happened).
export function linesToText(entries: TimedLine[]): string {
  return entries
    .map((entry) => `[${formatClock(entry.ts)}] ${stripAnsi(entry.line)}`)
    .join('\n')
}

export function downloadTextFile(filename: string, text: string): void {
  const blob = new Blob([text], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}

export function exportFilename(prefix: string): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  const stamp = `${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}-${pad(d.getHours())}${pad(d.getMinutes())}${pad(d.getSeconds())}`
  return `${prefix}-${stamp}.log`
}
