<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NDataTable,
  NDescriptions,
  NDescriptionsItem,
  NEmpty,
  NForm,
  NFormItem,
  NIcon,
  NInput,
  NModal,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  NText,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { AddOutline, CreateOutline, PulseOutline, RefreshOutline, TrashOutline } from '@vicons/ionicons5'
import { roleAtLeast } from '../api/client'
import { useUndoable } from '../utils/undo'
import {
  features2Api,
  type NodeHealth,
  type NodeInstance,
  type PanelNode,
} from '../api/features2'

const message = useMessage()
const undoable = useUndoable()

const nodes = ref<PanelNode[]>([])
const loading = ref(true)
const loadError = ref('')
const canEdit = computed(() => roleAtLeast('admin'))

const showForm = ref(false)
const editing = ref<PanelNode | null>(null)
const saving = ref(false)
const form = reactive({ name: '', url: '', token: '', enabled: true })

const healthById = ref<Record<string, NodeHealth | 'loading' | 'error'>>({})
const detailNode = ref<PanelNode | null>(null)
const detailInstances = ref<NodeInstance[]>([])
const detailLoading = ref(false)

async function load() {
  loading.value = true
  try {
    nodes.value = await features2Api.nodes()
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载节点列表失败'
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.name = ''
  form.url = ''
  form.token = ''
  form.enabled = true
  showForm.value = true
}

function openEdit(node: PanelNode) {
  editing.value = node
  form.name = node.name
  form.url = node.url
  form.token = ''
  form.enabled = node.enabled !== false
  showForm.value = true
}

async function save() {
  if (!form.name.trim()) {
    message.warning('请输入节点名称')
    return
  }
  if (!/^https?:\/\//i.test(form.url.trim())) {
    message.warning('节点地址需以 http:// 或 https:// 开头')
    return
  }
  saving.value = true
  try {
    const input = {
      name: form.name.trim(),
      url: form.url.trim().replace(/\/+$/, ''),
      ...(form.token.trim() ? { token: form.token.trim() } : {}),
      enabled: form.enabled,
    }
    if (editing.value) {
      await features2Api.updateNode(editing.value.id, input)
      message.success('节点已更新')
    } else {
      await features2Api.createNode(input)
      message.success('节点已添加')
    }
    showForm.value = false
    await load()
  } catch (err) {
    message.error(err instanceof Error ? err.message : '保存节点失败')
  } finally {
    saving.value = false
  }
}

function onDelete(node: PanelNode) {
  // Record-only delete (the node itself is untouched): delayed with undo.
  const index = nodes.value.findIndex((entry) => entry.id === node.id)
  nodes.value = nodes.value.filter((entry) => entry.id !== node.id)
  undoable.schedule({
    label: `已删除节点「${node.name}」`,
    execute: () => features2Api.deleteNode(node.id),
    restore: () => {
      const next = [...nodes.value]
      next.splice(Math.min(index, next.length), 0, node)
      nodes.value = next
    },
    failureText: '删除节点失败，已恢复',
  })
}

async function checkHealth(node: PanelNode) {
  healthById.value = { ...healthById.value, [node.id]: 'loading' }
  try {
    const health = await features2Api.nodeHealth(node.id)
    healthById.value = { ...healthById.value, [node.id]: health }
  } catch (err) {
    healthById.value = { ...healthById.value, [node.id]: 'error' }
    message.error(
      `节点「${node.name}」健康检查失败：${err instanceof Error ? err.message : '未知错误'}`,
    )
  }
}

async function openDetail(node: PanelNode) {
  detailNode.value = node
  detailInstances.value = []
  detailLoading.value = true
  try {
    const [, instances] = await Promise.all([
      checkHealth(node),
      features2Api.nodeInstances(node.id),
    ])
    detailInstances.value = instances
  } catch (err) {
    message.error(err instanceof Error ? err.message : '加载节点实例失败')
  } finally {
    detailLoading.value = false
  }
}

function healthTag(node: PanelNode): { type: 'success' | 'error' | 'warning' | 'default'; text: string } {
  const health = healthById.value[node.id]
  if (health === 'loading') return { type: 'warning', text: '检查中' }
  if (health === 'error') return { type: 'error', text: '不可达' }
  if (health) {
    const ok = health.ok !== false && health.status !== 'error' && health.status !== 'down'
    return ok
      ? { type: 'success', text: health.status || '正常' }
      : { type: 'error', text: health.status || '异常' }
  }
  if (node.status) return { type: 'default', text: node.status }
  return { type: 'default', text: '未检查' }
}

const detailHealth = computed<NodeHealth | null>(() => {
  if (!detailNode.value) return null
  const health = healthById.value[detailNode.value.id]
  return health && health !== 'loading' && health !== 'error' ? health : null
})

onMounted(load)

const instanceColumns: DataTableColumns<NodeInstance> = [
  { title: '实例', key: 'name', render: (row) => row.name || row.id || '—' },
  { title: '状态', key: 'status', width: 100, render: (row) => row.status || '—' },
  { title: '地图', key: 'map', render: (row) => row.map || '—' },
  {
    title: '玩家',
    key: 'players',
    width: 100,
    render: (row) =>
      row.players === null || row.players === undefined
        ? '—'
        : row.maxPlayers
          ? `${row.players} / ${row.maxPlayers}`
          : `${row.players}`,
  },
  { title: '端口', key: 'port', width: 90, render: (row) => row.port ?? '—' },
]
</script>

<template>
  <n-card size="small">
    <template #header>节点管理</template>
    <template #header-extra>
      <n-space :size="8">
        <n-button size="small" quaternary :loading="loading" @click="load">
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          刷新
        </n-button>
        <n-button v-if="canEdit" size="small" type="primary" @click="openCreate">
          <template #icon>
            <n-icon><add-outline /></n-icon>
          </template>
          添加节点
        </n-button>
      </n-space>
    </template>

    <n-text depth="3" style="font-size: 13px; display: block; margin-bottom: 14px">
      把其他机器上的 FragPanel 作为节点接入，在这里统一查看健康状态和实例。
      <template v-if="!canEdit">只有管理员可以增删节点。</template>
    </n-text>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        {{ loadError }}
        <n-button size="small" quaternary type="primary" @click="load">重试</n-button>
      </n-alert>
      <n-empty
        v-else-if="nodes.length === 0"
        description="还没有接入任何节点。单机使用时可以忽略这一节。"
        style="padding: 28px 0"
      />
      <div v-else class="node-list">
        <div v-for="node in nodes" :key="node.id" class="node-row">
          <n-space align="center" :size="10" :wrap="true">
            <span class="node-name">{{ node.name || '未命名节点' }}</span>
            <n-tag
              size="small"
              :bordered="false"
              :type="healthTag(node).type"
            >
              {{ healthTag(node).text }}
            </n-tag>
            <n-tag v-if="node.enabled === false" size="small" :bordered="false">
              已停用
            </n-tag>
            <n-text depth="3" class="mono" style="font-size: 12.5px">
              {{ node.url }}
            </n-text>
          </n-space>
          <n-space :size="4" :wrap="false">
            <n-button
              size="small"
              quaternary
              :loading="healthById[node.id] === 'loading'"
              @click="checkHealth(node)"
            >
              <template #icon>
                <n-icon><pulse-outline /></n-icon>
              </template>
              健康检查
            </n-button>
            <n-button size="small" quaternary @click="openDetail(node)">
              查看实例
            </n-button>
            <n-button v-if="canEdit" size="small" quaternary @click="openEdit(node)">
              <template #icon>
                <n-icon><create-outline /></n-icon>
              </template>
              编辑
            </n-button>
            <n-button
              v-if="canEdit"
              size="small"
              quaternary
              type="error"
              @click="onDelete(node)"
            >
              <template #icon>
                <n-icon><trash-outline /></n-icon>
              </template>
              删除
            </n-button>
          </n-space>
        </div>
      </div>
    </n-spin>

    <n-modal
      v-model:show="showForm"
      preset="card"
      :title="editing ? '编辑节点' : '添加节点'"
      style="width: 460px; max-width: 92vw"
    >
      <n-form :model="form" label-placement="left" label-width="90">
        <n-form-item label="节点名称">
          <n-input v-model:value="form.name" placeholder="例如：上海节点" />
        </n-form-item>
        <n-form-item label="节点地址">
          <n-input
            v-model:value="form.url"
            placeholder="例如：http://192.168.1.10:8080"
          />
        </n-form-item>
        <n-form-item label="访问令牌">
          <n-input
            v-model:value="form.token"
            type="password"
            show-password-on="click"
            :placeholder="editing ? '留空表示不修改' : '节点面板的访问令牌（如有）'"
          />
        </n-form-item>
        <n-form-item label="启用">
          <n-switch v-model:value="form.enabled" />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end" :size="8">
          <n-button @click="showForm = false">取消</n-button>
          <n-button type="primary" :loading="saving" @click="save">保存</n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal
      :show="detailNode !== null"
      preset="card"
      :title="detailNode ? `节点「${detailNode.name}」的实例` : ''"
      style="width: 640px; max-width: 94vw"
      @update:show="(show: boolean) => { if (!show) detailNode = null }"
    >
      <n-spin :show="detailLoading">
        <n-descriptions
          v-if="detailHealth"
          :column="3"
          label-placement="left"
          responsive="screen"
          style="margin-bottom: 16px"
        >
          <n-descriptions-item label="状态">
            {{ detailHealth.status || (detailHealth.ok === false ? '异常' : '正常') }}
          </n-descriptions-item>
          <n-descriptions-item v-if="detailHealth.version" label="版本">
            <span class="mono">{{ detailHealth.version }}</span>
          </n-descriptions-item>
          <n-descriptions-item v-if="detailHealth.instances !== undefined" label="实例数">
            {{ detailHealth.running ?? '—' }} / {{ detailHealth.instances }}
          </n-descriptions-item>
        </n-descriptions>
        <n-empty
          v-if="!detailLoading && detailInstances.length === 0"
          description="该节点上没有实例，或暂时无法获取。"
          style="padding: 24px 0"
        />
        <n-data-table
          v-else
          :columns="instanceColumns"
          :data="detailInstances"
          :bordered="false"
          :single-line="false"
          size="small"
          :row-key="(row: NodeInstance) => row.id || row.name || ''"
          :scroll-x="560"
        />
      </n-spin>
    </n-modal>
  </n-card>
</template>

<style scoped>
.node-list {
  display: flex;
  flex-direction: column;
}

.node-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  padding: 12px 4px;
  border-bottom: 1px solid rgba(128, 128, 128, 0.18);
}

.node-row:last-child {
  border-bottom: none;
}

.node-name {
  font-weight: 600;
}
</style>

