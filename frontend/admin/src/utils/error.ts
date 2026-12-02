import { ApiError } from '@yunshu/shared'

/** 把接口异常转换为可直接展示的提示。 */
export function messageOf(error: unknown, fallback = '操作失败，请稍后重试'): string {
  if (error instanceof ApiError) return error.message
  if (error instanceof Error && error.message) return error.message
  return fallback
}
