<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NButton, NIcon, NInput, NSpace, NSwitch, NText, useMessage } from 'naive-ui'
import { SearchOutline } from '@vicons/ionicons5'
import { featuresApi } from '../api/features'
import { copyToClipboard } from '../utils/clipboard'
import { classifyLine, formatClock, highlightSegments } from '../utils/console'

const props = defineProps<{ instanceId: string }>()

interface LogLine {
  ts: number
  line: string
  // Lines arriving live (not the initial replay burst) fade in.
  fresh?: boolean
}

const MAX_LINES = 2000

const message = useMessage()

const lines = ref<LogLine[]>([])
const autoScroll = ref(true)
const connected = ref(false)
// 'connecting' first attempt, 'reconnecting' after a drop (with attempt #).
const connectionState = ref<'connecting' | 'connected' | 'reconnecting'>('connecting')
const reconnectAttempt = ref(0)
const reconnectInSeconds = ref(0)
const container = ref<HTMLElement | null>(null)
const query = ref('')
const searching = ref(false)
// Non-null while showing server-side search results instead of the live tail.
const searchResults = ref<LogLine[] | null>(null)
const atBottom = ref(true)
const paused = ref(false)
let pendingLines: LogLine[] = []
let flushQueued = false

function flushPending() {
  flushQueued = false
  if (!pendingLines.length) return
  lines.value.push(...pendingLines)
  pendingLines = []
  if (lines.value.length > MAX_LINES) {
    lines.value.splice(0, lines.value.length - MAX_LINES)
  }
  if (autoScroll.value && !paused.value) void scrollToBottom()
}

function queueLine(data: LogLine) {
  pendingLines.push(data)
  if (!flushQueued) {
    flushQueued = true
    // Batch bursts (SteamCMD output) into one render per frame.
    requestAnimationFrame(flushPending)
  }
}

function onScroll() {
  const el = container.value
  if (!el) return
  atBottom.value = el.scrollHeight - el.scrollTop - el.clientHeight < 40
  // Scrolling up to read history pauses the tail; back at bottom resumes.
  if (!atBottom.value) paused.value = true
  else paused.value = false
}

async function copyVisible() {
  const text = visibleLines.value
    .map((entry) => `[${formatClock(entry.ts)}] ${entry.line}`)
    .join('\n')
  if (!text) return
  const ok = await copyToClipboard(text)
  if (ok) message.success('已复制可见日志')
  else message.error('复制失败，请手动选择')
}

const visibleLines = computed<LogLine[]>(() => {
  if (searchResults.value) return searchResults.value
  const needle = query.value.trim().toLowerCase()
  if (!needle) return lines.value
  return lines.value.filter((entry) =>
    entry.line.toLowerCase().includes(needle),
  )
})

const matchText = computed(() => {
  if (searchResults.value) {
    return `服务器搜索结果 ${searchResults.value.length} 行`
  }
  if (!query.value.trim()) return ''
  return `匹配 ${visibleLines.value.length} / ${lines.value.length} 行`
})

async function searchOnServer() {
  const needle = query.value.trim()
  if (!needle) {
    searchResults.value = null
    return
  }
  searching.value = true
  try {
    const result = await featuresApi.searchLogs(props.instanceId, needle)
    searchResults.value = result.lines
  } catch (err) {
    message.error(err instanceof Error ? err.message : '搜索失败')
  } finally {
    searching.value = false
  }
}

function clearSearch() {
  query.value = ''
  searchResults.value = null
}

let source: EventSource | null = null
let replaying = true
let replayTimer: number | undefined
let reconnectTimer: number | undefined
let countdownTimer: number | undefined
let stopped = false
// Keys of lines already shown, so the server's replay burst after a
// reconnect does not duplicate the tail. Only consulted while replaying.
let knownKeys = new Set<string>()
const lineKey = (entry: LogLine) => `${entry.ts}\u0000${entry.line}`

const formatTime = formatClock

async function scrollToBottom() {
  await nextTick()
  const el = container.value
  if (el) el.scrollTop = el.scrollHeight
}

