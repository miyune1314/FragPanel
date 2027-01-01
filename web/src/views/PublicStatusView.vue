<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { NAlert, NCard, NDescriptions, NDescriptionsItem, NSpin, NTag, NText } from 'naive-ui'
import { STATUS_LABELS, type InstanceStatus } from '../api/client'
import { featuresApi, type PublicStatus } from '../api/features'

const props = defineProps<{ token: string }>()

const status = ref<PublicStatus | null>(null)
const loading = ref(true)
const error = ref('')
let timer: number | undefined

const statusLabel = computed(() => {
  const value = status.value?.status as InstanceStatus | undefined
  return value && value in STATUS_LABELS ? STATUS_LABELS[value] : (value ?? '—')
})

const statusType = computed(() => {
  switch (status.value?.status) {
    case 'running':
      return 'success'
    case 'updating':
    case 'starting':
    case 'stopping':
      return 'warning'
    default:
      return 'default'
  }
})

const playersText = computed(() => {
  const value = status.value
  if (!value || value.players === null) return '—'
  return value.maxPlayers === null || value.maxPlayers <= 0
    ? `${value.players}`
    : `${value.players} / ${value.maxPlayers}`
})

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    status.value = await featuresApi.publicStatus(props.token)
    error.value = ''
  } catch (err) {
    error.value =
      err instanceof Error && err.message
        ? err.message
        : '链接无效或已被撤销'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
  timer = window.setInterval(() => {
    if (!document.hidden) void load(true)
  }, 15000)
})

onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <div class="public-status">
    <n-spin :show="loading">
      <n-alert v-if="error" type="error" :bordered="false">
        {{ error }}
      </n-alert>
      <n-card v-else-if="status" size="large" class="status-card">
        <template #header>
          <span class="status-name">{{ status.name }}</span>
        </template>
        <template #header-extra>
          <n-tag :type="statusType" :bordered="false">{{ statusLabel }}</n-tag>
        </template>
        <n-descriptions :column="1" label-placement="left">
          <n-descriptions-item label="当前地图">
            <span class="mono">{{ status.map ?? '—' }}</span>
          </n-descriptions-item>
          <n-descriptions-item label="玩家">
            {{ playersText }}
          </n-descriptions-item>
          <n-descriptions-item label="连接端口">
            <span class="mono">{{ status.port }}</span>
          </n-descriptions-item>
        </n-descriptions>
        <n-text depth="3" class="status-updated">
          更新于 {{ new Date(status.updatedAt).toLocaleString('zh-CN') }} ·
          每 15 秒自动刷新
        </n-text>
      </n-card>
    </n-spin>
  </div>
</template>

<style scoped>
.public-status {
  min-height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px 16px;
  box-sizing: border-box;
}

.status-card {
  width: min(440px, calc(100vw - 32px));
  max-width: 100%;
}

.status-name {
  font-size: 20px;
  font-weight: 600;
}

.status-updated {
  display: block;
  margin-top: 16px;
  font-size: 12.5px;
}
</style>
