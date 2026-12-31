<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NButton, NSpace, NSwitch, NText } from 'naive-ui'

const props = defineProps<{ instanceId: string }>()

interface LogLine {
  ts: number
  line: string
  // Lines arriving live (not the initial replay burst) fade in.
  fresh?: boolean
}

const MAX_LINES = 2000

const lines = ref<LogLine[]>([])
const autoScroll = ref(true)
const connected = ref(false)
const container = ref<HTMLElement | null>(null)

let source: EventSource | null = null
let replaying = true
let replayTimer: number | undefined

function formatTime(ts: number): string {
  const d = new Date(ts)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

async function scrollToBottom() {
  await nextTick()
  const el = container.value
  if (el) el.scrollTop = el.scrollHeight
}

function connect() {
  disconnect()
  // The server replays recent lines on connect; don't animate that burst.
  replaying = true
  window.clearTimeout(replayTimer)
  replayTimer = window.setTimeout(() => {
    replaying = false
  }, 800)
  source = new EventSource(
    `/api/instances/${encodeURIComponent(props.instanceId)}/logs`,
  )
  source.onopen = () => {
    connected.value = true
  }
  source.onmessage = (event) => {
    try {
      const data = JSON.parse(event.data as string) as LogLine
      data.fresh = !replaying
      lines.value.push(data)
      if (lines.value.length > MAX_LINES) {
        lines.value.splice(0, lines.value.length - MAX_LINES)
      }
      if (autoScroll.value) void scrollToBottom()
    } catch {
      // Ignore malformed events (keepalives arrive as comments, not data).
    }
  }
  source.onerror = () => {
    // EventSource reconnects on its own; just reflect the state.
    connected.value = false
  }
}

function disconnect() {
  source?.close()
  source = null
  connected.value = false
}

function clear() {
  lines.value = []
}

watch(autoScroll, (on) => {
  if (on) void scrollToBottom()
})

watch(
  () => props.instanceId,
  () => {
    lines.value = []
    connect()
  },
)

onMounted(connect)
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
          <span class="dot" :class="{ on: connected }" />
          <n-text depth="3" style="font-size: 13px">
            {{ connected ? '已连接' : '连接中…' }}
          </n-text>
        </n-space>
        <n-space align="center" :size="6">
          <n-switch v-model:value="autoScroll" size="small" />
          <n-text depth="3" style="font-size: 13px">自动滚动</n-text>
        </n-space>
      </n-space>
      <n-button size="small" quaternary @click="clear">清空显示</n-button>
    </div>
    <div ref="container" class="log-view mono">
      <div v-if="lines.length === 0" class="log-empty">
        暂无日志。启动或更新实例后，输出会实时显示在这里。
      </div>
      <div v-for="(entry, i) in lines" :key="i" class="log-line" :class="{ fresh: entry.fresh }">
        <span class="log-ts">{{ formatTime(entry.ts) }}</span>
        <span>{{ entry.line }}</span>
      </div>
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

.log-view {
  height: 480px;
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
