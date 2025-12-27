import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { useRouter } from 'vue-router'
import { useGlobalLoader } from 'vue-global-loader'
import { push } from 'notivue'
import type { User, SignupAndLoginPayload, Auth } from '@/types/authTypes'
import axiosInstance from '@/plugins/axios'

export const useAuthStore = defineStore('authStore', () => {
  const router = useRouter()
  const { displayLoader, destroyLoader } = useGlobalLoader()

  // States
  const user = ref<User | null>(null)
  const accessToken = ref<string | null>(localStorage.getItem('access_token') || '')
  const refreshToken = ref<string | null>(localStorage.getItem('refresh_token') || '')

  const isAuthenticated = computed(() => !!accessToken.value && !!refreshToken.value)

  // Healpers
  const saveToken = (access: string, refresh: string) => {
    accessToken.value = access
    refreshToken.value = refresh
    localStorage.setItem('access_token', access)
    localStorage.setItem('refresh_token', refresh)
  }

  const loadToken = () => {
    accessToken.value = localStorage.getItem('access_token')
    refreshToken.value = localStorage.getItem('refresh_token')
  }

  const clearTokensAndAuth = () => {
    user.value = null
    accessToken.value = ''
    refreshToken.value = ''
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
  }

  // Signup
  const signup = async (payload: SignupAndLoginPayload): Promise<User | null> => {
    displayLoader()

    try {
      const { data } = await axiosInstance.post('/auth/signup', payload)

      if (data.success) {
        push.success(data.message)
        router.push('/login')
        return data.data
      } else {
        push.error('Signup failed')
        return null
      }
    } catch (error) {
      push.error(`Signup failed: ${error}`)
      return null
    } finally {
      destroyLoader()
    }
  }

  // Login
  const login = async (payload: SignupAndLoginPayload): Promise<Auth | null> => {
    displayLoader()

    try {
      const { data } = await axiosInstance.post('/auth/login', payload)

      if (data.success) {
        push.success(data.message)
        router.push('/')
        const auth: Auth = data.data
        user.value = data.data.user
        accessToken.value = data.data.access_token
        refreshToken.value = data.data.refresh_token
        saveToken(auth.access_token, auth.refresh_token)
        return auth
      } else {
        push.error('Login failed')
        clearTokensAndAuth()
        return null
      }
    } catch (error) {
      push.error(`Login failed: ${error}`)
      return null
    } finally {
      destroyLoader()
    }
  }

  // Refresh-Session
  const refreshSession = async (): Promise<boolean> => {
    try {
      loadToken()

      if (!refreshToken.value) {
        clearTokensAndAuth()
        return false
      }

      const { data } = await axiosInstance.post('/auth/refresh-session', {
        refresh_token: refreshToken.value,
      })

      if (!data.success) {
        clearTokensAndAuth()
        return false
      }

      saveToken(data.data.access_token, data.data.refresh_token)

      user.value = data.data.user
      accessToken.value = data.data.access_token
      refreshToken.value = data.data.refresh_token

      console.log(data.data.user)
      console.log(data.data.access_token)
      console.log(data.data.refresh_token)

      return true
    } catch (error) {
      console.error(error)
      clearTokensAndAuth()
      return false
    }
  }

  // Logout
  const logout = async () => {
    displayLoader()
    try {
      await axiosInstance.post('/auth/logout')
    } finally {
      clearTokensAndAuth()
      push.info('Logged out')
      router.push('/')
      destroyLoader()
    }
  }

  return {
    user,
    accessToken,
    refreshToken,
    isAuthenticated,
    saveToken,
    loadToken,
    clearTokensAndAuth,
    signup,
    login,
    refreshSession,
    logout,
  }
})
