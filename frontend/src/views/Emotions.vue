<template>
  <div>
    <h2 class="mb-4">情绪日历</h2>

    <div class="row mb-4">
      <div class="col-md-6">
        <div class="card">
          <div class="card-header d-flex justify-content-between align-items-center">
            <button class="btn btn-sm btn-outline-primary" @click="prevMonth">&lt;</button>
            <h5 class="mb-0">{{ currentYear }}-{{ String(currentMonth).padStart(2, '0') }}</h5>
            <button class="btn btn-sm btn-outline-primary" @click="nextMonth">&gt;</button>
          </div>
          <div class="card-body">
            <div class="row text-center fw-bold mb-2">
              <div v-for="d in ['日', '一', '二', '三', '四', '五', '六']" :key="d" class="col">{{ d }}</div>
            </div>
            <div class="row text-center">
              <div v-for="i in firstDayOffset" :key="'empty-' + i" class="col p-1"></div>
              <div
                v-for="day in daysInMonth"
                :key="day"
                class="col p-1"
              >
                <div
                  class="emotion-day rounded p-2"
                  :class="emotionColor(emotionForDay(day))"
                  :title="emotionForDay(day)"
                >
                  {{ day }}
                  <div v-if="emotionForDay(day)" class="fs-5">{{ emotionEmoji(emotionForDay(day)) }}</div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="col-md-6">
        <div class="card">
          <div class="card-header">
            <h5 class="mb-0">情绪趋势（30 天）</h5>
          </div>
          <div class="card-body">
            <canvas ref="chartRef" height="200"></canvas>
          </div>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-header"><h5 class="mb-0">图例</h5></div>
      <div class="card-body">
        <div class="d-flex gap-3 flex-wrap">
          <span v-for="e in emotions" :key="e.value" class="d-flex align-items-center gap-1">
            <span class="emotion-badge-sm" :class="e.value"></span> {{ e.emoji }} {{ e.label }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { Chart, registerables } from 'chart.js'
import api from '../api'

Chart.register(...registerables)

const emotions = [
  { value: 'happy', emoji: '😊', label: '开心' },
  { value: 'sad', emoji: '😢', label: '难过' },
  { value: 'angry', emoji: '😠', label: '生气' },
  { value: 'miss', emoji: '🥰', label: '想念' },
  { value: 'calm', emoji: '😌', label: '平静' },
  { value: 'excited', emoji: '🤩', label: '兴奋' },
]

const emotionMap = { happy: '😊', sad: '😢', angry: '😠', miss: '🥰', calm: '😌', excited: '🤩' }
function emotionEmoji(e) { return emotionMap[e] || '' }

const now = new Date()
const currentYear = ref(now.getFullYear())
const currentMonth = ref(now.getMonth() + 1)
const calendarData = ref({ days: [] })
const trendData = ref([])
const chartRef = ref(null)
let chart = null

const daysInMonth = computed(() => new Date(currentYear.value, currentMonth.value, 0).getDate())
const firstDayOffset = computed(() => new Date(currentYear.value, currentMonth.value - 1, 1).getDay())

function emotionForDay(day) {
  const dateStr = `${currentYear.value}-${String(currentMonth.value).padStart(2, '0')}-${String(day).padStart(2, '0')}`
  const entry = calendarData.value.days.find((d) => d.date === dateStr)
  return entry ? entry.emotion : null
}

function emotionColor(emotion) {
  const colors = { happy: 'bg-success', sad: 'bg-primary', angry: 'bg-danger', miss: 'bg-warning', calm: 'bg-info', excited: 'bg-secondary' }
  return colors[emotion] || 'bg-light'
}

async function loadCalendar() {
  const res = await api.get('/api/emotions/calendar', {
    params: { year: currentYear.value, month: String(currentMonth.value).padStart(2, '0') },
  })
  calendarData.value = res.data
}

async function loadTrend() {
  const res = await api.get('/api/emotions/trend')
  trendData.value = res.data
  renderChart()
}

function renderChart() {
  if (chart) chart.destroy()
  if (!chartRef.value || trendData.value.length === 0) return

  const sorted = [...trendData.value].sort((a, b) => a.date.localeCompare(b.date))
  chart = new Chart(chartRef.value, {
    type: 'line',
    data: {
      labels: sorted.map((d) => d.date),
      datasets: [{
        label: '情绪分数',
        data: sorted.map((d) => d.score),
        borderColor: 'rgb(75, 192, 192)',
        tension: 0.3,
        fill: true,
        backgroundColor: 'rgba(75, 192, 192, 0.1)',
      }],
    },
    options: {
      responsive: true,
      scales: { y: { min: 0, max: 5 } },
    },
  })
}

function prevMonth() {
  if (currentMonth.value === 1) {
    currentMonth.value = 12
    currentYear.value--
  } else {
    currentMonth.value--
  }
}

function nextMonth() {
  if (currentMonth.value === 12) {
    currentMonth.value = 1
    currentYear.value++
  } else {
    currentMonth.value++
  }
}

watch([currentYear, currentMonth], loadCalendar)

onMounted(() => {
  loadCalendar()
  loadTrend()
})
</script>

<style scoped>
.emotion-day {
  min-height: 60px;
  cursor: default;
}
.emotion-badge-sm {
  width: 16px;
  height: 16px;
  border-radius: 4px;
  display: inline-block;
}
</style>
