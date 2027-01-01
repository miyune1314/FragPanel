<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  NButton,
  NInputNumber,
  NSpace,
  NSpin,
  NSwitch,
  NText,
  useMessage,
} from 'naive-ui'
import { roleAtLeast } from '../api/client'
import { features2Api } from '../api/features2'

const props = defineProps<{ instanceId: string }>()

const message = useMessage()

const loading = ref(true)
const saving = ref(false)
const form = reactive({
  enabled: false,
  maxRestarts: 3 as number | null,
  windowMinutes: 10 as number | null,
})
const canEdit = computed(() => roleAtLeast('operator'))

async function load() {
  loading.value = true
  try {
    const settings = await features2Api.autoRestart(props.instanceId)
    form.enabled = settings.enabled
    form.maxRestarts = settings.maxRestarts
    form.windowMinutes = settings.windowMinutes
  } catch {
    // Backend may not expose it yet; keep defaults instead of breaking the page.
    form.enabled = false
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!form.maxRestarts || form.maxRestarts < 1 || form.maxRestarts > 100) {
    message.warning('最大重启次数需在 1–100 之间')
    return
  }
  if (!form.windowMinutes || form.windowMinutes < 1 || form.windowMinutes > 1440) {
    message.warning('统计窗口需在 1–1440 分钟之间')
    return
  }
  saving.value = true
  try {
    const saved = await features2Api.updateAutoRestart(props.instanceId, {
      enabled: form.enabled,
      maxRestarts: form.maxRestarts,
      windowMinutes: form.windowMinutes,
    })
    form.enabled = saved.enabled
    form.maxRestarts = saved.maxRestarts
    form.windowMinutes = saved.windowMinutes
    message.success(
      form.enabled ? '崩溃自动重启已开启' : '崩溃自动重启已关闭',
    )
  } catch (err) {
    message.error(err instanceof Error ? err.message : '保存自动重启设置失败')
  } finally {
    saving.value = false
  }
}

watch(() => props.instanceId, () => void load())
onMounted(load)
</script>

<template>
  <n-spin :show="loading">
    <n-space align="center" :size="14" :wrap="true">
      <n-space align="center" :size="6">
        <n-switch v-model:value="form.enabled" :disabled="!canEdit" size="small" />
        <n-text style="font-size: 13px">崩溃自动重启</n-text>
      </n-space>
      <n-space align="center" :size="6">
        <n-text depth="3" style="font-size: 12.5px">窗口内最多重启</n-text>
        <n-input-number
          v-model:value="form.maxRestarts"
          :min="1"
          :max="100"
          :disabled="!canEdit || !form.enabled"
          size="small"
          class="restart-num" style="width: 96px"
        />
        <n-text depth="3" style="font-size: 12.5px">次 /</n-text>
        <n-input-number
          v-model:value="form.windowMinutes"
          :min="1"
          :max="1440"
          :disabled="!canEdit || !form.enabled"
          size="small"
          class="restart-num" style="width: 96px"
        />
        <n-text depth="3" style="font-size: 12.5px">分钟</n-text>
      </n-space>
      <n-button
        v-if="canEdit"
        size="small"
        type="primary"
        :loading="saving"
        @click="save"
      >
        保存
      </n-button>
      <n-text depth="3" style="font-size: 12.5px">
        服务器进程异常退出时自动拉起，超过上限后停止重试，避免反复崩溃。
        <template v-if="!canEdit">只读角色不能修改。</template>
      </n-text>
    </n-space>
  </n-spin>
</template>

<style scoped>
@media (max-width: 720px) {
  .restart-num {
    width: 76px !important;
  }
}
</style>
