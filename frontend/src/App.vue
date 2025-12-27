<template>
  <div class="min-h-screen flex flex-col w-full">
    <!-- Notivue -->
    <Notivue v-slot="item">
      <Notification :item="item" />
    </Notivue>

    <!-- Global Loader -->
    <GlobalLoader>
      <CircleSpinner />
    </GlobalLoader>

    <!-- Navbar -->
    <header class="w-full">
      <NavBar />
    </header>

    <!-- Hero Section -->
    <section class="w-full text-gray-900 bg-white">
      <div class="max-w-6xl mx-auto px-6 py-24 flex flex-col items-center text-center">
        <h1 class="text-4xl md:text-6xl font-bold mb-4">Find Your Daily Inspiration</h1>
        <p class="text-lg md:text-2xl text-gray-700">
          Discover and share quotes that motivate, inspire, and brighten your day.
        </p>
      </div>
    </section>

    <!-- Main Content -->
    <main class="w-full max-w-6xl mx-auto px-6 py-8">
      <RouterView />
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { Notivue, Notification } from 'notivue'
import GlobalLoader from 'vue-global-loader/GlobalLoader.vue'
import CircleSpinner from 'vue-global-loader/CircleSpinner.vue'
import { RouterView } from 'vue-router'
import { useAuthStore } from './stores/authStore'
import { useMyPostsStore } from './stores/myPostsStore'
import NavBar from '@/components/NavBar.vue'

onMounted(async () => {
  const myPostsStore = useMyPostsStore()

  await myPostsStore.fetchPosts()

  const authStore = useAuthStore()
  const refreshed = await authStore.refreshSession()

  if (refreshed && myPostsStore.posts.length < 1) {
    await myPostsStore.fetchMyPosts()
  }
})
</script>
