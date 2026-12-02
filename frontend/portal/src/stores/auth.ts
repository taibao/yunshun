import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import type { StudentIdentity, StudentLoginResult } from '@yunshu/shared'
import { configureApi, portalApi } from '@/api'

const TOKEN_KEY = 'yunshu.portal.token'
const REFRESH_KEY = 'yunshu.portal.refreshToken'

export const useAuthStore = defineStore('portal-auth', () => {
  const token = ref<string>(localStorage.getItem(TOKEN_KEY) ?? '')
  const refreshToken = ref<string>(localStorage.getItem(REFRESH_KEY) ?? '')
  const user = ref<StudentIdentity | null>(null)
  const loading = ref(false)

  const isLoggedIn = computed(() => token.value.length > 0)

  function setTokens(accessToken: string, refresh?: string): void {
    token.value = accessToken
    localStorage.setItem(TOKEN_KEY, accessToken)
    if (refresh !== undefined) {
      refreshToken.value = refresh
      localStorage.setItem(REFRESH_KEY, refresh)
    }
  }

  function logout(): void {
    token.value = ''
    refreshToken.value = ''
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(REFRESH_KEY)
  }

  configureApi({ getToken: () => token.value || null, onUnauthorized: logout })

  async function login(payload: { phone: string; password: string }): Promise<void> {
    loading.value = true
    try {
      const result = await portalApi.post<StudentLoginResult>('/auth/login', payload)
      setTokens(result.accessToken, result.refreshToken)
      user.value = result.student
    } finally {
      loading.value = false
    }
  }

  async function fetchMe(): Promise<void> {
    if (!token.value) return
    user.value = await portalApi.get<StudentIdentity>('/auth/me')
  }

  return { token, refreshToken, user, loading, isLoggedIn, login, fetchMe, logout, setTokens }
})
