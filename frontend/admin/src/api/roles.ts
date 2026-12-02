import type { PageResult } from '@yunshu/shared'
import { adminApi } from './index'
import type { PermissionGroup, Role, RoleOption } from '@/types/account'

export function listRoles(): Promise<PageResult<Role>> {
  return adminApi.get<PageResult<Role>>('/roles')
}

export function getRole(id: string): Promise<Role> {
  return adminApi.get<Role>(`/roles/${id}`)
}

export function createRole(payload: { name: string; code: string; description?: string | null }): Promise<Role> {
  return adminApi.post<Role>('/roles', payload)
}

export function updateRole(id: string, payload: { name: string; description?: string | null }): Promise<Role> {
  return adminApi.put<Role>(`/roles/${id}`, payload)
}

export function setRolePermissions(id: string, permissionIds: string[]): Promise<Role> {
  return adminApi.put<Role>(`/roles/${id}/permissions`, { permissionIds })
}

export function deleteRole(id: string): Promise<{ deleted: boolean }> {
  return adminApi.delete<{ deleted: boolean }>(`/roles/${id}`)
}

export function getPermissionTree(): Promise<{ groups: PermissionGroup[] }> {
  return adminApi.get<{ groups: PermissionGroup[] }>('/permissions')
}

export function getRoleOptions(): Promise<{ items: RoleOption[] }> {
  return adminApi.get<{ items: RoleOption[] }>('/roles/options')
}
