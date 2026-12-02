import { ApiClient } from '@yunshu/shared'

let tokenGetter: () => string | null = () => localStorage.getItem('yunshu.admin.token')
let unauthorizedHandler: () => void = () => undefined

export function configureApi(options: {
  getToken?: () => string | null
  onUnauthorized?: () => void
}): void {
  if (options.getToken) tokenGetter = options.getToken
  if (options.onUnauthorized) unauthorizedHandler = options.onUnauthorized
}

export const adminApi = new ApiClient({
  baseURL: import.meta.env.VITE_API_BASE ?? '/api/admin',
  getToken: () => tokenGetter(),
  onUnauthorized: () => unauthorizedHandler()
})
