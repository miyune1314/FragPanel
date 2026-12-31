<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NEmpty,
  NGi,
  NGrid,
  NIcon,
  NList,
  NListItem,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  NText,
  NUpload,
  NUploadDragger,
  useDialog,
  useMessage,
  type UploadFileInfo,
} from 'naive-ui'
import {
  CloudUploadOutline,
  DownloadOutline,
  RefreshOutline,
  TrashOutline,
} from '@vicons/ionicons5'
import {
  JOB_STATE_LABELS,
  api,
  isJobBusy,
  type PluginEntry,
  type PluginsInfo,
} from '../api/client'

const props = defineProps<{ instanceId: string }>()

const message = useMessage()
const dialog = useDialog()

const info = ref<PluginsInfo | null>(null)
const loading = ref(true)
const loadError = ref('')
const starting = ref<string | null>(null)
const toggling = ref<string | null>(null)
const deleting = ref<string | null>(null)
const uploading = ref(false)
let timer: number | undefined

const busy = computed(() => (info.value ? isJobBusy(info.value.job.state) : false))

const jobTargetLabel = computed(() =>
  info.value?.job.target === 'counterstrikesharp'
    ? 'CounterStrikeSharp'
    : 'MetaMod',
)

function formatSize(size: number): string {
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
  return `${(size / 1024 / 1024).toFixed(1)} MB`
}

function apply(next: PluginsInfo) {
  const wasBusy = info.value ? isJobBusy(info.value.job.state) : false
  const target =
    next.job.target === 'counterstrikesharp' ? 'CounterStrikeSharp' : 'MetaMod'
  info.value = next
  if (wasBusy && next.job.state === 'done') {
    message.success(`${target} 安装完成，重启服务器后生效`)
  } else if (wasBusy && next.job.state === 'error') {
    message.error(next.job.message || `${target} 安装失败`)
  }
  schedule()
}

function schedule() {
  window.clearInterval(timer)
  if (busy.value) {
    timer = window.setInterval(() => void poll(), 1500)
  }
}

async function poll() {
  try {
    apply(await api.plugins(props.instanceId))
  } catch {
    // Keep polling through transient failures while a job is running.
  }
}

async function load() {
  loading.value = true
  try {
    loadError.value = ''
    apply(await api.plugins(props.instanceId))
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载插件信息失败'
  } finally {
    loading.value = false
  }
}

async function onInstall(target: 'metamod' | 'counterstrikesharp') {
  starting.value = target
  try {
    const next =
      target === 'metamod'
        ? await api.installMetamod(props.instanceId)
        : await api.installCounterStrikeSharp(props.instanceId)
    apply(next)
    message.info(
      `开始安装 ${target === 'metamod' ? 'MetaMod' : 'CounterStrikeSharp'}，进度会在这里更新`,
    )
  } catch (err) {
    message.error(err instanceof Error ? err.message : '启动安装失败')
  } finally {
    starting.value = null
  }
}

async function onToggle(plugin: PluginEntry, enabled: boolean) {
  toggling.value = plugin.name
  try {
    apply(await api.setPluginEnabled(props.instanceId, plugin.name, enabled))
    message.success(
      `插件「${plugin.name}」已${enabled ? '启用' : '禁用'}，重启服务器后生效`,
    )
  } catch (err) {
    message.error(err instanceof Error ? err.message : '切换插件状态失败')
  } finally {
    toggling.value = null
  }
}

