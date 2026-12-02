import type { PageResult } from '@yunshu/shared'
import { adminApi } from './index'
import type { AdminUser, AdminUserPayload, BatchResult, OperationLogItem } from '@/types/account'

export interface UserQuery {
  keyword?: string
  roleId?: string
  status?: string
  page?: number
  pageSize?: number
}

export function listUsers(params: UserQuery): Promise<PageResult<AdminUser>> {
  return adminApi.get<PageResult<AdminUser>>('/users', params)
}

export function getUser(id: string): Promise<AdminUser> {
  return adminApi.get<AdminUser>(`/users/${id}`)
}

export function createUser(payload: AdminUserPayload): Promise<AdminUser> {
  return adminApi.post<AdminUser>('/users', payload)
}

export function updateUser(id: string, payload: AdminUserPayload): Promise<AdminUser> {
  return adminApi.put<AdminUser>(`/users/${id}`, payload)
}

export function updateUserStatus(id: string, status: 'active' | 'disabled'): Promise<AdminUser> {
  return adminApi.patch<AdminUser>(`/users/${id}/status`, { status })
}

export function resetUserPassword(id: string): Promise<{ reset: boolean }> {
  return adminApi.post<{ reset: boolean }>(`/users/${id}/reset-password`)
}

export function batchUsers(ids: string[], action: 'enable' | 'disable' | 'delete'): Promise<BatchResult> {
  return adminApi.post<BatchResult>('/users/batch', { ids, action })
}

export function getUserLogs(id: string, limit = 10): Promise<{ items: OperationLogItem[] }> {
  return adminApi.get<{ items: OperationLogItem[] }>(`/users/${id}/logs`, { limit })
}
