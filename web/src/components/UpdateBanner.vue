<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { NAlert, NButton, NIcon, useMessage } from 'naive-ui'
import { CopyOutline, OpenOutline } from '@vicons/ionicons5'
import { api, type UpdateCheck } from '../api/client'
import { copyToClipboard } from '../utils/clipboard'

/**
 * New-version banner, mounted once per signed-in session (App renders it
 * only while the chrome is shown, so a fresh login re-checks). A failed
 * check — network error or `error` in the payload — stays silent: an
 * offline panel should not nag. Dismissing hides it for this browser
 * session, keyed by version so a newer release can still surface.
 */

// Same one-liner as docs/deployment.md「升级」: re-running the installer
// downloads the latest release, swaps the binary and restarts the service.
const UPGRADE_COMMAND =
  'curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh'

const DISMISSED_KEY = 'fragpanel-update-dismissed'

const message = useMessage()
const update = ref<UpdateCheck | null>(null)

function displayVersion(version: string): string {
  return /^\d/.test(version) ? `v${version}` : version
}

onMounted(async () => {
  let result: UpdateCheck
  try {
    result = await api.checkUpdate()
  } catch {
    return
  }
  if (result.error || !result.updateAvailable) return
  try {
    if (sessionStorage.getItem(DISMISSED_KEY) === result.latest) return
  } catch {
    // sessionStorage unavailable (rare); showing the banner is fine.
  }
  update.value = result
})

function onDismiss() {
  if (update.value) {
    try {
      sessionStorage.setItem(DISMISSED_KEY, update.value.latest)
    } catch {
      // Ignore; the banner still hides for this mount.
    }
  }
  update.value = null
}

async function copyUpgradeCommand() {
  if (await copyToClipboard(UPGRADE_COMMAND)) {
    message.success('升级命令已复制，在服务器终端执行即可')
  } else {
    message.error('复制失败，请手动选中命令复制')
  }
}
</script>

<template>
  <div v-if="update" class="update-banner-wrap">
    <n-alert
      type="info"
      closable
      :bordered="false"
      class="update-banner"
      @close="onDismiss"
    >
      <div class="update-banner-body">
        <span>
          FragPanel 有新版本
          <strong>{{ displayVersion(update.latest) }}</strong>
          <template v-if="update.current">
            （当前 {{ displayVersion(update.current) }}）</template
          >。在服务器终端重跑一键安装命令即可升级，数据和密码不受影响：
        </span>
        <span class="update-command">
          <code class="mono">{{ UPGRADE_COMMAND }}</code>
          <n-button size="tiny" quaternary title="复制升级命令" @click="copyUpgradeCommand">
            <template #icon>
              <n-icon><copy-outline /></n-icon>
            </template>
            复制
          </n-button>
        </span>
        <n-button
          v-if="update.releaseUrl"
          tag="a"
          :href="update.releaseUrl"
          target="_blank"
          rel="noopener noreferrer"
          size="tiny"
          quaternary
          type="primary"
        >
          <template #icon>
            <n-icon><open-outline /></n-icon>
          </template>
          查看 Release
        </n-button>
      </div>
    </n-alert>
  </div>
</template>

<style scoped>
.update-banner-wrap {
  margin-bottom: 16px;
}

.update-banner-body {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  line-height: 1.7;
}

.update-command {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  max-width: 100%;
}

.update-command code {
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(128, 128, 128, 0.16);
  font-size: 12.5px;
  word-break: break-all;
}
</style>
