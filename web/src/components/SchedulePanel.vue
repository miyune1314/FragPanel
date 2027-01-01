<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NEmpty,
  NForm,
  NFormItem,
  NIcon,
  NInput,
  NModal,
  NSelect,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  NText,
  useMessage,
} from 'naive-ui'
import { AddOutline, CreateOutline, TrashOutline } from '@vicons/ionicons5'
import { roleAtLeast } from '../api/client'
import { useUndoable } from '../utils/undo'
import {
  CRON_PRESETS,
  SCHEDULE_ACTION_LABELS,
  featuresApi,
  type Schedule,
  type ScheduleAction,
} from '../api/features'

const props = defineProps<{ instanceId: string }>()

const message = useMessage()
const undoable = useUndoable()

const schedules = ref<Schedule[]>([])
const loading = ref(true)
const loadError = ref('')
const canEdit = computed(() => roleAtLeast('operator'))

const showModal = ref(false)
const saving = ref(false)
const editingId = ref<string | null>(null)
const form = reactive({
  name: '',
  preset: '0 4 * * *',
  cron: '0 4 * * *',
  action: 'restart' as ScheduleAction,
  command: '',
  enabled: true,
})

const presetOptions = [
  ...CRON_PRESETS,
  { label: '自定义 cron 表达式', value: 'custom' },
]
const actionOptions = (
  Object.entries(SCHEDULE_ACTION_LABELS) as [ScheduleAction, string][]
).map(([value, label]) => ({ label, value }))

function formatTime(value: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN')
}

