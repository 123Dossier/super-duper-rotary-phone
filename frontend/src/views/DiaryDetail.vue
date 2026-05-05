<template>
  <div v-if="diary">
    <div class="d-flex justify-content-between align-items-center mb-4">
      <h2>{{ diary.title }}</h2>
      <div>
        <router-link v-if="isOwner" :to="`/diary/${diary.id}/edit`" class="btn btn-sm btn-outline-primary me-2">编辑</router-link>
        <button v-if="isOwner" class="btn btn-sm btn-outline-danger" @click="handleDelete">删除</button>
      </div>
    </div>

    <div class="mb-3">
      <span class="fs-3 me-2">{{ emotionEmoji(diary.emotion) }}</span>
      <span class="badge" :class="visibilityBadge(diary.visibility)">{{ visibilityLabel(diary.visibility) }}</span>
      <span class="text-muted ms-2">{{ formatDate(diary.post_date) }}</span>
      <span class="text-muted ms-2">{{ diary.user?.nickname }}</span>
    </div>

    <div v-if="diary.photos && diary.photos.length > 0" class="mb-3 d-flex gap-2 flex-wrap">
      <img
        v-for="photo in diary.photos"
        :key="photo.id"
        :src="photo.url"
        class="rounded"
        style="max-width: 300px; max-height: 200px; object-fit: cover"
      />
    </div>

    <div class="card mb-4">
      <div class="card-body">
        <p class="card-text" style="white-space: pre-wrap">{{ diary.content }}</p>
      </div>
    </div>

    <div class="mb-4">
      <button class="btn" :class="diary.is_liked ? 'btn-danger' : 'btn-outline-danger'" @click="handleLike">
        {{ diary.is_liked ? '❤️ 已点赞' : '🤍 点赞' }} ({{ diary.like_count }})
      </button>
    </div>

    <div>
      <h4>评论</h4>
      <div class="mb-3">
        <div class="input-group">
          <input v-model="newComment" class="form-control" placeholder="写评论..." @keyup.enter="addComment" />
          <button class="btn btn-primary" @click="addComment">发送</button>
        </div>
      </div>

      <div v-for="comment in comments" :key="comment.id" class="card mb-2">
        <div class="card-body py-2">
          <strong>{{ comment.user?.nickname }}</strong>
          <small class="text-muted ms-2">{{ formatDate(comment.created_at) }}</small>
          <p class="mb-0 mt-1">{{ comment.content }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import api from '../api'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const diary = ref(null)
const comments = ref([])
const newComment = ref('')

const isOwner = computed(() => diary.value && diary.value.user_id === authStore.user?.id)

const emotionMap = { happy: '😊', sad: '😢', angry: '😠', miss: '🥰', calm: '😌', excited: '🤩' }
function emotionEmoji(e) { return emotionMap[e] || '📝' }
function visibilityBadge(v) { return { private: 'bg-secondary', partner: 'bg-info', shared: 'bg-success' }[v] || 'bg-secondary' }
function visibilityLabel(v) { const map = { private: '仅自己', partner: '仅对方', shared: '共同可见' }; return map[v] || v }
function formatDate(d) { return new Date(d).toLocaleString() }

async function loadDiary() {
  const res = await api.get(`/api/diaries/${route.params.id}`)
  diary.value = res.data
}

async function loadComments() {
  const res = await api.get(`/api/diaries/${route.params.id}/comments`)
  comments.value = res.data
}

async function handleLike() {
  await api.post(`/api/diaries/${route.params.id}/like`)
  await loadDiary()
}

async function addComment() {
  if (!newComment.value.trim()) return
  await api.post(`/api/diaries/${route.params.id}/comments`, { content: newComment.value })
  newComment.value = ''
  await loadComments()
  await loadDiary()
}

async function handleDelete() {
    if (!confirm('确定要删除这篇日记吗？')) return
  await api.delete(`/api/diaries/${route.params.id}`)
  router.push('/')
}

onMounted(() => {
  loadDiary()
  loadComments()
})
</script>
