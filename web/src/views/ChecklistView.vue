<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NCollapse,
  NCollapseItem,
  NEmpty,
  NIcon,
  NList,
  NListItem,
  NProgress,
  NSpin,
  NText,
  NTooltip,
  useMessage,
} from 'naive-ui'
import {
  CheckmarkCircle,
  CloseCircle,
  CopyOutline,
  DocumentTextOutline,
  OpenOutline,
  RefreshOutline,
  Warning,
} from '@vicons/ionicons5'
import {
  api,
  roleAtLeast,
  type ChecklistItem,
  type ChecklistReport,
  type ChecklistStatus,
} from '../api/client'
import { copyToClipboard } from '../utils/clipboard'

const message = useMessage()

const items = ref<ChecklistItem[]>([])
const loading = ref(true)
const refreshing = ref(false)
const loadError = ref('')

const okCount = computed(
  () => items.value.filter((item) => item.status === 'ok').length,
)
const warnCount = computed(
  () => items.value.filter((item) => item.status === 'warn').length,
)
const failCount = computed(
  () => items.value.filter((item) => item.status === 'fail').length,
)
const passPercent = computed(() =>
  items.value.length === 0
    ? 0
    : Math.round((okCount.value / items.value.length) * 100),
)
const progressStatus = computed(() =>
  failCount.value > 0 ? 'error' : warnCount.value > 0 ? 'warning' : 'success',
)

const STATUS_ICON: Record<ChecklistStatus, typeof CheckmarkCircle> = {
  ok: CheckmarkCircle,
  warn: Warning,
  fail: CloseCircle,
}

const STATUS_COLOR: Record<ChecklistStatus, string> = {
  ok: '#18a058',
  warn: '#f0a020',
  fail: '#d03050',
}

