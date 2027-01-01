<script setup lang="ts">
import { computed, h, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NDataTable,
  NEmpty,
  NIcon,
  NInputNumber,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  NText,
  useDialog,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { RefreshOutline } from '@vicons/ionicons5'
import { roleAtLeast, type InstanceStatus } from '../api/client'
import { features2Api, type BanEntry, type Player } from '../api/features2'

const props = defineProps<{ instanceId: string; status: InstanceStatus }>()

const message = useMessage()
const dialog = useDialog()

const players = ref<Player[]>([])
const running = ref(false)
const bans = ref<BanEntry[]>([])
const loading = ref(true)
const loadError = ref('')
const autoRefresh = ref(true)
const busyKey = ref('')
const canEdit = computed(() => roleAtLeast('operator'))
let timer: number | undefined

function formatDuration(seconds: number | null): string {
  if (seconds === null || seconds === undefined || Number.isNaN(seconds)) return '—'
  const total = Math.max(0, Math.floor(seconds))
  const hours = Math.floor(total / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  const secs = total % 60
  if (hours > 0) return `${hours} 小时 ${minutes} 分`
  if (minutes > 0) return `${minutes} 分 ${secs} 秒`
  return `${secs} 秒`
}

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    const [result, banList] = await Promise.all([
      features2Api.players(props.instanceId),
      features2Api.bans(props.instanceId).catch(() => [] as BanEntry[]),
    ])
    players.value = result.players
    running.value = result.running
    bans.value = banList
    loadError.value = ''
  } catch (err) {
    if (!silent) {
      loadError.value = err instanceof Error ? err.message : '加载玩家列表失败'
    }
  } finally {
    loading.value = false
  }
}

async function act(key: string, fn: () => Promise<unknown>, okText: string) {
  busyKey.value = key
  try {
    await fn()
    message.success(okText)
    await load(true)
  } catch (err) {
    message.error(err instanceof Error ? err.message : '操作失败')
  } finally {
    busyKey.value = ''
  }
}

function onKick(player: Player) {
  dialog.warning({
    title: '踢出玩家',
    content: `确定要把「${player.name}」踢出服务器吗？`,
    positiveText: '踢出',
    negativeText: '取消',
    onPositiveClick: () =>
      act(
        `kick-${player.steamId || player.name}`,
        () => features2Api.kickPlayer(props.instanceId, player),
        `已踢出 ${player.name}`,
      ),
  })
}

function onBan(player: Player) {
  const minutes = ref<number | null>(60)
  dialog.error({
    title: '封禁玩家',
    content: () =>
      h('div', [
        h(
          'p',
          { style: 'margin: 0 0 12px' },
          `封禁「${player.name}」多久？填 0 表示永久封禁。`,
        ),
        h(NSpace, { align: 'center', size: 8 }, () => [
          h(NInputNumber, {
            value: minutes.value,
            min: 0,
            max: 525600,
            style: 'width: 160px',
            'onUpdate:value': (value: number | null) => {
              minutes.value = value
            },
          }),
          h('span', '分钟'),
        ]),
      ]),
    positiveText: '封禁',
    negativeText: '取消',
    onPositiveClick: () =>
      act(
        `ban-${player.steamId || player.name}`,
        () =>
          features2Api.banPlayer(
            props.instanceId,
            player,
            minutes.value ?? 0,
          ),
        `已封禁 ${player.name}`,
      ),
  })
}

function onUnban(ban: BanEntry) {
  const label = ban.name || ban.steamId || ban.address || '该玩家'
  dialog.warning({
    title: '解除封禁',
    content: `确定要解除「${label}」的封禁吗？`,
    positiveText: '解封',
    negativeText: '取消',
    onPositiveClick: () =>
      act(
        `unban-${ban.steamId || ban.name || ban.address}`,
        () => features2Api.unban(props.instanceId, ban),
        `已解除 ${label} 的封禁`,
      ),
  })
}

