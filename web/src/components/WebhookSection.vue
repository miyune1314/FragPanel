<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NCheckbox,
  NCheckboxGroup,
  NForm,
  NFormItem,
  NInput,
  NSelect,
  NSpace,
  NSpin,
  NSwitch,
  NText,
  useMessage,
} from 'naive-ui'
import { roleAtLeast } from '../api/client'
import {
  features2Api,
  WEBHOOK_EVENT_OPTIONS,
  WEBHOOK_TYPE_OPTIONS,
} from '../api/features2'

const message = useMessage()

const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const testing = ref(false)
const canEdit = computed(() => roleAtLeast('admin'))

const form = reactive({
  enabled: false,
  url: '',
  type: 'generic',
  events: [] as string[],
})

/** Keep events returned by the backend even if we don't have a label for them. */
const eventOptions = computed(() => {
  const known = new Set(WEBHOOK_EVENT_OPTIONS.map((option) => option.value))
  const extra = form.events
    .filter((event) => !known.has(event))
    .map((event) => ({ label: event, value: event }))
  return [...WEBHOOK_EVENT_OPTIONS, ...extra]
})

const typeOptions = computed(() => {
  if (WEBHOOK_TYPE_OPTIONS.some((option) => option.value === form.type)) {
    return WEBHOOK_TYPE_OPTIONS
  }
  return [...WEBHOOK_TYPE_OPTIONS, { label: form.type, value: form.type }]
})

async function load() {
  loading.value = true
  try {
    const settings = await features2Api.webhook()
    form.enabled = settings.enabled
    form.url = settings.url
    form.type = settings.type || 'generic'
    form.events = settings.events
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载 Webhook 设置失败'
  } finally {
    loading.value = false
  }
}

function validate(): boolean {
  if (form.enabled && !/^https?:\/\//i.test(form.url.trim())) {
    message.warning('启用通知时，Webhook 地址需以 http:// 或 https:// 开头')
    return false
  }
  if (form.enabled && form.events.length === 0) {
    message.warning('请至少选择一个要通知的事件')
    return false
  }
  return true
}

async function save(): Promise<boolean> {
  if (!validate()) return false
  saving.value = true
  try {
    const saved = await features2Api.updateWebhook({
      enabled: form.enabled,
      url: form.url.trim(),
      type: form.type,
      events: form.events,
    })
    form.enabled = saved.enabled
    form.url = saved.url
    form.type = saved.type || form.type
    form.events = Array.isArray(saved.events) ? saved.events : form.events
    message.success('Webhook 设置已保存')
    return true
  } catch (err) {
    message.error(err instanceof Error ? err.message : '保存 Webhook 设置失败')
    return false
  } finally {
    saving.value = false
  }
}

async function sendTest() {
  // Persist first so the test uses exactly what is on screen.
  if (!(await save())) return
  testing.value = true
  try {
    await features2Api.testWebhook()
    message.success('测试通知已发送，请到接收端确认')
  } catch (err) {
    message.error(err instanceof Error ? err.message : '发送测试通知失败')
  } finally {
    testing.value = false
  }
}

onMounted(load)
</script>

<template>
  <n-card size="small">
    <template #header>Webhook 通知</template>

    <n-text depth="3" style="font-size: 13px; display: block; margin-bottom: 14px">
      实例启动、停止或崩溃时，向你的机器人 / 群聊推送一条通知。
      <template v-if="!canEdit">只有管理员可以修改。</template>
    </n-text>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" @click="load">重试</n-button>
      </n-alert>
      <template v-else>
        <n-form
          :model="form"
          label-placement="left"
          label-width="110"
          require-mark-placement="right-hanging"
        >
          <n-form-item label="启用通知">
            <n-switch v-model:value="form.enabled" :disabled="!canEdit" />
          </n-form-item>
          <n-form-item label="Webhook 地址">
            <n-input
              v-model:value="form.url"
              :disabled="!canEdit"
              placeholder="例如：https://discord.com/api/webhooks/..."
              style="width: 460px; max-width: 100%"
            />
          </n-form-item>
          <n-form-item label="通知类型">
            <n-select
              v-model:value="form.type"
              :options="typeOptions"
              :disabled="!canEdit"
              style="width: 200px"
            />
          </n-form-item>
          <n-form-item label="通知事件">
            <n-checkbox-group v-model:value="form.events" :disabled="!canEdit">
              <n-space :size="[16, 8]" :wrap="true">
                <n-checkbox
                  v-for="option in eventOptions"
                  :key="option.value"
                  :value="option.value"
                  :label="option.label"
                />
              </n-space>
            </n-checkbox-group>
          </n-form-item>
        </n-form>
        <n-space v-if="canEdit" justify="end" :size="8">
          <n-button :loading="testing" :disabled="saving" @click="sendTest">
            保存并发送测试
          </n-button>
          <n-button type="primary" :loading="saving" @click="save">
            保存设置
          </n-button>
        </n-space>
      </template>
    </n-spin>
  </n-card>
</template>
