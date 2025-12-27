import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '@/views/HomeView.vue'
import LoginView from '@/views/LoginView.vue'
import SignupView from '@/views/SignupView.vue'
import DashboardView from '@/views/DashboardView.vue'
import CreatePost from '@/views/CreatePost.vue'

import { useAuthStore } from '@/stores/authStore'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
    },
    {
      path: '/login',
      name: 'login',
      component: LoginView,
    },
    {
      path: '/signup',
      name: 'signup',
      component: SignupView,
    },
    {
      path: '/dashboard',
      name: 'dashboard',
      component: DashboardView,
      meta: { requireAuth: true },
    },
    {
      path: '/create',
      name: 'create',
      component: CreatePost,
    },
  ],
})

router.beforeEach(async (to) => {
  if (!to.meta.requireAuth) return true

  const authStore = useAuthStore()
  if (authStore.isAuthenticated) return true

  const ok = await authStore.refreshSession()
  if (ok) return true

  return { name: 'login' }
})

export default router
