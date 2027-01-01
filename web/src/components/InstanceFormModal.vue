<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NModal,
  NSpace,
  NSwitch,
  NText,
  type FormInst,
  type FormRules,
} from 'naive-ui'
import { api, type Instance, type InstanceInput } from '../api/client'

const props = defineProps<{
  show: boolean
  /** null creates a new instance, otherwise edits this one. */
  instance: Instance | null
}>()
const emit = defineEmits<{
  'update:show': [show: boolean]
  saved: [instance: Instance]
}>()

const formRef = ref<FormInst | null>(null)
const saving = ref(false)
const error = ref('')

const model = reactive({
  name: '',
  dir: '',
  port: 27015 as number | null,
  rconPassword: '',
  gslt: '',
  executable: '',
  argsText: '',
  steamcmdPath: 'steamcmd',
  vac: true,
})

const isEdit = computed(() => props.instance !== null)
const title = computed(() => (isEdit.value ? '编辑实例' : '新建实例'))
const gsltPlaceholder = computed(() =>
  props.instance?.hasGslt
    ? '已设置，保持 *** 不变；清空则移除'
    : '游戏服务器登录令牌，可留空',
)
const rconPlaceholder = computed(() =>
  props.instance?.hasRconPassword
    ? '已设置，留空保持不变'
    : 'RCON 控制台与状态查询需要',
)

watch(
  () => props.show,
  (show) => {
    if (!show) return
    error.value = ''
    const inst = props.instance
    model.name = inst?.name ?? ''
    model.dir = inst?.dir ?? ''
    model.port = inst?.port ?? 27015
    model.rconPassword = ''
    model.gslt = inst?.gslt ?? ''
    model.executable = inst?.executable ?? ''
    model.argsText = inst ? inst.args.join('\n') : ''
    model.steamcmdPath = inst?.steamcmdPath ?? 'steamcmd'
    model.vac = inst?.vac ?? true
  },
)

const rules: FormRules = {
  name: [{ required: true, message: '请输入实例名称', trigger: ['input', 'blur'] }],
  dir: [{ required: true, message: '请输入安装目录', trigger: ['input', 'blur'] }],
  port: [
    {
      type: 'number',
      required: true,
      min: 1,
      max: 65535,
      message: '端口需在 1–65535 之间',
      trigger: ['input', 'blur'],
    },
  ],
}

async function onSave() {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  const input: InstanceInput = {
    name: model.name.trim(),
    dir: model.dir.trim(),
    port: model.port ?? 27015,
    rconPassword: model.rconPassword,
    gslt: model.gslt.trim(),
    executable: model.executable.trim(),
    args: model.argsText
      .split('\n')
      .map((line) => line.trim())
      .filter(Boolean),
    steamcmdPath: model.steamcmdPath.trim() || 'steamcmd',
    insecure: !model.vac,
  }
  saving.value = true
  error.value = ''
  try {
    const saved = props.instance
      ? await api.updateInstance(props.instance.id, input)
      : await api.createInstance(input)
    emit('saved', saved)
    emit('update:show', false)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '保存失败'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-modal
    :show="show"
    preset="card"
    :title="title"
    style="width: 560px; max-width: calc(100vw - 32px)"
    :mask-closable="!saving"
    @update:show="emit('update:show', $event)"
  >
    <n-alert v-if="error" type="error" :bordered="false" style="margin-bottom: 16px">
      {{ error }}
    </n-alert>
    <n-form
      ref="formRef"
      :model="model"
      :rules="rules"
      label-placement="left"
      label-width="110"
      require-mark-placement="right-hanging"
    >
      <n-form-item label="名称" path="name">
        <n-input v-model:value="model.name" placeholder="例如 match-1" />
      </n-form-item>
      <n-form-item label="安装目录" path="dir">
        <n-input
          v-model:value="model.dir"
          class="mono"
          placeholder="/var/lib/fragpanel/match-1"
        />
      </n-form-item>
      <n-form-item label="端口" path="port">
        <n-input-number
          v-model:value="model.port"
          :min="1"
          :max="65535"
          style="width: 180px"
        />
      </n-form-item>
      <n-form-item label="RCON 密码" path="rconPassword">
        <n-input
          v-model:value="model.rconPassword"
          type="password"
          show-password-on="click"
          :placeholder="rconPlaceholder"
        />
      </n-form-item>
      <n-form-item label="GSLT" path="gslt">
        <n-input
          v-model:value="model.gslt"
          class="mono"
          :placeholder="gsltPlaceholder"
        />
      </n-form-item>
      <n-form-item label="VAC" path="vac">
        <n-space align="center" :size="10">
          <n-switch v-model:value="model.vac" />
          <n-text depth="3" style="font-size: 12.5px">
            {{ model.vac ? '开启 VAC 反作弊保护' : '关闭后以 -insecure 启动，不受 VAC 保护' }}（重启实例生效）
          </n-text>
        </n-space>
      </n-form-item>
      <n-form-item label="可执行文件" path="executable">
        <n-input
          v-model:value="model.executable"
          class="mono"
          placeholder="留空自动探测目录内的 cs2"
        />
      </n-form-item>
      <n-form-item label="启动参数" path="argsText">
        <n-input
          v-model:value="model.argsText"
          type="textarea"
          class="mono"
          :autosize="{ minRows: 3, maxRows: 8 }"
          placeholder="每行一个参数，留空使用默认参数&#10;-dedicated&#10;+map&#10;de_dust2"
        />
      </n-form-item>
      <n-form-item label="SteamCMD" path="steamcmdPath">
        <n-input
          v-model:value="model.steamcmdPath"
          class="mono"
          placeholder="steamcmd 或其完整路径"
        />
      </n-form-item>
    </n-form>
    <template #footer>
      <n-space justify="end">
        <n-button :disabled="saving" @click="emit('update:show', false)">
          取消
        </n-button>
        <n-button type="primary" :loading="saving" @click="onSave">
          {{ isEdit ? '保存' : '创建' }}
        </n-button>
      </n-space>
    </template>
  </n-modal>
</template>
