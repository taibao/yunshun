import { ApiClient } from '@yunshu/shared'

/**
 * 学员前台 HTTP 客户端。
 * Token 与未授权回调由 auth store 按需注入，避免此处依赖 store。
 */
let tokenGetter: () => string | null = () => localStorage.getItem('yunshu.portal.token')
let unauthorizedHandler: () => void = () => undefined

export function configureApi(options: {
  getToken?: () => string | null
  onUnauthorized?: () => void
}): void {
  if (options.getToken) tokenGetter = options.getToken
  if (options.onUnauthorized) unauthorizedHandler = options.onUnauthorized
}

export const portalApi = new ApiClient({
  baseURL: import.meta.env.VITE_API_BASE ?? '/api/portal',
  getToken: () => tokenGetter(),
  onUnauthorized: () => unauthorizedHandler()
})
