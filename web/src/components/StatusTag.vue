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
</script>

<template>
  <n-tag :type="type" size="small" round :bordered="false">
    {{ STATUS_LABELS[status] }}
  </n-tag>
</template>