async function load(silent = false) {
  if (silent) {
    refreshing.value = true
  } else {
    loading.value = true
  }
  try {
    items.value = await api.checklist(silent)
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : '加载检查清单失败'
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

onMounted(() => void load())

interface HintPart {
  text: string
  code: boolean
}

/**
 * Split a hint into plain text and copyable command parts. Backtick-quoted
 * segments count as commands; a hint that is itself a shell command (starts
 * with a known tool or contains a pipe/chain) is treated as one command.
 */
function hintParts(hint: string): HintPart[] {
  if (hint.includes('`')) {
    return hint
      .split(/`([^`]+)`/)
      .map((text, i) => ({ text, code: i % 2 === 1 }))
      .filter((part) => part.text !== '')
  }
  const trimmed = hint.trim()
  const looksLikeCommand =
    /^(sudo\s+)?(apt|apt-get|dpkg|systemctl|service|chmod|chown|mkdir|cd|export|ulimit|sysctl|ufw|iptables|firewall-cmd|steamcmd|\.\/|\/)/.test(
      trimmed,
    ) || /\s(&&|\|\||\|)\s/.test(trimmed)
  return [{ text: hint, code: looksLikeCommand }]
}

async function copyText(text: string, successText = '已复制'): Promise<boolean> {
  const ok = await copyToClipboard(text)
  if (ok) {
    message.success(successText)
  } else {
    message.error('复制失败，请手动选中复制')
  }
  return ok
}

/** Fix commands to render; drops any already spelled out inside the hint. */
function fixCommands(item: ChecklistItem): string[] {
  return (item.fixCommands ?? []).filter(
    (command) => command.trim() !== '' && !(item.hint ?? '').includes(command),
  )
}

/** The GSLT item gets an apply link on top of whatever the backend says. */
function isGsltItem(item: ChecklistItem): boolean {
  return /gslt/i.test(item.id) || /gslt/i.test(item.label)
}

// Self-check report (operator+; the backend 403s viewers, so the button is
// disabled for them instead of failing on click).
const canReport = computed(() => roleAtLeast('operator'))
const report = ref<ChecklistReport | null>(null)
const reportLoading = ref(false)
const reportExpanded = ref<string[]>([])

async function fetchReport(): Promise<ChecklistReport | null> {
  reportLoading.value = true
  try {
    report.value = await api.checklistReport()
    return report.value
  } catch (err) {
    message.error(
      err instanceof Error ? `生成自检报告失败：${err.message}` : '生成自检报告失败',
    )
    return null
  } finally {
    reportLoading.value = false
  }
}

async function copyReport() {
  const fresh = await fetchReport()
  if (!fresh) return
  const ok = await copyText(fresh.text, '自检报告已复制，可粘贴发给维护者排查')
  if (!ok) {
    // Clipboard blocked: open the preview so it can be copied by hand.
    reportExpanded.value = ['report']
  }
}

async function onReportExpand(names: string[]) {
  reportExpanded.value = names
  if (names.includes('report') && !report.value && !reportLoading.value) {
    await fetchReport()
  }
}

function formatGeneratedAt(value: string): string {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN')
}
</script>

<template>
  <div>
    <div class="checklist-head fp-enter">
      <div>
        <h2 class="checklist-title">部署检查</h2>
        <n-text depth="3">
          检查这台机器是否满足运行 CS2 服务器的条件；有问题的项目会给出处理办法。
        </n-text>
      </div>
      <div class="checklist-actions">
        <n-tooltip v-if="!canReport" trigger="hover">
          <template #trigger>
            <span>
              <n-button size="small" disabled>
                <template #icon>
                  <n-icon><document-text-outline /></n-icon>
                </template>
                复制自检报告
              </n-button>
            </span>
          </template>
          自检报告需要操作员或管理员权限
        </n-tooltip>
        <n-button
          v-else
          size="small"
          :loading="reportLoading"
          @click="copyReport"
        >
          <template #icon>
            <n-icon><document-text-outline /></n-icon>
          </template>
          复制自检报告
        </n-button>
        <n-button
          size="small"
          :loading="refreshing"
          :disabled="loading"
          @click="load(true)"
        >
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          重新检查
        </n-button>
      </div>
    </div>

    <n-spin :show="loading">
      <n-alert v-if="loadError" type="error" :bordered="false">
        <div class="checklist-error">
          <span>{{ loadError }}</span>
          <n-button size="small" @click="load()">重试</n-button>
        </div>
      </n-alert>

      <template v-else-if="!loading">
        <n-card
          v-if="items.length > 0"
          size="small"
          class="fp-enter"
          style="margin-bottom: 16px; --fp-delay: 60ms"
        >
          <div class="checklist-summary">
            <span class="summary-count">
              {{ okCount }}/{{ items.length }} 通过
            </span>
            <n-text v-if="warnCount > 0" type="warning">
              {{ warnCount }} 项警告
            </n-text>
            <n-text v-if="failCount > 0" type="error">
              {{ failCount }} 项未通过
            </n-text>
            <n-text v-if="warnCount === 0 && failCount === 0" type="success">
              全部通过，可以开始部署
            </n-text>
          </div>
          <n-progress
            type="line"
            :percentage="passPercent"
            :status="progressStatus"
            :show-indicator="false"
            :height="6"
            style="margin-top: 10px"
          />
        </n-card>

        <n-card
          v-if="canReport"
          size="small"
          class="fp-enter"
          style="margin-bottom: 16px; --fp-delay: 90ms"
        >
          <n-collapse
            :expanded-names="reportExpanded"
            @update:expanded-names="onReportExpand"
          >
            <n-collapse-item title="自检报告预览" name="report">
              <n-spin :show="reportLoading && !report">
                <template v-if="report">
                  <div class="report-meta">
                    <n-text depth="3">
                      {{ formatGeneratedAt(report.generatedAt) }} · FragPanel
                      v{{ report.version }} · {{ report.os }}/{{ report.arch }}
                    </n-text>
                    <n-button
                      size="tiny"
                      quaternary
                      @click="copyText(report.text, '自检报告已复制')"
                    >
                      <template #icon>
                        <n-icon><copy-outline /></n-icon>
                      </template>
                      复制报告
                    </n-button>
                  </div>
                  <pre class="report-text mono">{{ report.text }}</pre>
                </template>
                <n-text v-else depth="3">
                  展开后生成报告；也可以直接点上方「复制自检报告」。
                </n-text>
              </n-spin>
            </n-collapse-item>
          </n-collapse>
        </n-card>

        <n-empty
          v-if="items.length === 0"
          description="暂无检查项目"
          style="padding: 48px 0"
        />

        <n-list v-else bordered class="fp-stagger checklist-list">
          <n-list-item v-for="item in items" :key="item.id">
            <div class="checklist-item">
              <n-icon
                :size="22"
                :color="STATUS_COLOR[item.status]"
                class="checklist-icon"
              >
                <component :is="STATUS_ICON[item.status]" />
              </n-icon>
              <div class="checklist-body">
                <div class="checklist-label">{{ item.label }}</div>
                <n-text v-if="item.detail" depth="3" class="checklist-detail">
                  {{ item.detail }}
                </n-text>
                <div v-if="item.hint" class="checklist-hint">
                  <template
                    v-for="(part, i) in hintParts(item.hint)"
                    :key="i"
                  >
                    <span v-if="part.code" class="hint-command">
                      <code class="mono">{{ part.text }}</code>
                      <n-button
                        size="tiny"
                        quaternary
                        title="复制命令"
                        @click="copyText(part.text)"
                      >
                        <template #icon>
                          <n-icon><copy-outline /></n-icon>
                        </template>
                        复制
                      </n-button>
                    </span>
                    <span v-else>{{ part.text }}</span>
                  </template>
                </div>
                <div
                  v-if="isGsltItem(item) && item.status !== 'ok'"
                  class="checklist-gslt"
                >
                  <span>
                    还没有 GSLT？到 Steam 游戏服务器管理页申请，App ID 填
                    <strong>730</strong>（CS2），生成后把令牌填到实例的
                    GSLT 字段里：
                  </span>
                  <n-button
                    tag="a"
                    href="https://steamcommunity.com/dev/managegameservers"
                    target="_blank"
                    rel="noopener noreferrer"
                    size="tiny"
                    quaternary
                    type="primary"
                  >
                    <template #icon>
                      <n-icon><open-outline /></n-icon>
                    </template>
                    申请 GSLT
                  </n-button>
                </div>
                <div
                  v-if="fixCommands(item).length > 0"
                  class="fix-commands"
                  :class="`fix-commands--${item.status}`"
                >
                  <div class="fix-commands-title">
                    修复命令（在服务器终端执行）：
                  </div>
                  <div
                    v-for="command in fixCommands(item)"
                    :key="command"
                    class="fix-command"
                  >
                    <code class="mono">{{ command }}</code>
                    <n-button
                      size="tiny"
                      quaternary
                      title="复制命令"
                      @click="copyText(command)"
                    >
                      <template #icon>
                        <n-icon><copy-outline /></n-icon>
                      </template>
                      复制
                    </n-button>
                  </div>
                </div>
              </div>
            </div>
          </n-list-item>
        </n-list>
      </template>
    </n-spin>
  </div>
</template>

<style scoped>
.checklist-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 20px;
}

.checklist-title {
  margin: 0 0 4px;
  font-size: 22px;
  font-weight: 600;
}

.checklist-error {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.checklist-summary {
  display: flex;
  align-items: baseline;
  gap: 14px;
  flex-wrap: wrap;
}

.summary-count {
  font-size: 16px;
  font-weight: 600;
}

.checklist-item {
  display: flex;
  gap: 12px;
  align-items: flex-start;
}

.checklist-icon {
  flex-shrink: 0;
  margin-top: 1px;
}

.checklist-body {
  min-width: 0;
}

.checklist-label {
  font-weight: 500;
  line-height: 1.5;
}

.checklist-detail {
  display: block;
  font-size: 13px;
  line-height: 1.6;
  word-break: break-word;
}

.checklist-hint {
  margin-top: 6px;
  font-size: 13px;
  line-height: 1.7;
  word-break: break-word;
}

.hint-command {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  vertical-align: middle;
}

.hint-command code {
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(128, 128, 128, 0.16);
  font-size: 12.5px;
  word-break: break-all;
}

.checklist-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.report-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 8px;
  font-size: 13px;
}

.report-text {
  margin: 0;
  padding: 12px;
  max-height: 320px;
  overflow: auto;
  border-radius: 6px;
  background: rgba(128, 128, 128, 0.1);
  font-size: 12.5px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}

.checklist-gslt {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 6px;
  font-size: 13px;
  line-height: 1.7;
}

.fix-commands {
  margin-top: 8px;
  padding: 8px 12px;
  border-left: 3px solid rgba(128, 128, 128, 0.4);
  border-radius: 0 6px 6px 0;
  background: rgba(128, 128, 128, 0.08);
}

.fix-commands--fail {
  border-left-color: #d03050;
  background: rgba(208, 48, 80, 0.07);
}

.fix-commands--warn {
  border-left-color: #f0a020;
  background: rgba(240, 160, 32, 0.08);
}

.fix-commands-title {
  font-size: 13px;
  font-weight: 500;
  margin-bottom: 4px;
}

.fix-command {
  display: flex;
  align-items: flex-start;
  gap: 4px;
  padding: 2px 0;
}

.fix-command code {
  flex: 1;
  min-width: 0;
  padding: 2px 6px;
  border-radius: 4px;
  background: rgba(128, 128, 128, 0.16);
  font-size: 12.5px;
  line-height: 1.6;
  word-break: break-all;
}

.fix-command .n-button {
  flex-shrink: 0;
}
@media (max-width: 720px) {
  .hint-command {
    display: flex;
    align-items: flex-start;
    width: 100%;
  }
  .hint-command code {
    flex: 1;
    min-width: 0;
  }
  .hint-command .n-button {
    flex-shrink: 0;
  }
  .checklist-body {
    flex: 1;
  }
}
</style>
