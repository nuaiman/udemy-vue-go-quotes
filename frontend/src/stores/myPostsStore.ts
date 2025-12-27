import axiosInstance from '@/plugins/axios'
import type { CreatePostPayload, Post, UpdatePostPayload } from '@/types/postTypes'
import { push } from 'notivue'
import { defineStore } from 'pinia'
import { ref } from 'vue'
import { useGlobalLoader } from 'vue-global-loader'
import { useRouter } from 'vue-router'

export const useMyPostsStore = defineStore('myPostsStore', () => {
  const { displayLoader, destroyLoader } = useGlobalLoader()
  const router = useRouter()

  const posts = ref<Post[]>([])

  const paginatedPosts = ref<Post[]>([])
  const page = ref(1)
  const limit = ref(10)
  const total = ref(0)
  const hasNextPage = ref(false)
  const hasPrevPage = ref(false)

  const fetchPosts = async (p = 1) => {
    const { data } = await axiosInstance.get('/posts/get', {
      params: { page: p, limit: limit.value },
    })

    if (data.success) {
      paginatedPosts.value = data.data.posts
      page.value = data.data.page
      limit.value = data.data.limit
      total.value = data.data.total
      hasNextPage.value = data.data.hasNextPage
      hasPrevPage.value = data.data.hasPrevPage
    } else {
      push.error('Fetch Error')
    }
  }

  const createPost = async (payload: CreatePostPayload) => {
    displayLoader()

    try {
      const { data } = await axiosInstance.post('/posts/create', payload)
      if (data.success) {
        push.success(data.message)

        const newPost: Post = data.data
        posts.value.unshift(newPost)

        if (page.value === 1) {
          paginatedPosts.value.unshift(newPost)
          if (paginatedPosts.value.length > limit.value) {
            paginatedPosts.value.pop()
          }
        }
        total.value += 1
        router.push('/dashboard')
      } else {
        push.error('Failed to Create Post')
      }
    } catch (error) {
      push.error(`Failed to Create Post: ${error}`)
    } finally {
      destroyLoader()
    }
  }

  const fetchMyPosts = async () => {
    displayLoader()

    try {
      const { data } = await axiosInstance.get('/posts/my-posts')
      if (data.success) {
        posts.value = data.data
        push.success('Fetched my posts')
      } else {
        push.error('Failed to fetch my posts')
      }
    } catch (error) {
      push.error(`Failed to fetch my posts: ${error}`)
    } finally {
      destroyLoader()
    }
  }

  const updatePost = async (payload: UpdatePostPayload, postId: number) => {
    try {
      const { data } = await axiosInstance.put(`/posts/${postId}`, payload)
      if (data.success) {
        push.success('Updated')
        const updatedPost = data.data

        const index = posts.value.findIndex((p) => p.id === postId)
        if (index !== -1) {
          ;(posts.value[index] as Post).title = updatedPost.title
          ;(posts.value[index] as Post).body = updatedPost.body
        }

        const paginatedIndex = paginatedPosts.value.findIndex((p) => p.id === postId)
        if (paginatedIndex !== -1) {
          ;(paginatedPosts.value[paginatedIndex] as Post).title = updatedPost.title
          ;(paginatedPosts.value[paginatedIndex] as Post).body = updatedPost.body
        }
      }
    } catch (error) {
      push.error(`error: ${error}`)
    }
  }

  const deletePost = async (postId: number) => {
    try {
      const { data } = await axiosInstance.delete(`/posts/${postId}`)
      if (data.success) {
        posts.value = posts.value.filter((p) => p.id !== postId)
        paginatedPosts.value = paginatedPosts.value.filter((p) => p.id !== postId)
        push.success('deleted')
      } else {
        push.error('Delete failed')
      }
    } catch (error) {
      push.error(`error: ${error}`)
    }
  }

  const toggleFavorite = async (postId: number) => {
    try {
      const { data } = await axiosInstance.post(`/posts/${postId}/toggle-favorite`)
      if (data.success) {
        push.success('toggled')
        const updatedPost = data.data

        const index = posts.value.findIndex((p) => p.id === postId)
        if (index !== -1) {
          ;(posts.value[index] as Post).favorites = [...updatedPost.favorites]
        }

        const paginatedIndex = paginatedPosts.value.findIndex((p) => p.id === postId)
        if (paginatedIndex !== -1) {
          ;(paginatedPosts.value[paginatedIndex] as Post).favorites = [...updatedPost.favorites]
        }
      } else {
        push.error('toggle failed')
      }
    } catch (error) {
      push.error(`toggle failed: ${error}`)
    }
  }

  return {
    posts,
    createPost,
    fetchMyPosts,
    updatePost,
    deletePost,
    toggleFavorite,
    fetchPosts,
    paginatedPosts,
    page,
    limit,
    total,
    hasPrevPage,
    hasNextPage,
  }
})
