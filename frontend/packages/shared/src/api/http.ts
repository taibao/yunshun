import axios, {
  type AxiosInstance,
  type AxiosRequestConfig,
  type InternalAxiosRequestConfig
} from 'axios'
import type { ApiEnvelope, FieldError } from '../types/api'

export class ApiError extends Error {
  readonly code: number
  readonly status: number
  readonly fields: FieldError[]
  readonly traceId: string

  constructor(params: {
    message: string
    code: number
    status: number
    fields?: FieldError[]
    traceId?: string
  }) {
    super(params.message)
    this.name = 'ApiError'
    this.code = params.code
    this.status = params.status
    this.fields = params.fields ?? []
    this.traceId = params.traceId ?? ''
  }
}

export interface HttpClientOptions {
  baseURL?: string
  /** 读取当前认证域 Access Token；返回 null 表示未登录。 */
  getToken?: () => string | null
  /** 401/403 时的统一处理，例如跳转登录。 */
  onUnauthorized?: () => void
  timeoutMs?: number
}

/**
 * 统一 HTTP 客户端：
 * - 自动注入 Bearer Token；
 * - 解包统一响应，业务码非 0 抛 ApiError；
 * - 401/403 触发 onUnauthorized。
 */
export class ApiClient {
  private readonly http: AxiosInstance

  constructor(options: HttpClientOptions = {}) {
    this.http = axios.create({
      baseURL: options.baseURL ?? '/api',
      timeout: options.timeoutMs ?? 30_000
    })

    this.http.interceptors.request.use((config: InternalAxiosRequestConfig) => {
      const token = options.getToken?.()
      if (token) {
        config.headers.Authorization = `Bearer ${token}`
      }
      return config
    })

    this.http.interceptors.response.use(
      (response) => response,
      (error) => {
        const status: number = error.response?.status ?? 0
        if ((status === 401 || status === 403) && options.onUnauthorized) {
          options.onUnauthorized()
        }
        return Promise.reject(error)
      }
    )
  }

  async request<T>(config: AxiosRequestConfig): Promise<T> {
    try {
      const response = await this.http.request<ApiEnvelope<T>>(config)
      const body = response.data
      if (!body || typeof body.code !== 'number') {
        throw new ApiError({
          message: '响应格式不正确',
          code: -1,
          status: response.status
        })
      }
      if (body.code !== 0) {
        throw new ApiError({
          message: body.message,
          code: body.code,
          status: response.status,
          fields: body.errors,
          traceId: body.traceId
        })
      }
      return body.data
    } catch (error) {
      if (error instanceof ApiError) throw error
      if (axios.isAxiosError(error)) {
        const body = error.response?.data as ApiEnvelope<unknown> | undefined
        throw new ApiError({
          message: body?.message ?? error.message ?? '网络请求失败',
          code: body?.code ?? -1,
          status: error.response?.status ?? 0,
          fields: body?.errors,
          traceId: body?.traceId
        })
      }
      throw error
    }
  }

  get<T>(url: string, params?: object): Promise<T> {
    return this.request<T>({ method: 'GET', url, params })
  }

  post<T>(url: string, data?: unknown): Promise<T> {
    return this.request<T>({ method: 'POST', url, data })
  }

  put<T>(url: string, data?: unknown): Promise<T> {
    return this.request<T>({ method: 'PUT', url, data })
  }

  patch<T>(url: string, data?: unknown): Promise<T> {
    return this.request<T>({ method: 'PATCH', url, data })
  }

  delete<T>(url: string, data?: unknown): Promise<T> {
    return this.request<T>({ method: 'DELETE', url, data })
  }

  /** 文件上传（multipart/form-data）。 */
  upload<T>(url: string, formData: FormData): Promise<T> {
    return this.request<T>({ method: 'POST', url, data: formData })
  }

  /** 文件下载（导出 Excel 等）。 */
  async download(url: string, params?: object): Promise<Blob> {
    const response = await this.http.get(url, { params, responseType: 'blob' })
    return response.data as Blob
  }
}
