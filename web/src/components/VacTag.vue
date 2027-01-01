<script setup lang="ts">
import { computed } from 'vue'
import { NTag } from 'naive-ui'
import type { Instance } from '../api/client'

const props = defineProps<{ instance: Instance }>()

/** Runtime state wins while running; otherwise show the configured switch. */
const label = computed(() => {
  const inst = props.instance
  if (inst.status === 'running' && inst.vacActive !== null) {
    return inst.vacActive ? 'VAC 已激活' : 'VAC 未激活'
  }
  return inst.vac ? 'VAC 开' : 'VAC 关'
})

const type = computed(() => {
  const inst = props.instance
  if (inst.status === 'running' && inst.vacActive !== null) {
    return inst.vacActive ? 'success' : 'warning'
  }
  return inst.vac ? 'success' : 'warning'
})
</script>

<template>
  <n-tag :type="type" size="small" round :bordered="false">{{ label }}</n-tag>
</template>
