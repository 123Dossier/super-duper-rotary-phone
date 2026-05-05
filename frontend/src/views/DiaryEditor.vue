<template>
  <div>
    <h2 class="mb-4">{{ isEdit ? '编辑日记' : '写新日记' }}</h2>
    <form @submit.prevent="handleSave">
      <div class="mb-3">
        <label class="form-label">标题</label>
        <input v-model="form.title" type="text" class="form-control" required />
      </div>

      <div class="mb-3">
        <label class="form-label">日期</label>
        <input v-model="form.post_date" type="date" class="form-control" />
      </div>

      <div class="mb-3">
        <label class="form-label">心情</label>
        <div class="d-flex gap-2 flex-wrap">
          <button
            v-for="e in emotions"
            :key="e.value"
            type="button"
            class="btn"
            :class="form.emotion === e.value ? 'btn-primary' : 'btn-outline-secondary'"
            @click="form.emotion = e.value"
          >
            {{ e.emoji }} {{ e.label }}
          </button>
        </div>
      </div>

      <div class="mb-3">
        <label class="form-label">可见性</label>
        <select v-model="form.visibility" class="form-select">
          <option value="private">仅自己可见</option>
          <option value="partner">仅对方可见</option>
          <option value="shared">共同可见</option>
        </select>
      </div>

      <div class="mb-3">
        <label class="form-label">内容</label>
        <textarea v-model="form.content" class="form-control" rows="8"></textarea>
      </div>

      <div class="mb-3">
        <label class="form-label">照片</label>
        <input type="file" class="form-control" multiple accept="image/*" @change="handleFileSelect" />
        <div v-if="photoPreviews.length > 0" class="d-flex gap-2 mt-2 flex-wrap">
          <div v-for="(src, i) in photoPreviews" :key="i" class="position-relative">
            <img :src="src" style="width: 100px; height: 100px; object-fit: cover" class="rounded" />
            <button type="button" class="btn btn-sm btn-danger position-absolute top-0 end-0" @click="removePhoto(i)">x</button>
          </div>
        </div>
      </div>

      <div v-if="error" class="alert alert-danger">{{ error }}</div>

      <button type="submit" class="btn btn-primary" :disabled="loading">
        {{ loading ? '保存中...' : '保存' }}
      </button>
      <router-link to="/" class="btn btn-secondary ms-2">取消</router-link>
    </form>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '../api'

const route = useRoute()
const router = useRouter()
const isEdit = computed(() => !!route.params.id)

const emotions = [
  { value: 'happy', emoji: '😊', label: '开心' },
  { value: 'sad', emoji: '😢', label: '难过' },
  { value: 'angry', emoji: '😠', label: '生气' },
  { value: 'miss', emoji: '🥰', label: '想念' },
  { value: 'calm', emoji: '😌', label: '平静' },
  { value: 'excited', emoji: '🤩', label: '兴奋' },
]

const form = ref({
  title: '',
  content: '',
  emotion: 'happy',
  visibility: 'shared',
  post_date: new Date().toISOString().split('T')[0],
  photos: [],
})

const photoFiles = ref([])
const photoPreviews = ref([])
const error = ref('')
const loading = ref(false)

function handleFileSelect(e) {
  const files = Array.from(e.target.files)
  files.forEach((file) => {
    photoFiles.value.push(file)
    photoPreviews.value.push(URL.createObjectURL(file))
  })
}

function removePhoto(index) {
  photoFiles.value.splice(index, 1)
  photoPreviews.value.splice(index, 1)
}

async function uploadPhotos() {
  const urls = []
  for (const file of photoFiles.value) {
    const formData = new FormData()
    formData.append('image', file)
    const res = await api.post('/api/upload/image', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
    urls.push(res.data.url)
  }
  return urls
}

async function handleSave() {
  loading.value = true
  error.value = ''
  try {
    const photoUrls = await uploadPhotos()
    const payload = {
      ...form.value,
      photos: [...(form.value.photos || []), ...photoUrls],
    }

    if (isEdit.value) {
      await api.put(`/api/diaries/${route.params.id}`, payload)
    } else {
      await api.post('/api/diaries', payload)
    }
    router.push('/')
  } catch (err) {
    error.value = err.response?.data?.message || '保存失败，请重试'
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  if (isEdit.value) {
    const res = await api.get(`/api/diaries/${route.params.id}`)
    const d = res.data
    form.value = {
      title: d.title,
      content: d.content,
      emotion: d.emotion,
      visibility: d.visibility,
      post_date: new Date(d.post_date).toISOString().split('T')[0],
      photos: d.photos?.map((p) => p.url) || [],
    }
    photoPreviews.value = form.value.photos
  }
})
</script>