function connect() {
  window.clearTimeout(reconnectTimer)
  window.clearInterval(countdownTimer)
  source?.close()
  connectionState.value = reconnectAttempt.value > 0 ? 'reconnecting' : 'connecting'
  // The server replays recent lines on connect; don't animate that burst,
  // and drop replayed lines we already have (reconnect case).
  replaying = true
  knownKeys = new Set(lines.value.map(lineKey))
  window.clearTimeout(replayTimer)
  replayTimer = window.setTimeout(() => {
    replaying = false
    knownKeys.clear()
  }, 800)
  source = new EventSource(
    `/api/instances/${encodeURIComponent(props.instanceId)}/logs`,
  )
  source.onopen = () => {
    connected.value = true
    connectionState.value = 'connected'
    reconnectAttempt.value = 0
  }
  source.onmessage = (event) => {
    try {
      const data = JSON.parse(event.data as string) as LogLine
      if (replaying && knownKeys.has(lineKey(data))) return
      data.fresh = !replaying
      queueLine(data)
    } catch {
      // Ignore malformed events (keepalives arrive as comments, not data).
    }
  }
  source.onerror = () => {
    // Take over reconnection ourselves: EventSource's built-in retry has a
    // fixed, opaque interval and never gives up or reports progress.
    connected.value = false
    source?.close()
    source = null
    if (stopped) return
    reconnectAttempt.value += 1
    connectionState.value = 'reconnecting'
    // Exponential backoff 1s -> 30s cap, +/-25% jitter.
    const base = Math.min(1000 * 2 ** (reconnectAttempt.value - 1), 30000)
    const delay = Math.round(base * (0.75 + Math.random() * 0.5))
    reconnectInSeconds.value = Math.ceil(delay / 1000)
    window.clearInterval(countdownTimer)
    countdownTimer = window.setInterval(() => {
      reconnectInSeconds.value = Math.max(0, reconnectInSeconds.value - 1)
    }, 1000)
    window.clearTimeout(reconnectTimer)
    reconnectTimer = window.setTimeout(connect, delay)
  }
}

function reconnectNow() {
  reconnectAttempt.value = 0
  connect()
}

function disconnect() {
  stopped = true
  window.clearTimeout(reconnectTimer)
  window.clearInterval(countdownTimer)
  source?.close()
  source = null
  connected.value = false
}

function clear() {
  lines.value = []
  clearSearch()
}

watch(autoScroll, (on) => {
  if (on) void scrollToBottom()
})

watch(
  () => props.instanceId,
  () => {
    lines.value = []
    clearSearch()
    stopped = false
    reconnectAttempt.value = 0
    connect()
  },
)

onMounted(() => {
  stopped = false
  connect()
})
onBeforeUnmount(() => {
  window.clearTimeout(replayTimer)
  disconnect()
})
</script>

