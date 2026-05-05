<template>
  <div id="app" :style="appStyle">
    <Navbar v-if="authStore.isAuthenticated()" />
    <main class="container mt-4">
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useAuthStore } from './stores/auth'
import Navbar from './components/Navbar.vue'

const authStore = useAuthStore()

const appStyle = computed(() => {
  const bg = authStore.user?.background_url
  const color = authStore.user?.background_color
  if (bg) {
    return {
      backgroundImage: `url(${bg})`,
      backgroundSize: 'cover',
      backgroundPosition: 'center',
      minHeight: '100vh',
    }
  }
  if (color) {
    return { backgroundColor: color, minHeight: '100vh' }
  }
  return { minHeight: '100vh' }
})
</script>

<style>
body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}
#app {
  transition: background 0.3s ease;
}
</style>
