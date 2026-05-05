<template>
  <div>
    <h2 class="mb-4">时间轴</h2>

    <div class="card mb-4">
      <div class="card-body">
        <div class="row g-2">
          <div class="col-md-3">
            <label class="form-label">情绪</label>
            <select v-model="filters.emotion" class="form-select" @change="loadDiaries">
              <option value="">全部</option>
              <option v-for="e in emotions" :key="e.value" :value="e.value">{{ e.emoji }} {{ e.label }}</option>
            </select>
          </div>
          <div class="col-md-2">
            <div class="form-check mt-4">
              <input class="form-check-input" type="checkbox" v-model="filters.hasPhotos" @change="loadDiaries" />
              <label class="form-check-label">有照片</label>
            </div>
          </div>
          <div class="col-md-3">
            <label class="form-label">开始日期</label>
            <input type="date" v-model="filters.from" class="form-control" @change="loadDiaries" />
          </div>
          <div class="col-md-3">
            <label class="form-label">结束日期</label>
            <input type="date" v-model="filters.to" class="form-control" @change="loadDiaries" />
          </div>
        </div>
      </div>
    </div>

    <div class="timeline">
      <div v-for="diary in filteredDiaries" :key="diary.id" class="timeline-item">
        <div class="timeline-marker" :class="emotionColor(diary.emotion)"></div>
        <div class="timeline-content card" @click="viewDiary(diary.id)" style="cursor: pointer">
          <div class="card-body">
            <div class="d-flex justify-content-between align-items-center mb-2">
              <h5 class="card-title mb-0">{{ diary.title }}</h5>
              <span class="fs-4">{{ emotionEmoji(diary.emotion) }}</span>
            </div>
            <small class="text-muted">{{ formatDate(diary.post_date) }} - {{ diary.user?.nickname }}</small>
            <p class="card-text mt-2">{{ diary.content.substring(0, 150) }}...</p>
            <div v-if="diary.photos && diary.photos.length > 0" class="d-flex gap-2 mt-2">
              <img v-for="p in diary.photos.slice(0, 3)" :key="p.id" :src="p.url" style="width: 80px; height: 60px; object-fit: cover" class="rounded" />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import api from '../api'

const router = useRouter()
const diaries = ref([])

const emotions = [
  { value: 'happy', emoji: '😊', label: '开心' },
  { value: 'sad', emoji: '😢', label: '难过' },
  { value: 'angry', emoji: '😠', label: '生气' },
  { value: 'miss', emoji: '🥰', label: '想念' },
  { value: 'calm', emoji: '😌', label: '平静' },
  { value: 'excited', emoji: '🤩', label: '兴奋' },
]

const emotionMap = { happy: '😊', sad: '😢', angry: '😠', miss: '🥰', calm: '😌', excited: '🤩' }
function emotionEmoji(e) { return emotionMap[e] || '📝' }
function emotionColor(e) { return { happy: 'bg-success', sad: 'bg-primary', angry: 'bg-danger', miss: 'bg-warning', calm: 'bg-info', excited: 'bg-secondary' }[e] || 'bg-light' }
function formatDate(d) { return new Date(d).toLocaleDateString() }

const filters = ref({ emotion: '', hasPhotos: false, from: '', to: '' })

const filteredDiaries = computed(() => {
  let result = diaries.value
  if (filters.value.emotion) {
    result = result.filter((d) => d.emotion === filters.value.emotion)
  }
  if (filters.value.hasPhotos) {
    result = result.filter((d) => d.photos && d.photos.length > 0)
  }
  if (filters.value.from) {
    result = result.filter((d) => new Date(d.post_date) >= new Date(filters.value.from))
  }
  if (filters.value.to) {
    result = result.filter((d) => new Date(d.post_date) <= new Date(filters.value.to))
  }
  return result
})

async function loadDiaries() {
  const res = await api.get('/api/diaries')
  diaries.value = res.data
}

function viewDiary(id) {
  router.push(`/diary/${id}`)
}

onMounted(loadDiaries)
</script>

<style scoped>
.timeline {
  position: relative;
  padding-left: 40px;
}
.timeline::before {
  content: '';
  position: absolute;
  left: 15px;
  top: 0;
  bottom: 0;
  width: 2px;
  background: #dee2e6;
}
.timeline-item {
  position: relative;
  margin-bottom: 1.5rem;
}
.timeline-marker {
  position: absolute;
  left: -32px;
  top: 20px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  border: 2px solid #fff;
  z-index: 1;
}
</style>