const playerColumns = computed<DataTableColumns<Player>>(() => {
  const columns: DataTableColumns<Player> = [
    { title: '玩家', key: 'name', minWidth: 140 },
    {
      title: 'Steam ID',
      key: 'steamId',
      minWidth: 150,
      render: (row) => h('span', { class: 'mono' }, row.steamId || '—'),
    },
    {
      title: 'Ping',
      key: 'ping',
      width: 80,
      render: (row) => (row.ping === null || row.ping === undefined ? '—' : `${row.ping} ms`),
    },
    {
      title: '已连接',
      key: 'connectedSeconds',
      width: 120,
      render: (row) => formatDuration(row.connectedSeconds),
    },
    {
      title: '地址',
      key: 'address',
      minWidth: 140,
      render: (row) => h('span', { class: 'mono' }, row.address || '—'),
    },
  ]
  if (canEdit.value) {
    columns.push({
      title: '操作',
      key: 'actions',
      width: 150,
      render: (row) =>
        h(NSpace, { size: 4 }, () => [
          h(
            NButton,
            {
              size: 'small',
              quaternary: true,
              type: 'warning',
              loading: busyKey.value === `kick-${row.steamId || row.name}`,
              onClick: () => onKick(row),
            },
            () => '踢出',
          ),
          h(
            NButton,
            {
              size: 'small',
              quaternary: true,
              type: 'error',
              loading: busyKey.value === `ban-${row.steamId || row.name}`,
              onClick: () => onBan(row),
            },
            () => '封禁',
          ),
        ]),
    })
  }
  return columns
})

const banColumns = computed<DataTableColumns<BanEntry>>(() => {
  const columns: DataTableColumns<BanEntry> = [
    {
      title: '玩家',
      key: 'name',
      minWidth: 130,
      render: (row) => row.name || '—',
    },
    {
      title: 'Steam ID',
      key: 'steamId',
      minWidth: 150,
      render: (row) => h('span', { class: 'mono' }, row.steamId || '—'),
    },
    {
      title: '原因',
      key: 'reason',
      minWidth: 120,
      render: (row) => row.reason || '—',
    },
    {
      title: '到期',
      key: 'expiresAt',
      minWidth: 160,
      render: (row) =>
        row.expiresAt
          ? new Date(row.expiresAt).toLocaleString('zh-CN')
          : '永久',
    },
  ]
  if (canEdit.value) {
    columns.push({
      title: '操作',
      key: 'actions',
      width: 90,
      render: (row) =>
        h(
          NButton,
          {
            size: 'small',
            quaternary: true,
            type: 'primary',
            loading:
              busyKey.value ===
              `unban-${row.steamId || row.name || row.address}`,
            onClick: () => onUnban(row),
          },
          () => '解封',
        ),
    })
  }
  return columns
})

watch(() => props.instanceId, () => void load())
watch(
  () => props.status,
  () => void load(true),
)

onMounted(() => {
  void load()
  timer = window.setInterval(() => {
    if (autoRefresh.value && !document.hidden) void load(true)
  }, 10000)
})
onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <div>
    <n-space align="center" justify="space-between" :wrap="true" style="margin-bottom: 14px">
      <n-space align="center" :size="10">
        <n-tag :type="running ? 'success' : 'default'" size="small" :bordered="false">
          {{ running ? `运行中 · ${players.length} 名玩家` : '实例未运行' }}
        </n-tag>
        <n-text v-if="!canEdit" depth="3" style="font-size: 12.5px">
          只读角色不能踢出或封禁玩家。
        </n-text>
      </n-space>
      <n-space align="center" :size="10">
        <n-space align="center" :size="6">
          <n-switch v-model:value="autoRefresh" size="small" />
          <n-text depth="3" style="font-size: 12.5px">自动刷新</n-text>
        </n-space>
        <n-button size="small" :loading="loading" @click="load()">
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          刷新
        </n-button>
      </n-space>
    </n-space>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
      </n-alert>
      <template v-else>
        <n-empty
          v-if="players.length === 0"
          :description="running ? '当前没有玩家在线。' : '实例未运行，启动后这里会显示在线玩家。'"
          style="padding: 32px 0"
        />
        <n-data-table
          v-else
          :columns="playerColumns"
          :data="players"
          :bordered="false"
          :single-line="false"
          size="small"
          :row-key="(row: Player) => row.steamId || row.name"
          :scroll-x="760"
        />

        <div style="margin-top: 28px">
          <n-text strong style="display: block; margin-bottom: 10px">
            封禁列表
          </n-text>
          <n-empty
            v-if="bans.length === 0"
            description="当前没有封禁记录。"
            style="padding: 20px 0"
          />
          <n-data-table
            v-else
            :columns="banColumns"
            :data="bans"
            :bordered="false"
            :single-line="false"
            size="small"
            :row-key="(row: BanEntry) => row.steamId || row.name || row.address || ''"
            :scroll-x="640"
          />
        </div>
      </template>
    </n-spin>
  </div>
</template>
