<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { NAlert, NButton, NInput, NSpace } from 'naive-ui'
import { api, type InstanceStatus } from '../api/client'

const props = defineProps<{ instanceId: string; status: InstanceStatus }>()

interface Entry {
  command: string
  output: string
  error: boolean
}

const entries = ref<Entry[]>([])
const command = ref('')
const sending = ref(false)
const container = ref<HTMLElement | null>(null)

// Command history, newest last; historyIndex walks it with ↑ / ↓.
const history = ref<string[]>([])
let historyIndex = -1
let draft = ''

async function scrollToBottom() {
  await nextTick()
  const el = container.value
  if (el) el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' })
}

async function send(raw?: string) {
  const cmd = (raw ?? command.value).trim()
  if (!cmd || sending.value) return
  sending.value = true
  if (history.value[history.value.length - 1] !== cmd) {
    history.value.push(cmd)
  }
  historyIndex = -1
  draft = ''
  command.value = ''
  try {
    const output = await api.rcon(props.instanceId, cmd)
    entries.value.push({ command: cmd, output, error: false })
  } catch (err) {
    entries.value.push({
      command: cmd,
      output: err instanceof Error ? err.message : 'RCON 请求失败',
      error: true,
    })
  } finally {
    sending.value = false
    void scrollToBottom()
  }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowUp') {
    if (history.value.length === 0) return
    event.preventDefault()
    if (historyIndex === -1) {
      draft = command.value
      historyIndex = history.value.length - 1
    } else if (historyIndex > 0) {
      historyIndex -= 1
    }
    command.value = history.value[historyIndex]
  } else if (event.key === 'ArrowDown') {
    if (historyIndex === -1) return
    event.preventDefault()
    if (historyIndex < history.value.length - 1) {
      historyIndex += 1
      command.value = history.value[historyIndex]
    } else {
      historyIndex = -1
      command.value = draft
    }
  }
}
</script>

<template>
  <div>
    <n-alert
      v-if="status !== 'running'"
      type="info"
      :bordered="false"
      style="margin-bottom: 12px"
    >
      实例未在运行，RCON 控制台不可用。启动服务器后再发送命令。
    </n-alert>
    <div ref="container" class="rcon-view mono">
      <div v-if="entries.length === 0" class="rcon-empty">
        在下方输入 RCON 命令，例如 status。↑ / ↓ 可翻历史命令。
      </div>
      <div v-for="(entry, i) in entries" :key="i" class="rcon-entry">
        <div class="rcon-command">&gt; {{ entry.command }}</div>
        <div v-if="entry.output" :class="{ 'rcon-error': entry.error }">
          {{ entry.output }}
        </div>
        <div v-else class="rcon-empty">（无输出）</div>
      </div>
    </div>
    <n-space :size="8" style="margin-top: 12px" :wrap="false">
      <n-input
        v-model:value="command"
        class="mono"
        placeholder="RCON 命令，回车发送"
        :disabled="status !== 'running'"
        @keyup.enter="send()"
        @keydown="onKeydown"
      />
      <n-button
        :disabled="status !== 'running' || !command.trim()"
        :loading="sending"
        @click="send()"
      >
        发送
      </n-button>
      <n-button
        :disabled="status !== 'running'"
        :loading="sending"
        @click="send('status')"
      >
        status
      </n-button>
    </n-space>
  </div>
</template>

<style scoped>
.rcon-view {
  height: 420px;
  overflow-y: auto;
  padding: 12px 14px;
  border: 1px solid rgba(128, 128, 128, 0.25);
  border-radius: 6px;
  background: #16181d;
  color: #d6dae0;
  font-size: 12.5px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-all;
}

.rcon-entry {
  margin-bottom: 10px;
  padding: 2px 4px;
  margin-left: -4px;
  margin-right: -4px;
  border-radius: 3px;
  animation: fp-line-in 600ms var(--fp-ease-out) both;
}

.rcon-command {
  color: #8ab4f8;
}

.rcon-error {
  color: #e88080;
}

.rcon-empty {
  color: #7a828e;
}
</style>