async function load() {
  loading.value = true
  try {
    schedules.value = await featuresApi.listSchedules(props.instanceId)
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载定时任务失败'
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.name = '每日重启'
  form.preset = '0 4 * * *'
  form.cron = '0 4 * * *'
  form.action = 'restart'
  form.command = ''
  form.enabled = true
  showModal.value = true
}

function openEdit(schedule: Schedule) {
  editingId.value = schedule.id
  form.name = schedule.name
  form.cron = schedule.cron
  form.preset = CRON_PRESETS.some((p) => p.value === schedule.cron)
    ? schedule.cron
    : 'custom'
  form.action = schedule.action
  form.command = schedule.command
  form.enabled = schedule.enabled
  showModal.value = true
}

function onPresetChange(value: string) {
  if (value !== 'custom') form.cron = value
}

async function save() {
  if (!form.name.trim()) {
    message.warning('请填写任务名称')
    return
  }
  if (form.action === 'rcon' && !form.command.trim()) {
    message.warning('RCON 任务需要填写命令')
    return
  }
  saving.value = true
  try {
    const input = {
      instanceId: props.instanceId,
      name: form.name.trim(),
      cron: form.cron.trim(),
      action: form.action,
      command: form.action === 'rcon' ? form.command.trim() : '',
      enabled: form.enabled,
    }
    if (editingId.value) {
      await featuresApi.updateSchedule(editingId.value, input)
      message.success('定时任务已更新')
    } else {
      await featuresApi.createSchedule(input)
      message.success('定时任务已创建')
    }
    showModal.value = false
    await load()
  } catch (err) {
    message.error(err instanceof Error ? err.message : '保存失败')
  } finally {
    saving.value = false
  }
}

async function toggleEnabled(schedule: Schedule, enabled: boolean) {
  try {
    await featuresApi.updateSchedule(schedule.id, {
      instanceId: schedule.instanceId,
      name: schedule.name,
      cron: schedule.cron,
      action: schedule.action,
      command: schedule.command,
      enabled,
    })
    schedule.enabled = enabled
  } catch (err) {
    message.error(err instanceof Error ? err.message : '更新失败')
    await load()
  }
}

function onDelete(schedule: Schedule) {
  // Delayed delete: safe to postpone a few seconds, so offer undo instead
  // of a confirm dialog. The row disappears now, the API call runs when
  // the toast expires (or immediately if this panel unmounts).
  const index = schedules.value.findIndex((item) => item.id === schedule.id)
  schedules.value = schedules.value.filter((item) => item.id !== schedule.id)
  undoable.schedule({
    label: `已删除定时任务「${schedule.name}」`,
    execute: () => featuresApi.deleteSchedule(schedule.id),
    restore: () => {
      const next = [...schedules.value]
      next.splice(Math.min(index, next.length), 0, schedule)
      schedules.value = next
    },
    failureText: '删除失败，已恢复',
  })
}

watch(() => props.instanceId, load)
onMounted(load)
</script>

<template>
  <div>
    <div class="panel-head">
      <n-text depth="3" style="font-size: 13px">
        按 cron 表达式定时重启、启停、更新或执行 RCON 命令（服务器本地时间）。
      </n-text>
      <n-button v-if="canEdit" size="small" type="primary" @click="openCreate">
        <template #icon>
          <n-icon><add-outline /></n-icon>
        </template>
        新建任务
      </n-button>
    </div>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
      </n-alert>
      <n-empty
        v-else-if="schedules.length === 0"
        description="还没有定时任务。常见的用法是每天凌晨自动重启一次。"
        style="padding: 32px 0"
      />
      <div v-else class="schedule-list">
        <div v-for="schedule in schedules" :key="schedule.id" class="schedule-row">
          <div class="schedule-main">
            <n-space align="center" :size="8">
              <span class="schedule-name">{{ schedule.name }}</span>
              <n-tag size="small" :bordered="false">
                {{ SCHEDULE_ACTION_LABELS[schedule.action] }}
              </n-tag>
              <span class="mono schedule-cron">{{ schedule.cron }}</span>
            </n-space>
            <n-text depth="3" class="schedule-meta">
              <template v-if="schedule.action === 'rcon'">
                命令 <span class="mono">{{ schedule.command }}</span> ·
              </template>
              下次执行 {{ schedule.enabled ? formatTime(schedule.nextRunAt) : '已停用' }}
              <template v-if="schedule.lastRunAt">
                · 上次 {{ formatTime(schedule.lastRunAt) }}
                <template v-if="schedule.lastResult">
                  （{{ schedule.lastResult }}）
                </template>
              </template>
            </n-text>
          </div>
          <n-space align="center" :size="8">
            <n-switch
              :value="schedule.enabled"
              :disabled="!canEdit"
              size="small"
              @update:value="(v: boolean) => toggleEnabled(schedule, v)"
            />
            <n-button
              v-if="canEdit"
              size="small"
              quaternary
              @click="openEdit(schedule)"
            >
              <template #icon>
                <n-icon><create-outline /></n-icon>
              </template>
            </n-button>
            <n-button
              v-if="canEdit"
              size="small"
              quaternary
              type="error"
              @click="onDelete(schedule)"
            >
              <template #icon>
                <n-icon><trash-outline /></n-icon>
              </template>
            </n-button>
          </n-space>
        </div>
      </div>
    </n-spin>

    <n-modal
      v-model:show="showModal"
      preset="card"
      :title="editingId ? '编辑定时任务' : '新建定时任务'"
      style="max-width: 520px"
    >
      <n-form label-placement="left" label-width="90">
        <n-form-item label="名称">
          <n-input v-model:value="form.name" placeholder="例如：每日重启" />
        </n-form-item>
        <n-form-item label="执行时间">
          <n-select
            v-model:value="form.preset"
            :options="presetOptions"
            @update:value="onPresetChange"
          />
        </n-form-item>
        <n-form-item label="cron">
          <n-input
            v-model:value="form.cron"
            placeholder="分 时 日 月 周，例如 0 4 * * *"
            :disabled="form.preset !== 'custom'"
          />
        </n-form-item>
        <n-form-item label="动作">
          <n-select v-model:value="form.action" :options="actionOptions" />
        </n-form-item>
        <n-form-item v-if="form.action === 'rcon'" label="RCON 命令">
          <n-input
            v-model:value="form.command"
            placeholder="例如：say 服务器将在 1 分钟后重启"
          />
        </n-form-item>
        <n-form-item label="启用">
          <n-switch v-model:value="form.enabled" />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showModal = false">取消</n-button>
          <n-button type="primary" :loading="saving" @click="save">保存</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}

.schedule-list {
  display: flex;
  flex-direction: column;
}

.schedule-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 4px;
  border-bottom: 1px solid rgba(128, 128, 128, 0.18);
}

.schedule-row:last-child {
  border-bottom: none;
}

.schedule-main {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.schedule-name {
  font-weight: 600;
}

.schedule-cron {
  font-size: 12.5px;
  opacity: 0.75;
}

.schedule-meta {
  font-size: 12.5px;
}
</style>
