import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi } from '@/api'
import type { UserInfo, LoginForm } from '@/types'

export const useAuthStore = defineStore('auth', () => {
  const userInfo = ref<UserInfo | null>(
    (() => {
      try {
        const raw = localStorage.getItem('user_info')
        return raw ? JSON.parse(raw) : null
      } catch {
        return null
      }
    })()
  )

  const isLoggedIn = computed(() => !!localStorage.getItem('access_token'))
  const menuPermissions = computed(() => userInfo.value?.role?.menu_permissions ?? [])

  function hasMenu(name: string) {
    return menuPermissions.value.includes(name)
  }

  async function login(form: LoginForm) {
    const res = await authApi.login(form)
    localStorage.setItem('access_token', res.tokens.access_token)
    localStorage.setItem('refresh_token', res.tokens.refresh_token)
    localStorage.setItem('user_info', JSON.stringify(res.user))
    userInfo.value = res.user
  }

  async function logout() {
    try {
      await authApi.logout()
    } catch {}
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
    localStorage.removeItem('user_info')
    userInfo.value = null
  }

  return { userInfo, isLoggedIn, menuPermissions, hasMenu, login, logout }
})
