import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { api } from '@/api/client'
import type { User } from '@/types'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const accessToken = ref(localStorage.getItem('access_token') || '')
  const refreshToken = ref(localStorage.getItem('refresh_token') || '')

  const isAuthenticated = computed(() => !!accessToken.value)
  const isAdmin = computed(() =>
    user.value?.role === 'administrator' ||
    user.value?.role === 'operator' ||
    user.value?.role === 'viewer'
  )
  const canManageUsers = computed(() =>
    user.value?.role === 'administrator' || user.value?.role === 'operator'
  )

  function setTokens(access: string, refresh: string) {
    accessToken.value = access
    refreshToken.value = refresh
    localStorage.setItem('access_token', access)
    localStorage.setItem('refresh_token', refresh)
  }

  function clearAuth() {
    user.value = null
    accessToken.value = ''
    refreshToken.value = ''
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
  }

  async function login(email: string, password: string) {
    const res = await api.login(email, password)
    setTokens(res.tokens.access_token, res.tokens.refresh_token)
    user.value = res.user
    return res.user
  }

  async function loginWhatsApp(phone: string, code: string) {
    const res = await api.verifyWhatsAppOTP(phone, code)
    setTokens(res.tokens.access_token, res.tokens.refresh_token)
    user.value = res.user
    return res.user
  }

  async function requestEmailOTP(email: string) {
    return api.requestEmailOTP(email)
  }

  async function loginEmailOTP(email: string, code: string) {
    const res = await api.verifyEmailOTP(email, code)
    setTokens(res.tokens.access_token, res.tokens.refresh_token)
    user.value = res.user
    return res.user
  }

  async function loginEmailMagicLink(token: string) {
    const res = await api.verifyEmailMagicLink(token)
    setTokens(res.tokens.access_token, res.tokens.refresh_token)
    user.value = res.user
    return res.user
  }

  async function requestWhatsAppOTP(phone: string) {
    return api.requestWhatsAppOTP(phone)
  }

  async function register(email: string, password: string, displayName: string) {
    await api.register(email, password, displayName)
    return login(email, password)
  }

  async function logout() {
    const savedRefresh = refreshToken.value
    const savedAccess = accessToken.value
    clearAuth()
    if (!savedRefresh) return
    try {
      await api.logout(savedRefresh, savedAccess)
    } catch {
      // Local session is already cleared
    }
  }

  async function fetchProfile() {
    if (!accessToken.value) return null
    try {
      user.value = await api.getProfile()
      return user.value
    } catch {
      if (refreshToken.value) {
        try {
          const tokens = await api.refresh(refreshToken.value)
          setTokens(tokens.access_token, tokens.refresh_token)
          user.value = await api.getProfile()
          return user.value
        } catch {
          clearAuth()
        }
      }
      return null
    }
  }

  return {
    user,
    accessToken,
    isAuthenticated,
    isAdmin,
    canManageUsers,
    login,
    loginWhatsApp,
    loginEmailOTP,
    loginEmailMagicLink,
    requestEmailOTP,
    requestWhatsAppOTP,
    register,
    logout,
    fetchProfile,
    clearAuth,
  }
})