function onDelete(plugin: PluginEntry) {
  dialog.error({
    title: '删除插件',
    content: `确定要删除插件「${plugin.name}」吗？其目录会被移除，重启服务器后完全生效。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      deleting.value = plugin.name
      try {
        apply(await api.deletePlugin(props.instanceId, plugin.name))
        message.success(`插件「${plugin.name}」已删除`)
      } catch (err) {
        message.error(err instanceof Error ? err.message : '删除插件失败')
      } finally {
        deleting.value = null
      }
    },
  })
}

async function onUploadChange(options: { file: UploadFileInfo }) {
  const file = options.file.file
  if (!file) return
  if (!file.name.toLowerCase().endsWith('.zip')) {
    message.warning('只支持上传 .zip 插件包')
    return
  }
  uploading.value = true
  try {
    apply(await api.uploadPlugin(props.instanceId, file))
    message.success(`插件包「${file.name}」已解压，重启服务器后生效`)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '上传插件失败')
  } finally {
    uploading.value = false
  }
}

onMounted(load)
onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <n-spin :show="loading">
    <n-alert v-if="loadError" type="error" :bordered="false">
      {{ loadError }}
      <n-button size="small" quaternary type="primary" @click="load">重试</n-button>
    </n-alert>

    <template v-else-if="info">
      <n-alert
        v-if="busy"
        type="info"
        :bordered="false"
        style="margin-bottom: 16px"
      >
        正在{{ JOB_STATE_LABELS[info.job.state].replace('中', '') }}
        {{ jobTargetLabel }}，请稍候…
        <div class="fp-progress" style="margin-top: 10px" />
      </n-alert>
      <n-alert
        v-else-if="info.job.state === 'error' && info.job.message"
        type="error"
        :bordered="false"
        style="margin-bottom: 16px"
      >
        {{ jobTargetLabel }} 安装失败：{{ info.job.message }}
      </n-alert>

      <n-grid cols="1 720:2" :x-gap="16" :y-gap="16" class="fp-stagger">
        <n-gi>
          <n-card size="small">
            <template #header>
              <n-space align="center" :size="10">
                <span>MetaMod:Source</span>
                <n-tag
                  :type="info.metamod.installed ? 'success' : 'default'"
                  size="small"
                  round
                  :bordered="false"
                >
                  {{ info.metamod.installed ? '已安装' : '未安装' }}
                </n-tag>
              </n-space>
            </template>
            <n-text depth="2" style="display: block; margin-bottom: 12px; font-size: 13px">
              插件加载框架，CounterStrikeSharp 的前置依赖。安装时会自动写入
              <span class="mono">gameinfo.gi</span> 搜索路径。
            </n-text>
            <n-button
              :type="info.metamod.installed ? 'default' : 'primary'"
              :loading="starting === 'metamod' || (busy && info.job.target === 'metamod')"
              :disabled="busy"
              @click="onInstall('metamod')"
            >
              <template #icon>
                <n-icon><download-outline /></n-icon>
              </template>
              {{ info.metamod.installed ? '重新安装' : '一键安装' }}
            </n-button>
          </n-card>
        </n-gi>

        <n-gi>
          <n-card size="small">
            <template #header>
              <n-space align="center" :size="10">
                <span>CounterStrikeSharp</span>
                <n-tag
                  :type="info.counterStrikeSharp.installed ? 'success' : 'default'"
                  size="small"
                  round
                  :bordered="false"
                >
                  {{ info.counterStrikeSharp.installed ? '已安装' : '未安装' }}
                </n-tag>
              </n-space>
            </template>
            <n-text depth="2" style="display: block; margin-bottom: 12px; font-size: 13px">
              C# 插件框架（自带运行时），下方插件列表即由它加载。
              <template v-if="!info.metamod.installed">
                需先安装 MetaMod 才能安装它。
              </template>
            </n-text>
            <n-button
              :type="info.counterStrikeSharp.installed ? 'default' : 'primary'"
              :loading="
                starting === 'counterstrikesharp' ||
                (busy && info.job.target === 'counterstrikesharp')
              "
              :disabled="busy || !info.metamod.installed"
              @click="onInstall('counterstrikesharp')"
            >
              <template #icon>
                <n-icon><download-outline /></n-icon>
              </template>
              {{ info.counterStrikeSharp.installed ? '重新安装' : '一键安装' }}
            </n-button>
          </n-card>
        </n-gi>
      </n-grid>

      <div class="plugins-head">
        <n-text strong>插件列表</n-text>
        <n-button size="small" quaternary :loading="loading" @click="load">
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          刷新
        </n-button>
      </div>

      <n-empty
        v-if="info.plugins.length === 0"
        description="还没有插件。装好 CounterStrikeSharp 后，把插件 zip 上传到下方即可。"
        size="small"
        style="padding: 32px 8px"
      />
      <n-list v-else bordered class="fp-stagger">
        <n-list-item v-for="plugin in info.plugins" :key="plugin.name">
          <div class="plugin-row">
            <n-space align="center" :size="12">
              <span class="plugin-name">{{ plugin.name }}</span>
              <n-text depth="3" style="font-size: 12px">
                {{ formatSize(plugin.size) }}
              </n-text>
              <n-tag
                :type="plugin.enabled ? 'success' : 'default'"
                size="small"
                round
                :bordered="false"
              >
                {{ plugin.enabled ? '已启用' : '已禁用' }}
              </n-tag>
            </n-space>
            <n-space align="center" :size="12" :wrap="false">
              <n-switch
                :value="plugin.enabled"
                :loading="toggling === plugin.name"
                :disabled="toggling !== null"
                @update:value="onToggle(plugin, $event)"
              />
              <n-button
                size="small"
                quaternary
                type="error"
                :loading="deleting === plugin.name"
                @click="onDelete(plugin)"
              >
                <template #icon>
                  <n-icon><trash-outline /></n-icon>
                </template>
                删除
              </n-button>
            </n-space>
          </div>
        </n-list-item>
      </n-list>

      <n-upload
        accept=".zip"
        :default-upload="false"
        :show-file-list="false"
        :disabled="uploading"
        style="margin-top: 16px"
        @change="onUploadChange"
      >
        <n-upload-dragger>
          <div class="upload-inner">
            <n-icon size="28" :depth="3">
              <cloud-upload-outline />
            </n-icon>
            <n-text depth="2">
              {{ uploading ? '正在上传并解压…' : '点击或拖拽插件 .zip 到这里上传' }}
            </n-text>
            <n-text depth="3" style="font-size: 12px">
              解压到 addons/counterstrikesharp/plugins/，重启服务器后生效
            </n-text>
          </div>
        </n-upload-dragger>
      </n-upload>
    </template>
  </n-spin>
</template>

<style scoped>
.plugins-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 20px 0 10px;
}

.plugin-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.plugin-name {
  font-weight: 600;
}

.upload-inner {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 12px 0;
}
</style>
