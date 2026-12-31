<script setup lang="ts">
import { computed } from 'vue'
import { NTag } from 'naive-ui'
import { STATUS_LABELS, type InstanceStatus } from '../api/client'

const props = defineProps<{ status: InstanceStatus }>()

const type = computed(() => {
  switch (props.status) {
    case 'running':
      return 'success'
    case 'starting':
    case 'stopping':
    case 'updating':
      return 'warning'
    default:
      return 'default'
  }
})

const dotClass = computed(() => {
  switch (props.status) {
    case 'running':
      return 'dot-running'
    case 'starting':
    case 'stopping':
    case 'updating':
      return 'dot-transition'
    default:
      return 'dot-stopped'
  }
})
</script>

<template>
  <n-tag :type="type" size="small" round :bordered="false">
    <span class="status-inner">
      <span class="status-dot" :class="dotClass" />
      <!-- Keyed by status so a flip (启动中 → 运行中) replays the pop. -->
      <span :key="status" class="status-text">{{ STATUS_LABELS[status] }}</span>
    </span>
  </n-tag>
</template>

<style scoped>
.status-inner {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.status-dot {
  flex: none;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #a8a8a8;
  transition: background-color var(--fp-motion-base) var(--fp-ease-in-out);
}

.dot-running {
  background: #18a058;
  animation: fp-dot-pulse 2s var(--fp-ease-out) infinite;
}

.dot-transition {
  background: #f0a020;
  animation: fp-dot-pulse-warn 1.2s var(--fp-ease-out) infinite;
}

.status-text {
  display: inline-block;
  animation: fp-pop var(--fp-motion-base) var(--fp-ease-out) both;
}
</style>
