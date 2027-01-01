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
const bansError = ref('')
const loading = ref(true)
const loadError = ref('')
/** When the current player list landed; durations tick up from here. */
const fetchedAt = ref(Date.now())
const now = ref(Date.now())
const narrowQuery = window.matchMedia('(max-width: 720px)')
const isNarrow = ref(narrowQuery.matches)
const onNarrowChange = (event: MediaQueryListEvent) => {
  isNarrow.value = event.matches
}
narrowQuery.addEventListener('change', onNarrowChange)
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
  // Players and bans fail independently: a bans failure must surface as
  // an error, never as a fake "no bans" empty state.
  const [playersResult, bansResult] = await Promise.allSettled([
    features2Api.players(props.instanceId),
    features2Api.bans(props.instanceId),
  ])
  if (playersResult.status === 'fulfilled') {
    players.value = playersResult.value.players
    running.value = playersResult.value.running
    fetchedAt.value = Date.now()
    now.value = fetchedAt.value
    loadError.value = ''
  } else if (!silent || players.value.length === 0) {
    loadError.value =
      playersResult.reason instanceof Error
        ? playersResult.reason.message
        : '加载玩家列表失败'
  }
  if (bansResult.status === 'fulfilled') {
    bans.value = bansResult.value
    bansError.value = ''
  } else {
    bansError.value =
      bansResult.reason instanceof Error
        ? bansResult.reason.message
        : '加载封禁列表失败'
  }
  loading.value = false
}

const playerCounts = computed(() => {
  const bots = players.value.filter((player) => player.isBot).length
  return { total: players.value.length, bots, humans: players.value.length - bots }
})

const hasPlayerWithoutSteamId = computed(() =>
  players.value.some((player) => !player.steamId),
)

/** Connected duration, advanced locally between polls. */
function connectedText(player: Player): string {
  if (player.connectedSeconds === null || player.connectedSeconds === undefined) {
    return '—'
  }
  const elapsed = Math.max(0, Math.floor((now.value - fetchedAt.value) / 1000))
  return formatDuration(player.connectedSeconds + elapsed)
}

const STATE_LABELS: Record<string, string> = {
  active: '活跃',
  connecting: '连接中',
  challenging: '验证中',
  connected: '已连接',
  spawning: '生成中',
  disconnecting: '断开中',
}

function pingColor(player: Player): string | undefined {
  if (player.isBot || player.ping === null || player.ping === undefined) {
    return undefined
  }
  if (player.ping <= 60) return '#18a058'
  if (player.ping <= 120) return '#f0a020'
  return '#d03050'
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
        `kick-${player.userId}`,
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
        `ban-${player.userId}`,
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
    {
      title: '玩家',
      key: 'name',
      minWidth: 140,
      render: (row) =>
        h(NSpace, { align: 'center', size: 6, wrap: false }, () => [
          h(
            'span',
            {
              style:
                'overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:180px',
              title: row.name,
            },
            row.name,
          ),
          ...(row.isBot
            ? [
                h(
                  NTag,
                  { size: 'small', type: 'info', bordered: false },
                  () => 'BOT',
                ),
              ]
            : []),
        ]),
    },
  ]
  if (!isNarrow.value) {
    columns.push(
      {
        title: 'Steam ID',
        key: 'steamId',
        minWidth: 150,
        render: (row) => h('span', { class: 'mono' }, row.steamId || '—'),
      },
      {
        title: '状态',
        key: 'state',
        width: 90,
        render: (row) =>
          row.state ? (STATE_LABELS[row.state] ?? row.state) : '—',
      },
    )
  }
  columns.push({
    title: 'Ping',
    key: 'ping',
    width: 84,
    render: (row) =>
      row.isBot || row.ping === null || row.ping === undefined
        ? '—'
        : h(
            'span',
            { style: `color:${pingColor(row)};font-weight:600` },
            `${row.ping} ms`,
          ),
  })
  if (!isNarrow.value) {
    columns.push({
      title: '丢包',
      key: 'loss',
      width: 72,
      render: (row) => {
        if (row.loss === null || row.loss === undefined) return '—'
        const color =
          row.loss >= 10 ? '#d03050' : row.loss > 0 ? '#f0a020' : undefined
        return h(
          'span',
          color ? { style: `color:${color};font-weight:600` } : {},
          `${row.loss}%`,
        )
      },
    })
  }
  columns.push({
    title: '已连接',
    key: 'connectedSeconds',
    width: 120,
    render: (row) => connectedText(row),
  })
  if (!isNarrow.value) {
    columns.push({
      title: '地址',
      key: 'address',
      minWidth: 140,
      render: (row) => h('span', { class: 'mono' }, row.address || '—'),
    })
  }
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
              loading: busyKey.value === `kick-${row.userId}`,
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
              // Bans are keyed by SteamID; without one there is nothing
              // durable to ban (bots, players still connecting).
              disabled: !row.steamId,
              title: row.steamId
                ? undefined
                : '该玩家没有 SteamID（BOT 或尚未完成连接），无法封禁',
              loading: busyKey.value === `ban-${row.userId}`,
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

let clockTimer: number | undefined
onMounted(() => {
  void load()
  timer = window.setInterval(() => {
    if (autoRefresh.value && !document.hidden) void load(true)
  }, 10000)
  clockTimer = window.setInterval(() => {
    if (!document.hidden) now.value = Date.now()
  }, 1000)
})
onBeforeUnmount(() => {
  window.clearInterval(timer)
  window.clearInterval(clockTimer)
  narrowQuery.removeEventListener('change', onNarrowChange)
})
</script>

<template>
  <div>
    <n-space align="center" justify="space-between" :wrap="true" style="margin-bottom: 14px">
      <n-space align="center" :size="10">
        <n-tag :type="running ? 'success' : 'default'" size="small" :bordered="false">
          {{
            running
              ? `运行中 · ${playerCounts.total} 名玩家（真人 ${playerCounts.humans} · BOT ${playerCounts.bots}）`
              : '实例未运行'
          }}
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
      <n-alert
        v-if="loadError"
        type="error"
        :bordered="false"
        title="加载玩家列表失败"
      >
        <div>{{ loadError }}</div>
        <n-button size="small" style="margin-top: 10px" @click="load()">
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          重试
        </n-button>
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
          :row-key="(row: Player) => row.userId"
          :scroll-x="isNarrow ? 460 : 900"
        />

        <n-text
          v-if="canEdit && hasPlayerWithoutSteamId"
          depth="3"
          style="display: block; margin-top: 10px; font-size: 12.5px"
        >
          没有 SteamID 的玩家（BOT 或尚未完成连接）无法封禁，封禁按钮已禁用。
        </n-text>

        <div style="margin-top: 28px">
          <n-text strong style="display: block; margin-bottom: 10px">
            封禁列表
          </n-text>
          <n-alert
            v-if="bansError && bans.length === 0"
            type="error"
            :bordered="false"
            title="加载封禁列表失败"
          >
            <div>{{ bansError }}</div>
            <n-button size="small" style="margin-top: 10px" @click="load()">
              <template #icon>
                <n-icon><refresh-outline /></n-icon>
              </template>
              重试
            </n-button>
          </n-alert>
          <template v-else>
            <n-text
              v-if="bansError"
              type="warning"
              style="display: block; margin-bottom: 8px; font-size: 12.5px"
            >
              封禁列表刷新失败（{{ bansError }}），以下为上次数据。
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
          </template>
        </div>
      </template>
    </n-spin>
  </div>
</template>
