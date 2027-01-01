<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NForm,
  NModal,
  NSpace,
  NText,
  useMessage,
} from 'naive-ui'
import { api, type Instance } from '../api/client'
import SetupFields from './SetupFields.vue'
import {
  defaultSetupForm,
  toSetupInput,
  type SetupFormModel,
} from './setupModel'

const props = defineProps<{
  show: boolean
  instance: Instance | null
}>()
const emit = defineEmits<{
  'update:show': [show: boolean]
  saved: [instance: Instance]
}>()

const message = useMessage()
const saving = ref(false)
const error = ref('')
const form = reactive<SetupFormModel>(defaultSetupForm())

watch(
  () => props.show,
  (show) => {
    if (!show || !props.instance) return
    error.value = ''
    Object.assign(
      form,
      defaultSetupForm(props.instance.hostname ?? props.instance.name),
      {
        // "***" round-trips safely: the backend keeps the stored token.
        gslt: props.instance.gslt,
        map: props.instance.map ?? 'de_dust2',
        vac: props.instance.vac,
      },
    )
  },
)

async function onSave() {
  if (!props.instance) return
  if (!form.hostname.trim()) {
    message.warning('请输入服务器名称')
    return
  }
  if (!form.maxPlayers || form.maxPlayers < 1 || form.maxPlayers > 64) {
    message.warning('最大人数需在 1–64 之间')
    return
  }
  if (!form.rconPassword) {
    message.warning('请设置 RCON 密码')
    return
  }
  saving.value = true
  error.value = ''
  try {
    const saved = await api.setupInstance(props.instance.id, toSetupInput(form))
    emit('saved', saved)
    emit('update:show', false)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '自动配置失败'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    title="自动配置服务器"
    style="width: 560px; max-width: calc(100vw - 32px)"
    :mask-closable="!saving"
    @update:show="emit('update:show', $event)"
  >
    <n-alert v-if="error" type="error" :bordered="false" style="margin-bottom: 16px">
      {{ error }}
    </n-alert>
    <n-text depth="3" style="display: block; margin-bottom: 16px; font-size: 13px">
      将生成 <span class="mono">game/csgo/cfg/server.cfg</span> 与
      <span class="mono">autoexec.cfg</span>，并按所选地图和模式更新启动参数。
      RCON 密码会一并更新为下方填写的值。
    </n-text>
    <n-form
      :model="form"
      label-placement="left"
      label-width="110"
      require-mark-placement="right-hanging"
    >
      <setup-fields :model="form" />
    </n-form>
    <template #footer>
      <n-space justify="end">
        <n-button :disabled="saving" @click="emit('update:show', false)">
          取消
        </n-button>
        <n-button type="primary" :loading="saving" @click="onSave">
          生成配置
        </n-button>
      </n-space>
    </template>
  </n-modal>
</template>
