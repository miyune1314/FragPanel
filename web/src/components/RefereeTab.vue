<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NDescriptions,
  NDescriptionsItem,
  NGrid,
  NGridItem,
  NInput,
  NInputNumber,
  NSpace,
  NSwitch,
  NText,
  useDialog,
  useMessage,
} from 'naive-ui'
import { roleAtLeast, type InstanceStatus } from '../api/client'
import { features2Api } from '../api/features2'
import { stripAnsi } from '../utils/console'

const props = defineProps<{ instanceId: string; status: InstanceStatus }>()

const message = useMessage()
const dialog = useDialog()

const canEdit = computed(() => roleAtLeast('operator'))
const running = computed(() => props.status === 'running')
const disabled = computed(() => !canEdit.value || !running.value)
const busyAction = ref('')
const lastCommands = ref<string[]>([])

const timeoutSeconds = ref(30)
const timeoutMax = ref(2)
const overtimeEnabled = ref(true)
const overtimeRounds = ref(6)
const overtimeMoney = ref(10000)
const gotvDelay = ref(90)
const halftimePause = ref(60)
const redoRound = ref(1)
const announceText = ref('')

const cvars = ref<Record<string, string>>({})
const statusText = ref('')
const statusLoading = ref(false)

const cvarLabels: Record<string, string> = {
  mp_maxrounds: '最大回合数',
  mp_overtime_enable: '加时开启',
  mp_overtime_maxrounds: '加时回合数',
  mp_team_timeout_time: '战术暂停时长（秒）',
  mp_team_timeout_max: '每队战术暂停次数',
  mp_halftime_pausetimer: '半场暂停（秒）',
  mp_warmup_pausetimer: '热身计时暂停',
  tv_delay: '观战延迟（秒）',
  sv_coaching_enabled: '教练位开启',
}

async function run(action: string, label: string, params: Record<string, unknown> = {}) {
  busyAction.value = action
  try {
    const result = await features2Api.referee(props.instanceId, action, params)
    lastCommands.value = result.commands
    message.success(`已执行：${label}`)
    void loadStatus()
  } catch (err) {
    message.error(err instanceof Error ? err.message : '执行失败')
  } finally {
    busyAction.value = ''
  }
}

function confirmRun(action: string, label: string, content: string, params: Record<string, unknown> = {}) {
  dialog.warning({
    title: label,
    content,
    positiveText: '执行',
    negativeText: '取消',
    onPositiveClick: () => run(action, label, params),
  })
}

async function loadStatus() {
  if (!running.value) {
    cvars.value = {}
    statusText.value = ''
    return
  }
  statusLoading.value = true
  try {
    const result = await features2Api.refereeStatus(props.instanceId)
    cvars.value = result.cvars
    statusText.value = stripAnsi(result.status)
  } catch {
    // Status display is best-effort; actions still work without it.
  } finally {
    statusLoading.value = false
  }
}

watch(() => props.instanceId, () => void loadStatus())
watch(running, () => void loadStatus())
onMounted(loadStatus)
</script>