<template>
  <div>
    <div class="log-toolbar">
      <n-space align="center" :size="16">
        <n-space align="center" :size="6">
          <span
            class="dot"
            :class="{ on: connected, warn: connectionState === 'reconnecting' }"
          />
          <n-text depth="3" style="font-size: 13px">
            <template v-if="connected">已连接</template>
            <template v-else-if="connectionState === 'reconnecting'">
              连接已断开，{{ reconnectInSeconds }} 秒后重连（第
              {{ reconnectAttempt }} 次）
            </template>
            <template v-else>连接中…</template>
          </n-text>
          <n-button
            v-if="connectionState === 'reconnecting'"
            size="tiny"
            quaternary
            type="primary"
            @click="reconnectNow"
          >
            立即重连
          </n-button>
        </n-space>
        <n-space align="center" :size="6">
          <n-switch v-model:value="autoScroll" size="small" />
          <n-text depth="3" style="font-size: 13px">自动滚动</n-text>
        </n-space>
      </n-space>
      <n-space align="center" :size="8">
        <n-input
          v-model:value="query"
          size="small"
          clearable
          data-fp-search
          placeholder="搜索日志（输入即过滤，回车查服务器）"
          style="width: 300px; max-width: 60vw"
          @keyup.enter="searchOnServer"
          @clear="clearSearch"
        >
          <template #prefix>
            <n-icon><search-outline /></n-icon>
          </template>
        </n-input>
        <n-button
          size="small"
          :loading="searching"
          :disabled="!query.trim()"
          @click="searchOnServer"
        >
          服务器搜索
        </n-button>
        <n-text v-if="matchText" depth="3" style="font-size: 12.5px">
          {{ matchText }}
        </n-text>
        <n-button size="small" quaternary :disabled="!visibleLines.length" @click="copyVisible">
          复制
        </n-button>
        <n-button size="small" quaternary @click="clear">清空显示</n-button>
      </n-space>
    </div>
    <div class="log-wrap">
    <div ref="container" class="log-view mono" @scroll.passive="onScroll">
      <div v-if="visibleLines.length === 0" class="log-empty">
        {{
          query.trim()
            ? '没有匹配的日志行。'
            : '暂无日志。启动或更新实例后，输出会实时显示在这里。'
        }}
      </div>
      <div
        v-for="(entry, i) in visibleLines"
        :key="i"
        class="log-line"
        :class="[`lvl-${classifyLine(entry.line)}`, { fresh: entry.fresh }]"
      >
        <span class="log-ts">{{ formatTime(entry.ts) }}</span>
        <span><template v-for="(seg, j) in highlightSegments(entry.line, query)" :key="j"><mark v-if="seg.hit" class="log-hit">{{ seg.text }}</mark><template v-else>{{ seg.text }}</template></template></span>
      </div>
    </div>
    <n-button
      v-if="!atBottom"
      class="log-bottom-btn"
      size="small"
      type="primary"
      @click="paused = false; scrollToBottom()"
    >
      回到底部{{ paused ? '（已暂停滚动）' : '' }}
    </n-button>
    </div>
  </div>
</template>

<style scoped>
.log-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #c2c2c2;
  transition: background-color var(--fp-motion-base) var(--fp-ease-in-out);
}

.dot.on {
  background: #18a058;
  animation: fp-dot-pulse 2s var(--fp-ease-out) infinite;
}

.dot.warn {
  background: #f0a020;
  animation: fp-dot-pulse-warn 1.2s var(--fp-ease-out) infinite;
}

@media (max-width: 720px) {
  .log-toolbar {
    flex-direction: column;
    align-items: stretch;
    gap: 8px;
  }
  .log-view {
    height: 60vh;
  }
}

.log-wrap {
  position: relative;
}

.log-bottom-btn {
  position: absolute;
  right: 12px;
  bottom: 12px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.35);
}

.log-view {
  height: 480px;
  overscroll-behavior: contain;
  -webkit-overflow-scrolling: touch;
  overflow-y: auto;
  padding: 12px 14px;
  border: 1px solid rgba(128, 128, 128, 0.25);
  border-radius: 6px;
  background: #16181d;
  color: #d6dae0;
  font-size: 12.5px;
  line-height: 1.55;
}

.log-line {
  white-space: pre-wrap;
  word-break: break-all;
  padding: 0 4px;
  margin: 0 -4px;
  border-radius: 3px;
  /* Skip off-screen lines: keeps 2000-line tails smooth on phones. */
  content-visibility: auto;
  contain-intrinsic-size: auto 20px;
}

.log-line.lvl-error {
  color: #ff9d9d;
  background: rgba(208, 48, 80, 0.12);
}
.log-line.lvl-warn {
  color: #ffd479;
}
.log-line.lvl-chat {
  color: #9be7c4;
}
.log-line.lvl-system {
  color: #8ab4f8;
}

.log-hit {
  background: #f0a020;
  color: #16181d;
  border-radius: 2px;
  padding: 0 1px;
}

@media (max-width: 720px) {
  .log-view {
    font-size: 11.5px;
    line-height: 1.5;
    padding: 10px;
  }
  .log-ts {
    margin-right: 6px;
  }
}

.log-line.fresh {
  animation: fp-line-in 600ms var(--fp-ease-out) both;
}

.log-ts {
  color: #7a828e;
  margin-right: 10px;
  user-select: none;
}

.log-empty {
  color: #7a828e;
  font-family: inherit;
}
</style>
