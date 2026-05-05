<template>
  <nav class="navbar navbar-expand-lg navbar-dark bg-dark">
    <div class="container">
      <router-link class="navbar-brand" to="/">情侣日记</router-link>
      <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNav">
        <span class="navbar-toggler-icon"></span>
      </button>
      <div class="collapse navbar-collapse" id="navbarNav">
        <ul class="navbar-nav me-auto">
          <li class="nav-item">
            <router-link class="nav-link" to="/">首页</router-link>
          </li>
          <li class="nav-item">
            <router-link class="nav-link" to="/emotions">情绪</router-link>
          </li>
          <li class="nav-item">
            <router-link class="nav-link" to="/timeline">时间轴</router-link>
          </li>
          <li class="nav-item">
            <router-link class="nav-link" to="/anniversaries">纪念日</router-link>
          </li>
          <li class="nav-item">
            <router-link class="nav-link" to="/profile">个人设置</router-link>
          </li>
        </ul>
        <div class="d-flex align-items-center">
          <span class="text-light me-3">{{ authStore.user?.nickname }}</span>
          <button class="btn btn-outline-light btn-sm" @click="handleLogout">退出登录</button>
        </div>
      </div>
    </div>
  </nav>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const authStore = useAuthStore()
const router = useRouter()

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>
