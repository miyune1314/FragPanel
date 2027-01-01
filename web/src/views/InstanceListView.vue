<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NEmpty,
  NGi,
  NGrid,
  NIcon,
  NInput,
  NSkeleton,
  NSpace,
  NSpin,
  NText,
  useMessage,
} from 'naive-ui'
import { AddOutline, FlashOutline, RefreshOutline, SearchOutline } from '@vicons/ionicons5'
import { api, type Instance } from '../api/client'
import StatusTag from '../components/StatusTag.vue'
import InstanceActions from '../components/InstanceActions.vue'
import { defineAsyncComponent } from 'vue'
// Creation wizards load on demand, not with the list.
const InstanceFormModal = defineAsyncComponent(
  () => import('../components/InstanceFormModal.vue'),
)
const QuickCreateModal = defineAsyncComponent(
  () => import('../components/QuickCreateModal.vue'),
)

const router = useRouter()
const message = useMessage()

const instances = ref<Instance[]>([])
const loading = ref(true)
const showCreate = ref(false)
const showQuickCreate = ref(false)
const query = ref('')
const filtered = computed(() => {
  const needle = query.value.trim().toLowerCase()
  if (!needle) return instances.value
  return instances.value.filter((inst) =>
    [inst.name, inst.dir, inst.map ?? '', String(inst.port)]
      .join(' ')
      .toLowerCase()
      .includes(needle),
  )
})
let timer: number | undefined

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    instances.value = await api.listInstances()
  } catch (err) {
    if (!silent) {
      message.error(err instanceof Error ? err.message : '加载实例列表失败')
    }
  } finally {
    loading.value = false
  }
}

function onUpdated(updated: Instance) {
  const index = instances.value.findIndex((i) => i.id === updated.id)
  if (index >= 0) instances.value[index] = updated
}

function onCreated(created: Instance) {
  instances.value.push(created)
  message.success(`实例「${created.name}」已创建`)
}

function onQuickCreated(created: Instance) {
  message.success(
    created.status === 'updating'
      ? `实例「${created.name}」已创建，正在安装 CS2，进度见日志`
      : `实例「${created.name}」已创建并完成配置`,
  )
  void router.push(`/instances/${created.id}`)
}

function playersText(inst: Instance): string {
  if (inst.players === null) return '—'
  return inst.maxPlayers === null
    ? `${inst.players}`
    : `${inst.players} / ${inst.maxPlayers}`
}

onMounted(() => {
  void load()
  timer = window.setInterval(() => void load(true), 5000)
})

onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <div>
    <div class="page-head fp-enter">
      <h2 class="page-title">服务器实例</h2>
      <n-space :size="8" :wrap="true" class="page-actions">
        <n-input
          v-model:value="query"
          data-fp-search
          clearable
          placeholder="搜索实例（ / ）"
          style="width: 200px; max-width: 60vw"
        >
          <template #prefix>
            <n-icon><search-outline /></n-icon>
          </template>
        </n-input>
        <n-button :loading="loading" @click="load()">
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          刷新
        </n-button>
        <n-button @click="showCreate = true">
          <template #icon>
            <n-icon><add-outline /></n-icon>
          </template>
          新建实例
        </n-button>
        <n-button type="primary" @click="showQuickCreate = true">
          <template #icon>
            <n-icon><flash-outline /></n-icon>
          </template>
          快速创建
        </n-button>
      </n-space>
    </div>

    <div v-if="loading && instances.length === 0" class="skeleton-grid" aria-hidden="true">
      <n-skeleton v-for="i in 3" :key="i" height="168px" :sharp="false" />
    </div>
    <n-spin v-else :show="false">
      <n-empty
        v-if="!loading && filtered.length === 0"
        :description="
          instances.length === 0
            ? '还没有实例。用「快速创建」向导几步配好一台 CS2 服务器，或手动新建。'
            : `没有匹配「${query}」的实例。`
        "
        style="padding: 64px 0"
      >
        <template #extra>
          <n-space :size="8">
            <n-button @click="showCreate = true">新建实例</n-button>
            <n-button type="primary" @click="showQuickCreate = true">
              快速创建
            </n-button>
          </n-space>
        </template>
      </n-empty>

      <n-grid v-else cols="1 720:2 1080:3" :x-gap="16" :y-gap="16">
        <n-gi
          v-for="(inst, index) in filtered"
          :key="inst.id"
          class="fp-enter"
          :style="{ '--fp-delay': `${Math.min(index, 8) * 45}ms` }"
        >
          <n-card size="small" hoverable>
            <template #header>
              <n-space align="center" :size="10">
                <span class="instance-name">{{ inst.name }}</span>
                <status-tag :status="inst.status" />
              </n-space>
            </template>
            <div class="meta">
              <div class="meta-row">
                <n-text depth="3">目录</n-text>
                <span class="mono meta-value" :title="inst.dir">{{ inst.dir }}</span>
              </div>
              <div class="meta-row">
                <n-text depth="3">端口</n-text>
                <span class="mono">{{ inst.port }}</span>
              </div>
              <div class="meta-row">
                <n-text depth="3">玩家</n-text>
                <span>{{ playersText(inst) }}</span>
              </div>
              <div class="meta-row">
                <n-text depth="3">地图</n-text>
                <span class="mono">{{ inst.map ?? '—' }}</span>
              </div>
            </div>
            <template #footer>
              <div class="card-foot">
                <instance-actions :instance="inst" @updated="onUpdated" />
                <n-button
                  size="small"
                  quaternary
                  type="primary"
                  @click="router.push(`/instances/${inst.id}`)"
                >
                  详情
                </n-button>
              </div>
            </template>
          </n-card>
        </n-gi>
      </n-grid>
    </n-spin>

    <instance-form-modal
      v-model:show="showCreate"
      :instance="null"
      @saved="onCreated"
    />
    <quick-create-modal v-model:show="showQuickCreate" @created="onQuickCreated" />
  </div>
</template>

<style scoped>
.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 20px;
}

.skeleton-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(320px, 100%), 1fr));
  gap: 16px;
}

@media (max-width: 560px) {
  .page-actions {
    width: 100%;
  }
}

.page-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
}

.instance-name {
  font-size: 15px;
  font-weight: 600;
}

.meta {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
}

.meta-row {
  display: flex;
  gap: 12px;
}

.meta-row > :first-child {
  flex: 0 0 36px;
}

.meta-value {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
</style>
