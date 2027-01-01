<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NAlert, NButton, NCard, NForm, NFormItem, NInput, NText } from 'naive-ui'
import { ApiError, api } from '../api/client'

const route = useRoute()
const router = useRouter()

const username = ref('admin')
const password = ref('')
const loading = ref(false)
const error = ref('')
const errorShake = ref(0)

async function onSubmit() {
  if (!username.value.trim()) {
    error.value = '请输入用户名'
    errorShake.value += 1
    return
  }
  if (!password.value) {
    error.value = '请输入密码'
    errorShake.value += 1
    return
  }
  loading.value = true
  error.value = ''
  try {
    await api.login(username.value, password.value)
    const redirect =
      typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await router.push(redirect)
  } catch (err) {
    errorShake.value += 1
    error.value =
      err instanceof ApiError && err.status === 401
        ? '用户名或密码不正确'
        : err instanceof Error
          ? err.message
          : '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-wrap">
    <n-card class="login-card fp-enter" :bordered="true">
      <h1 class="login-title">FragPanel</h1>
      <n-text depth="3">CS2 服务器管理面板</n-text>
      <n-alert
        v-if="error"
        :key="errorShake"
        class="fp-shake"
        type="error"
        :bordered="false"
        style="margin-top: 20px"
      >
        {{ error }}
      </n-alert>
      <n-form style="margin-top: 20px" @submit.prevent="onSubmit">
        <n-form-item label="用户名" :show-feedback="false">
          <n-input
            v-model:value="username"
            placeholder="admin"
            autocomplete="username" inputmode="text" enterkeyhint="next"
            @keyup.enter="onSubmit"
          />
        </n-form-item>
        <n-form-item
          label="密码"
          :show-feedback="false"
          style="margin-top: 12px"
        >
          <n-input
            v-model:value="password"
            type="password"
            show-password-on="click"
            placeholder="请输入密码" autocomplete="current-password" enterkeyhint="go"
            autofocus
            @keyup.enter="onSubmit"
          />
        </n-form-item>
        <n-button
          type="primary"
          block
          :loading="loading"
          style="margin-top: 16px"
          @click="onSubmit"
        >
          登录
        </n-button>
      </n-form>
    </n-card>
  </div>
</template>

<style scoped>
.login-wrap {
  min-height: 100%;
  min-height: 100dvh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: calc(20px + env(safe-area-inset-top, 0px))
    max(16px, env(safe-area-inset-right, 0px))
    calc(20px + env(safe-area-inset-bottom, 0px))
    max(16px, env(safe-area-inset-left, 0px));
}
@media (max-width: 720px) {
  .login-wrap {
    align-items: flex-start;
    padding-top: calc(12dvh + env(safe-area-inset-top, 0px));
  }
  .login-card .n-button {
    min-height: 48px;
    font-size: 16px;
  }
}

.login-card {
  width: min(360px, calc(100vw - 32px));
  max-width: 100%;
}

.login-title {
  margin: 0 0 4px;
  font-size: 24px;
  font-weight: 600;
}
</style>
