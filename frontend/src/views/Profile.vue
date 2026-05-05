<template>
  <div>
    <h2 class="mb-4">个人设置</h2>

    <div class="row g-4">
      <div class="col-md-6">
        <div class="card">
          <div class="card-header"><h5 class="mb-0">基本信息</h5></div>
          <div class="card-body">
            <form @submit.prevent="saveProfile">
              <div class="mb-3">
                <label class="form-label">昵称</label>
                <input v-model="form.nickname" class="form-control" />
              </div>
              <div class="mb-3">
                <label class="form-label">你的邀请码</label>
                <div class="input-group">
                  <input :value="authStore.user?.invite_code" class="form-control" readonly />
                  <button class="btn btn-outline-secondary" @click="copyCode">复制</button>
                </div>
                <small class="text-muted">分享这个邀请码给你的伴侣，让对方和你配对。</small>
              </div>
              <div class="mb-3">
                <label class="form-label">与伴侣配对</label>
                <div class="input-group">
                  <input v-model="pairCode" class="form-control" placeholder="输入伴侣的邀请码" />
                  <button class="btn btn-primary" @click="handlePair" :disabled="!pairCode">配对</button>
                </div>
              </div>
              <div v-if="authStore.user?.paired_at" class="alert alert-success">
                已与伴侣配对，配对时间：{{ new Date(authStore.user.paired_at).toLocaleDateString() }}
              </div>
              <button type="submit" class="btn btn-primary">保存</button>
            </form>
          </div>
        </div>
      </div>

      <div class="col-md-6">
        <div class="card">
          <div class="card-header"><h5 class="mb-0">自定义背景</h5></div>
          <div class="card-body">
            <div class="mb-3">
              <label class="form-label">上传背景图片</label>
              <input type="file" class="form-control" accept="image/*" @change="uploadBackground" />
            </div>
            <div v-if="form.background_url || authStore.user?.background_url" class="mb-3">
              <label class="form-label">当前背景预览</label>
              <img :src="form.background_url || authStore.user?.background_url" style="max-width: 100%; max-height: 200px; object-fit: cover" class="rounded" />
            </div>
            <div class="mb-3">
              <label class="form-label">或选择背景颜色</label>
              <div class="d-flex gap-2">
                <button
                  v-for="c in colors"
                  :key="c"
                  class="btn p-2"
                  :style="{ backgroundColor: c, width: '40px', height: '40px' }"
                  :class="form.background_color === c ? 'border border-dark' : 'border'"
                  @click="form.background_color = c"
                ></button>
              </div>
            </div>
            <button class="btn btn-primary" @click="saveBackground">应用背景</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useAuthStore } from '../stores/auth'
import api from '../api'

const authStore = useAuthStore()
const form = ref({
  nickname: authStore.user?.nickname || '',
  background_color: authStore.user?.background_color || '',
})
const pairCode = ref('')

const colors = ['#f8f9fa', '#e3f2fd', '#f3e5f5', '#e8f5e9', '#fff3e0', '#fce4ec', '#e0f7fa', '#212529']

async function saveProfile() {
  await authStore.updateProfile(form.value)
  alert('个人资料已更新！')
}

async function uploadBackground(e) {
  const file = e.target.files[0]
  if (!file) return
  const formData = new FormData()
  formData.append('image', file)
  const res = await api.post('/api/upload/image', formData, { headers: { 'Content-Type': 'multipart/form-data' } })
  form.value.background_url = res.data.url
}

async function saveBackground() {
  await authStore.updateProfile({
    background_url: form.value.background_url || authStore.user?.background_url,
    background_color: form.value.background_color,
  })
  alert('背景已更新！刷新页面查看效果。')
}

async function handlePair() {
  await authStore.pair(pairCode.value)
  pairCode.value = ''
  alert('配对成功！')
}

function copyCode() {
  navigator.clipboard.writeText(authStore.user?.invite_code)
  alert('邀请码已复制！')
}
</script>
