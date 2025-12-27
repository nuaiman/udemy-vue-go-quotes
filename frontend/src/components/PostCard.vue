<template>
  <div
    class="bg-white relative w-full sm:w-64 rounded-2xl border border-gray-200 p-6 flex flex-col justify-between h-72"
  >
    <!-- Actions -->
    <div class="left-5 top-5 right-5 flex items-center gap-2 justify-between">
      <!-- Owner Only -->
      <div v-if="props.post.user_id === userId" class="flex space-x-4">
        <button class="text-gray-400 hover:text-gray-600" @click="deletePost">🗑️</button>
        <button class="text-gray-400 hover:text-gray-600" @click="toggleEdit">✏️</button>
      </div>

      <!-- Likes -->
      <div class="left-5 top-5 right-5 flex flex-col items-center gap-1">
        <button
          class="focus:outline-none tracking-transform active:scale-125"
          @click="toggleFavorite"
        >
          <span v-if="isFavorited">❤️</span>
          <span v-else>🖤</span>
        </button>
        <span class="text-gray-500 text-xs font-medium">{{ props.post.favorites.length }}</span>
      </div>
    </div>

    <!-- Post Content -->
    <div class="flex flex-col items-center justify-center flex-1 text-center px-2">
      <div v-if="!isEditing">
        <p class="text-md italic text-gray-700 mb-2">{{ props.post.body }}</p>
        <p class="font-semibold text-gray-900 mb-1 text-sm">{{ props.post.title }}</p>
      </div>

      <div v-else class="flex flex-col gap-2 w-full">
        <input
          type="text"
          placeholder="title"
          v-model="editTitle"
          class="border border-gray-300 rounded-md px-2 py-1 text-sm"
        />

        <textarea
          v-model="editBody"
          rows="3"
          placeholder="body"
          class="border border-gray-300 rounded-md px-2 py-1 text-sm resize-none"
        ></textarea>

        <button
          @click="saveEdit"
          class="bg-gray-600 hover:bg-gray-400 text-white rounded-md px-3 py-1 mt-1 text-sm"
        >
          Save
        </button>
      </div>
    </div>

    <!-- Date -->
    <div class="text-center">
      <p class="text-sm text-gray-400">{{ props.post.created_at }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '@/stores/authStore'
import type { Post } from '@/types/postTypes'
import { computed, ref } from 'vue'
import { useMyPostsStore } from '@/stores/myPostsStore'

const authStore = useAuthStore()
const myPostsStore = useMyPostsStore()

const props = defineProps<{
  post: Post
}>()

const userId = authStore.user?.id

const isEditing = ref(false)
const editTitle = ref(props.post.title)
const editBody = ref(props.post.body)

const toggleEdit = () => {
  isEditing.value = !isEditing.value
  editTitle.value = props.post.title
  editBody.value = props.post.body
}

const saveEdit = async () => {
  const updated = { title: editTitle.value, body: editBody.value }
  await myPostsStore.updatePost(updated, props.post.id)
  isEditing.value = false
}

const deletePost = async () => {
  const confirmed = window.confirm('Are you sure?')
  if (!confirmed) return
  await myPostsStore.deletePost(props.post.id)
}

const toggleFavorite = async () => {
  await myPostsStore.toggleFavorite(props.post.id)
}

const isFavorited = computed(() => {
  return props.post.favorites.includes(userId as number)
})
</script>
