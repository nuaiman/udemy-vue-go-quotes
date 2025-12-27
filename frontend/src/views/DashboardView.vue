<template>
  <div
    class="w-full max-w-6xl mb-8 mx-auto px-6 py-8 bg-white rounded-2xl shadow-md flex flex-col md:flex-row items-center justify-between gap-4"
  >
    <div class="text-center md:text-left">
      <h1 class="text-3xl md:text-4xl font-bold text-gray-800 mb-1">Dashboard</h1>
      <p class="text-gray-600 text-sm md:text-base">
        Welcome, <span class="font-medium text-gray-600">{{ authStore.user?.email }}</span>
      </p>
    </div>

    <div class="flex flex-col sm:flex-row gap-3 mt-4 md:mt-0">
      <Button
        @click="goToAdd"
        class="bg-gray-600 hover:bg-gray-500 text-white font-semibold px-6 py-2 rounded-lg shadow-md transition transform hover:scale-105"
      >
        Add Post
      </Button>

      <Button
        @click="onLogout"
        class="bg-gray-200 hover:bg-gray-300 text-gray-700 font-semibold px-6 py-2 rounded-lg shadow-md transition transform hover:scale-105"
      >
        Logout
      </Button>
    </div>
  </div>

  <div v-if="!myPostsStore.posts.length" class="text-gray-500">You have no Posts</div>
  <div v-else class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-6">
    <PostCard v-for="post in myPostsStore.posts" :key="post.id" :post="post"></PostCard>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '@/stores/authStore'
import { Button } from '@/components/ui/button'
import { useRouter } from 'vue-router'
import PostCard from '@/components/PostCard.vue'
import { useMyPostsStore } from '@/stores/myPostsStore'

const authStore = useAuthStore()
const router = useRouter()
const myPostsStore = useMyPostsStore()

const onLogout = async () => {
  await authStore.logout()
}

const goToAdd = async () => {
  router.push('/create')
}
</script>