<template>
  <div>
    <n-text depth="3" style="font-size: 13px; display: block; margin-bottom: 14px">
      裁判面板：暂停、战术暂停、换边、加时、刀局、ready、回合重打等比赛管理操作，按钮下发，无需手敲命令。
      <template v-if="!running">实例未运行，启动后才能执行裁判操作。</template>
      <template v-else-if="!canEdit">只读角色不能执行裁判操作。</template>
    </n-text>

    <n-card size="small" title="比赛状态" style="margin-bottom: 14px">
      <template #header-extra>
        <n-button size="small" quaternary :loading="statusLoading" :disabled="!running" @click="loadStatus">
          刷新
        </n-button>
      </template>
      <n-alert v-if="!running" type="info" :bordered="false">实例未运行，暂无比赛状态。</n-alert>
      <n-descriptions v-else :column="3" label-placement="left" responsive="screen">
        <n-descriptions-item v-for="(label, key) in cvarLabels" :key="key" :label="label">
          <span class="mono">{{ cvars[key] ?? '—' }}</span>
        </n-descriptions-item>
      </n-descriptions>
      <pre v-if="statusText" class="status-output">{{ statusText }}</pre>
    </n-card>

    <n-grid :x-gap="14" :y-gap="14" cols="1 s:2 l:3" responsive="screen">
      <n-grid-item>
        <n-card size="small" title="暂停 / 恢复" style="height: 100%">
          <n-space vertical>
            <n-space>
              <n-button type="warning" :disabled="disabled" :loading="busyAction === 'pause'" @click="run('pause', '暂停比赛')">
                暂停比赛
              </n-button>
              <n-button type="primary" :disabled="disabled" :loading="busyAction === 'unpause'" @click="run('unpause', '恢复比赛')">
                恢复比赛
              </n-button>
              <n-button :disabled="disabled" :loading="busyAction === 'technical_pause'" @click="run('technical_pause', '技术暂停')">
                技术暂停
              </n-button>
            </n-space>
            <n-space align="center">
              <n-text depth="3">战术暂停</n-text>
              <n-button size="small" :disabled="disabled" @click="run('tactical_timeout', 'CT 战术暂停', { team: 'ct' })">CT</n-button>
              <n-button size="small" :disabled="disabled" @click="run('tactical_timeout', 'T 战术暂停', { team: 't' })">T</n-button>
            </n-space>
            <n-space align="center" :wrap="true">
              <n-text depth="3">时长(秒)</n-text>
              <n-input-number v-model:value="timeoutSeconds" :min="5" :max="600" style="width: 100px" />
              <n-text depth="3">每队次数</n-text>
              <n-input-number v-model:value="timeoutMax" :min="0" :max="10" style="width: 90px" />
              <n-button
                size="small"
                :disabled="disabled"
                @click="run('pause_duration', '设置暂停时长', { seconds: timeoutSeconds, maxTimeouts: timeoutMax })"
              >
                应用
              </n-button>
            </n-space>
            <n-space align="center" :wrap="true">
              <n-text depth="3">半场暂停(秒)</n-text>
              <n-input-number v-model:value="halftimePause" :min="0" :max="600" style="width: 100px" />
              <n-button size="small" :disabled="disabled" @click="run('halftime_pause', '设置半场暂停', { seconds: halftimePause })">
                应用
              </n-button>
            </n-space>
          </n-space>
        </n-card>
      </n-grid-item>

      <n-grid-item>
        <n-card size="small" title="开赛流程" style="height: 100%">
          <n-space vertical>
            <n-text depth="3" style="font-size: 12.5px">
              原生 CS2 无 ready 系统：等待模式会暂停热身计时并全服喊话，双方就绪后点强制开赛。
            </n-text>
            <n-space :wrap="true">
              <n-button :disabled="disabled" :loading="busyAction === 'ready_wait'" @click="run('ready_wait', '进入 ready 等待')">
                ready 等待
              </n-button>
              <n-button type="primary" :disabled="disabled" :loading="busyAction === 'ready_force_start'" @click="run('ready_force_start', '强制开赛')">
                强制开赛
              </n-button>
            </n-space>
            <n-space :wrap="true">
              <n-button :disabled="disabled" @click="confirmRun('knife_round', '开始刀局', '将进入无购买、无起始武器的刀局回合（原生近似，已持有武器需自行丢弃）。确定？')">
                刀局
              </n-button>
              <n-button :disabled="disabled" @click="run('knife_round_end', '结束刀局，恢复竞技设置')">
                刀局结束恢复
              </n-button>
            </n-space>
            <n-space :wrap="true">
              <n-button type="error" ghost :disabled="disabled" @click="confirmRun('match_reset', '重置比赛', '将重置当前比赛比分并重新开始。确定？')">
                重置比赛
              </n-button>
              <n-button :disabled="disabled" @click="confirmRun('swap_teams', '换边', '立即交换双方阵营。确定？')">
                换边
              </n-button>
              <n-button :disabled="disabled" @click="confirmRun('scramble_teams', '打乱队伍', '随机打乱双方队员。确定？')">
                打乱队伍
              </n-button>
            </n-space>
          </n-space>
        </n-card>
      </n-grid-item>

      <n-grid-item>
        <n-card size="small" title="加时设置" style="height: 100%">
          <n-space vertical>
            <n-space align="center">
              <n-text depth="3">开启加时</n-text>
              <n-switch v-model:value="overtimeEnabled" />
            </n-space>
            <n-space align="center" :wrap="true">
              <n-text depth="3">加时回合</n-text>
              <n-input-number v-model:value="overtimeRounds" :min="2" :max="30" style="width: 90px" />
              <n-text depth="3">起始金钱</n-text>
              <n-input-number v-model:value="overtimeMoney" :min="0" :max="16000" :step="500" style="width: 110px" />
            </n-space>
            <n-button
              type="primary"
              :disabled="disabled"
              :loading="busyAction === 'overtime'"
              @click="run('overtime', '应用加时设置', { enabled: overtimeEnabled, maxRounds: overtimeRounds, startMoney: overtimeMoney })"
            >
              应用加时设置
            </n-button>
          </n-space>
        </n-card>
      </n-grid-item>

      <n-grid-item>
        <n-card size="small" title="回合重打" style="height: 100%">
          <n-space vertical>
            <n-text depth="3" style="font-size: 12.5px">
              先开启回合备份，之后可恢复到指定回合开始状态重打。备份从开启后的回合开始记录。
            </n-text>
            <n-button :disabled="disabled" @click="run('round_backup_enable', '开启回合备份')">
              开启回合备份
            </n-button>
            <n-space align="center" :wrap="true">
              <n-text depth="3">恢复到第</n-text>
              <n-input-number v-model:value="redoRound" :min="1" :max="100" style="width: 90px" />
              <n-text depth="3">回合</n-text>
              <n-button
                type="warning"
                :disabled="disabled"
                @click="confirmRun('round_redo', '回合重打', `将恢复到第 ${redoRound} 回合开始状态，当前进度会丢失。确定？`, { round: redoRound })"
              >
                重打
              </n-button>
            </n-space>
          </n-space>
        </n-card>
      </n-grid-item>

      <n-grid-item>
        <n-card size="small" title="教练位 / 观战" style="height: 100%">
          <n-space vertical>
            <n-space :wrap="true">
              <n-button :disabled="disabled" @click="run('coach', '开启教练位', { enabled: true })">开启教练位</n-button>
              <n-button :disabled="disabled" @click="run('coach', '关闭教练位', { enabled: false })">关闭教练位</n-button>
            </n-space>
            <n-text depth="3" style="font-size: 12.5px">教练进服后在控制台输入 coach ct / coach t 占教练位。</n-text>
            <n-space align="center" :wrap="true">
              <n-text depth="3">GOTV 延迟(秒)</n-text>
              <n-input-number v-model:value="gotvDelay" :min="0" :max="300" style="width: 100px" />
              <n-button size="small" :disabled="disabled" @click="run('gotv_delay', '设置观战延迟', { seconds: gotvDelay })">
                应用
              </n-button>
            </n-space>
          </n-space>
        </n-card>
      </n-grid-item>

      <n-grid-item>
        <n-card size="small" title="裁判喊话" style="height: 100%">
          <n-space vertical>
            <n-input
              v-model:value="announceText"
              placeholder="发给全服的裁判公告"
              maxlength="200"
              @keyup.enter="announceText.trim() && run('announce', '裁判喊话', { message: announceText })"
            />
            <n-button
              type="primary"
              :disabled="disabled || !announceText.trim()"
              :loading="busyAction === 'announce'"
              @click="run('announce', '裁判喊话', { message: announceText })"
            >
              发送公告
            </n-button>
          </n-space>
        </n-card>
      </n-grid-item>
    </n-grid>

    <n-card v-if="lastCommands.length" size="small" title="最近下发的命令" style="margin-top: 14px">
      <pre class="status-output">{{ lastCommands.join('\n') }}</pre>
    </n-card>
  </div>
</template>

<style scoped>
.status-output {
  margin: 12px 0 0;
  padding: 10px 12px;
  border-radius: 6px;
  background: var(--n-color-embedded, rgba(127, 127, 127, 0.08));
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 220px;
  overflow: auto;
}
</style>
