<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NEmpty,
  NGrid,
  NGridItem,
  NSpace,
  NSpin,
  NText,
  useDialog,
  useMessage,
} from 'naive-ui'
import { roleAtLeast, type InstanceStatus } from '../api/client'
import { features2Api, type Preset } from '../api/features2'

const props = defineProps<{ instanceId: string; status: InstanceStatus }>()

const message = useMessage()
const dialog = useDialog()

const presets = ref<Preset[]>([])
const loading = ref(true)
const loadError = ref('')
const applyingKey = ref('')
const canEdit = computed(() => roleAtLeast('operator'))

async function load() {
  loading.value = true
  try {
    presets.value = await features2Api.presets()
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载比赛模式失败'
  } finally {
    loading.value = false
  }
}

function onApply(preset: Preset) {
  dialog.warning({
    title: '应用比赛模式',
    content:
      props.status === 'running'
        ? `确定要把「${preset.name}」应用到当前实例吗？运行中的对局可能会被重置。`
        : `确定要把「${preset.name}」应用到当前实例吗？下次启动时生效。`,
    positiveText: '应用',
    negativeText: '取消',
    onPositiveClick: async () => {
      applyingKey.value = preset.key
      try {
        await features2Api.applyPreset(props.instanceId, preset.key)
        message.success(`已应用「${preset.name}」`)
      } catch (err) {
        message.error(err instanceof Error ? err.message : '应用失败')
      } finally {
        applyingKey.value = ''
      }
    },
  })
}

watch(() => props.instanceId, () => void load())
onMounted(load)
</script>

<template>
  <div>
    <n-text depth="3" style="font-size: 13px; display: block; margin-bottom: 14px">
      一键切换比赛模式（竞技、休闲、死斗、练枪等预设配置）。
      {{ status === 'running' ? '实例运行中，应用后立即下发到服务器。' : '实例未运行，应用后下次启动时生效。' }}
      <template v-if="!canEdit">只读角色不能应用预设。</template>
    </n-text>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" @click="load">重试</n-button>
      </n-alert>
      <n-empty
        v-else-if="presets.length === 0"
        description="后端还没有提供任何比赛模式预设。"
        style="padding: 32px 0"
      />
      <n-grid v-else :x-gap="14" :y-gap="14" cols="1 s:2 l:3" responsive="screen">
        <n-grid-item v-for="preset in presets" :key="preset.key">
          <n-card size="small" class="preset-card" style="height: 100%">
            <template #header>{{ preset.name }}</template>
            <n-text depth="2" style="font-size: 13px; display: block; min-height: 40px">
              {{ preset.description || '暂无说明。' }}
            </n-text>
            <template #footer>
              <n-space justify="space-between" align="center">
                <n-text depth="3" class="mono" style="font-size: 12px">
                  {{ preset.key }}
                </n-text>
                <n-button
                  size="small"
                  type="primary"
                  :disabled="!canEdit"
                  :loading="applyingKey === preset.key"
                  @click="onApply(preset)"
                >
                  应用此模式
                </n-button>
              </n-space>
            </template>
          </n-card>
        </n-grid-item>
      </n-grid>
    </n-spin>
  </div>
</template>

<style scoped>
.preset-card {
  display: flex;
  flex-direction: column;
}
.preset-card :deep(.n-card__content) {
  flex: 1;
}
</style>
