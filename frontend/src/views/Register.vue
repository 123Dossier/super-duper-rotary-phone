<template>
  <div class="d-flex justify-content-center align-items-center" style="min-height: 100vh">
    <div class="card p-4" style="max-width: 400px; width: 100%">
      <h2 class="text-center mb-4">注册</h2>
      <form @submit.prevent="handleRegister">
        <div class="mb-3">
          <label class="form-label">昵称</label>
          <input v-model="nickname" type="text" class="form-control" required />
        </div>
        <div class="mb-3">
          <label class="form-label">邮箱</label>
          <input v-model="email" type="email" class="form-control" required />
        </div>
        <div class="mb-3">
          <label class="form-label">密码（至少 8 个字符）</label>
          <input v-model="password" type="password" class="form-control" required minlength="8" />
        </div>
        <div v-if="error" class="alert alert-danger">{{ error }}</div>
        <div v-if="success" class="alert alert-success">
          注册成功！你的邀请码是：<strong>{{ inviteCode }}</strong>。分享给你的伴侣吧！
          <router-link to="/login">去登录</router-link>
        </div>
        <button type="submit" class="btn btn-primary w-100" :disabled="loading || success">
          {{ loading ? '注册中...' : '注册' }}
        </button>
      </form>
      <p class="text-center mt-3">
        已有账号？<router-link to="/login">立即登录</router-link>
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useAuthStore } from '../stores/auth'

const nickname = ref('')
const email = ref('')
const password = ref('')
const error = ref('')
const success = ref(false)
const inviteCode = ref('')
const loading = ref(false)
const authStore = useAuthStore()

async function handleRegister() {
  loading.value = true
  error.value = ''
  try {
    const res = await authStore.register(email.value, password.value, nickname.value)
    inviteCode.value = res.invite_code
    success.value = true
  } catch (err) {
    error.value = err.response?.data?.message || '注册失败，请重试'
  } finally {
    loading.value = false
  }
}
</script>
