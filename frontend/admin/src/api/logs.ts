import type { PageResult } from '@yunshu/shared'
import { adminApi } from './index'
import type { OperationLogItem } from '@/types/account'

export interface LogQuery {
  keyword?: string
  module?: string
  action?: string
  startTime?: string
  endTime?: string
  page?: number
  pageSize?: number
}

export function listLogs(params: LogQuery): Promise<PageResult<OperationLogItem>> {
  return adminApi.get<PageResult<OperationLogItem>>('/logs', params)
}

export function getLog(id: string): Promise<OperationLogItem> {
  return adminApi.get<OperationLogItem>(`/logs/${id}`)
}

export function exportLogs(params: LogQuery): Promise<Blob> {
  return adminApi.download('/logs/export', params)
}

export function clearLogs(): Promise<{ deletedCount: number }> {
  return adminApi.post<{ deletedCount: number }>('/logs/clear', { confirm: true })
}
