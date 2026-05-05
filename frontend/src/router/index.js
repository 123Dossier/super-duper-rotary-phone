import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { guest: true },
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('../views/Register.vue'),
    meta: { guest: true },
  },
  {
    path: '/',
    name: 'Home',
    component: () => import('../views/Home.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/diary/new',
    name: 'DiaryNew',
    component: () => import('../views/DiaryEditor.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/diary/:id',
    name: 'DiaryDetail',
    component: () => import('../views/DiaryDetail.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/diary/:id/edit',
    name: 'DiaryEdit',
    component: () => import('../views/DiaryEditor.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/emotions',
    name: 'Emotions',
    component: () => import('../views/Emotions.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/timeline',
    name: 'Timeline',
    component: () => import('../views/Timeline.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/anniversaries',
    name: 'Anniversaries',
    component: () => import('../views/Anniversaries.vue'),
    meta: { requiresAuth: true },
  },
  {
    path: '/profile',
    name: 'Profile',
    component: () => import('../views/Profile.vue'),
    meta: { requiresAuth: true },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()
  const isAuthenticated = !!authStore.token

  if (to.meta.requiresAuth && !isAuthenticated) {
    next({ name: 'Login' })
  } else if (to.meta.guest && isAuthenticated) {
    next({ name: 'Home' })
  } else {
    next()
  }
})

export default router
