<template>
  <div>
    <div class="d-flex justify-content-between align-items-center mb-4">
      <h2>纪念日</h2>
      <button class="btn btn-primary" @click="showForm = true">添加纪念日</button>
    </div>

    <div v-if="showForm" class="card mb-4">
      <div class="card-body">
        <form @submit.prevent="saveAnniversary">
          <div class="row g-2">
            <div class="col-md-4">
              <input v-model="form.name" class="form-control" placeholder="名称" required />
            </div>
            <div class="col-md-3">
              <input v-model="form.date" type="date" class="form-control" required />
            </div>
            <div class="col-md-2">
              <select v-model="form.type" class="form-select">
                <option value="yearly">每年</option>
                <option value="once">一次</option>
              </select>
            </div>
            <div class="col-md-3">
              <button type="submit" class="btn btn-success me-1">保存</button>
              <button type="button" class="btn btn-secondary" @click="showForm = false">取消</button>
            </div>
          </div>
        </form>
      </div>
    </div>

    <div v-if="upcoming.length > 0" class="alert alert-info mb-4">
      <strong>即将到来：</strong>{{ upcoming[0].name }} 还有 {{ upcoming[0].days_until }} 天！
    </div>

    <div class="row g-3">
      <div v-for="a in anniversaries" :key="a.id" class="col-md-4">
        <div class="card h-100">
          <div class="card-body">
            <div class="d-flex justify-content-between align-items-center">
              <h5 class="card-title">{{ a.name }}</h5>
              <span class="badge" :class="a.type === 'yearly' ? 'bg-primary' : 'bg-secondary'">{{ a.type === 'yearly' ? '每年' : '一次' }}</span>
            </div>
            <p class="text-muted mb-1">{{ formatDate(a.date) }}</p>
            <p class="fs-4 mb-2">{{ a.days_until === 0 ? '🎉 就是今天！' : `还有 ${a.days_until} 天` }}</p>
            <button class="btn btn-sm btn-outline-danger" @click="deleteAnniversary(a.id)">删除</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import api from '../api'

const anniversaries = ref([])
const showForm = ref(false)
const form = ref({ name: '', date: new Date().toISOString().split('T')[0], type: 'yearly' })

const upcoming = computed(() => {
  return anniversaries.value.filter((a) => a.days_until > 0).sort((a, b) => a.days_until - b.days_until)
})

function formatDate(d) {
  return new Date(d).toLocaleDateString()
}

async function loadAnniversaries() {
  const res = await api.get('/api/anniversaries')
  anniversaries.value = res.data
}

async function saveAnniversary() {
  await api.post('/api/anniversaries', form.value)
  form.value = { name: '', date: new Date().toISOString().split('T')[0], type: 'yearly' }
  showForm.value = false
  await loadAnniversaries()
}

async function deleteAnniversary(id) {
    if (!confirm('确定要删除这个纪念日吗？')) return
  await api.delete(`/api/anniversaries/${id}`)
  await loadAnniversaries()
}

onMounted(loadAnniversaries)
</script>
