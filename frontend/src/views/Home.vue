<template>
  <div>
    <div class="d-flex justify-content-between align-items-center mb-4">
      <h2>我的日记</h2>
      <router-link to="/diary/new" class="btn btn-primary">写新日记</router-link>
    </div>

    <div v-if="diaries.length === 0" class="text-center py-5 text-muted">
      <h4>还没有日记</h4>
      <p>开始写你的第一篇日记吧！</p>
    </div>

    <div class="row g-4">
      <div v-for="diary in diaries" :key="diary.id" class="col-md-6 col-lg-4">
        <div class="card h-100 shadow-sm" @click="viewDiary(diary.id)" style="cursor: pointer">
          <div v-if="diary.photos && diary.photos.length > 0" class="card-img-top overflow-hidden" style="height: 180px">
            <img :src="diary.photos[0].url" class="w-100 h-100" style="object-fit: cover" />
          </div>
          <div class="card-body">
            <div class="d-flex justify-content-between align-items-center mb-2">
              <span class="emotion-badge" :class="diary.emotion">{{ emotionEmoji(diary.emotion) }}</span>
              <span class="badge" :class="visibilityBadge(diary.visibility)">{{ visibilityLabel(diary.visibility) }}</span>
            </div>
            <h5 class="card-title">{{ diary.title }}</h5>
            <p class="card-text text-muted">{{ diary.content.substring(0, 100) }}...</p>
            <small class="text-muted">{{ formatDate(diary.post_date) }}</small>
            <div class="mt-2">
              <span class="me-2">&#10084; {{ diary.like_count || 0 }}</span>
              <span>{{ diary.comments?.length || 0 }} 条评论</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import api from '../api'

const diaries = ref([])
const router = useRouter()

const emotionMap = {
  happy: '😊',
  sad: '😢',
  angry: '😠',
  miss: '🥰',
  calm: '😌',
  excited: '🤩',
}

function emotionEmoji(emotion) {
  return emotionMap[emotion] || '📝'
}

function visibilityBadge(v) {
  const map = { private: 'bg-secondary', partner: 'bg-info', shared: 'bg-success' }
  return map[v] || 'bg-secondary'
}

function visibilityLabel(v) {
  const map = { private: '仅自己', partner: '仅对方', shared: '共同可见' }
  return map[v] || v
}

function formatDate(dateStr) {
  return new Date(dateStr).toLocaleDateString()
}

function viewDiary(id) {
  router.push(`/diary/${id}`)
}

onMounted(async () => {
  const res = await api.get('/api/diaries')
  diaries.value = res.data
})
</script>

<style scoped>
.card:hover {
  transform: translateY(-2px);
  transition: transform 0.2s;
}
.emotion-badge {
  font-size: 1.5rem;
}
</style>
