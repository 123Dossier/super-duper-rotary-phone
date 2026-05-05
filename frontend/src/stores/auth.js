import { defineStore } from 'pinia'
import { ref } from 'vue'
import api from '../api'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const user = ref(JSON.parse(localStorage.getItem('user') || 'null'))

  const isAuthenticated = () => !!token.value

  async function login(email, password) {
    const res = await api.post('/api/auth/login', { email, password })
    token.value = res.data.token
    user.value = res.data.user
    localStorage.setItem('token', res.data.token)
    localStorage.setItem('user', JSON.stringify(res.data.user))
    return res.data
  }

  async function register(email, password, nickname) {
    const res = await api.post('/api/auth/register', { email, password, nickname })
    return res.data
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  async function updateProfile(data) {
    const res = await api.put('/api/profile', data)
    user.value = res.data
    localStorage.setItem('user', JSON.stringify(res.data))
    return res.data
  }

  async function pair(inviteCode) {
    const res = await api.post('/api/profile/pair', { invite_code: inviteCode })
    user.value = res.data.user
    localStorage.setItem('user', JSON.stringify(res.data.user))
    return res.data
  }

  return { token, user, isAuthenticated, login, register, logout, updateProfile, pair }
})
