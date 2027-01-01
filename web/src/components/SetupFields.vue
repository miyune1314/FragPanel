<script setup lang="ts">
import {
  NButton,
  NFormItem,
  NIcon,
  NInput,
  NInputNumber,
  NSelect,
  NSpace,
  NSwitch,
  NText,
} from 'naive-ui'
import { RefreshOutline } from '@vicons/ionicons5'
import { GAME_MODES, MAP_OPTIONS } from '../api/client'
import { randomPassword, type SetupFormModel } from './setupModel'

const props = withDefaults(
  defineProps<{
    model: SetupFormModel
    /** The wizard collects GSLT in its own step. */
    showGslt?: boolean
  }>(),
  { showGslt: true },
)

const modeOptions = GAME_MODES.map((m) => ({ label: m.label, value: m.value }))

function regenerateRcon() {
  props.model.rconPassword = randomPassword()
}
</script>

<template>
  <n-form-item label="服务器名称" path="hostname">
    <n-input
      v-model:value="model.hostname"
      placeholder="显示在服务器列表中的名称（hostname）"
    />
  </n-form-item>
  <n-form-item label="默认地图" path="map">
    <n-select v-model:value="model.map" :options="MAP_OPTIONS" style="width: 220px" />
  </n-form-item>
  <n-form-item label="最大人数" path="maxPlayers">
    <n-input-number
      v-model:value="model.maxPlayers"
      :min="1"
      :max="64"
      style="width: 160px"
    />
  </n-form-item>
  <n-form-item label="游戏模式" path="mode">
    <n-select v-model:value="model.mode" :options="modeOptions" style="width: 160px" />
  </n-form-item>
  <n-form-item label="服务器密码" path="serverPassword">
    <n-input
      v-model:value="model.serverPassword"
      type="password"
      show-password-on="click"
      placeholder="留空则为公开服务器"
    />
  </n-form-item>
  <n-form-item label="RCON 密码" path="rconPassword">
    <n-space :size="8" :wrap="false" style="width: 100%">
      <n-input
        v-model:value="model.rconPassword"
        type="password"
        show-password-on="click"
        class="mono"
        placeholder="远程控制台密码"
        style="flex: 1"
      />
      <n-button @click="regenerateRcon">
        <template #icon>
          <n-icon><refresh-outline /></n-icon>
        </template>
        重新生成
      </n-button>
    </n-space>
  </n-form-item>
  <n-form-item label="VAC" path="vac">
    <n-space align="center" :size="10">
      <n-switch v-model:value="model.vac" />
      <n-text depth="3" style="font-size: 12.5px">
        {{ model.vac ? '开启 VAC 反作弊保护' : '关闭后以 -insecure 启动，不受 VAC 保护' }}（重启实例生效）
      </n-text>
    </n-space>
  </n-form-item>
  <n-form-item v-if="showGslt" label="GSLT" path="gslt">
    <n-input
      v-model:value="model.gslt"
      class="mono"
      placeholder="游戏服务器登录令牌，可留空"
    />
  </n-form-item>
</template>
