import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import type { AdminIdentity } from '@yunshu/shared'
import { adminApi, configureApi } from '@/api'

const TOKEN_KEY = 'yunshu.admin.token'
const REFRESH_KEY = 'yunshu.admin.refreshToken'

export interface AdminLoginResult {
  accessToken: string
  refreshToken: string
  expiresIn: number
  admin: AdminIdentity
  permissions: string[]
}

interface AdminMeResult {
  admin: AdminIdentity
  permissions: string[]
}

export const useAuthStore = defineStore('admin-auth', () => {
  const token = ref<string>(localStorage.getItem(TOKEN_KEY) ?? '')
  const refreshToken = ref<string>(localStorage.getItem(REFRESH_KEY) ?? '')
  const admin = ref<AdminIdentity | null>(null)
  const permissions = ref<string[]>([])
  const isSuper = ref(false)
  const loading = ref(false)

  const isLoggedIn = computed(() => token.value.length > 0)

  function setSession(result: AdminLoginResult): void {
    token.value = result.accessToken
    refreshToken.value = result.refreshToken
    admin.value = result.admin
    permissions.value = result.permissions ?? []
    isSuper.value = result.admin?.isSuper ?? false
    localStorage.setItem(TOKEN_KEY, result.accessToken)
    localStorage.setItem(REFRESH_KEY, result.refreshToken)
  }

  function logout(): void {
    token.value = ''
    refreshToken.value = ''
    admin.value = null
    permissions.value = []
    isSuper.value = false
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(REFRESH_KEY)
  }

  function hasPermission(code: string | string[]): boolean {
    if (isSuper.value) return true
    const codes = Array.isArray(code) ? code : [code]
    return codes.some((c) => permissions.value.includes(c))
  }

  configureApi({
    getToken: () => token.value || null,
    onUnauthorized: () => {
      logout()
      if (!window.location.pathname.endsWith('/login')) {
        window.location.assign('/login')
      }
    }
  })

  async function login(payload: { username: string; password: string }): Promise<void> {
    loading.value = true
    try {
      const result = await adminApi.post<AdminLoginResult>('/auth/login', payload)
      setSession(result)
    } finally {
      loading.value = false
    }
  }

  async function fetchMe(): Promise<void> {
    if (!token.value) return
    const result = await adminApi.get<AdminMeResult>('/auth/me')
    admin.value = result.admin
    permissions.value = result.permissions ?? []
    isSuper.value = result.admin?.isSuper ?? false
  }

  return {
    token,
    refreshToken,
    admin,
    permissions,
    isSuper,
    loading,
    isLoggedIn,
    login,
    fetchMe,
    logout,
    hasPermission
  }
})
