<template>
  <nav class="w-full bg-white shadow">
    <div class="max-w-6xl mx-auto flex justify-between items-center px-6 py-3">
      <RouterLink to="/" class="text-gray-700 font-medium text-2xl">Quotz</RouterLink>

      <div class="flex space-x-3">
        <RouterLink
          v-if="!isAuthenticated"
          to="/login"
          class="px-4 py-2 rounded-lg bg-gray-100 text-gray-700 font-medium hover:bg-gray-200"
        >
          Join
        </RouterLink>

        <RouterLink
          v-if="isAuthenticated"
          to="/dashboard"
          class="px-4 py-2 rounded-lg bg-gray-100 text-gray-700 font-medium hover:bg-gray-200"
        >
          Dashboard
        </RouterLink>
      </div>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { useAuthStore } from '@/stores/authStore'
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

const authStore = useAuthStore()
const isAuthenticated = computed(() => authStore.isAuthenticated)
</script>
