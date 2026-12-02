export interface AdminUser {
  id: string
  username: string
  phone: string | null
  email: string | null
  department: string | null
  roleId: string
  roleName: string
  status: 'active' | 'disabled'
  lastLoginAt: string | null
  createdAt: string
}

export interface AdminUserPayload {
  username: string
  phone: string
  email?: string | null
  department?: string | null
  roleId: string
  password?: string
  status?: 'active' | 'disabled'
}

export interface BatchResult {
  successCount: number
  failedItems: Array<{ id: string; reason: string }>
}

export interface Role {
  id: string
  name: string
  code: string
  description: string | null
  isSuper: boolean
  isBuiltin: boolean
  userCount: number
  permissionIds: string[]
  permissionTags: string[]
}

export interface RoleOption {
  id: string
  name: string
  code: string
}

export interface PermissionItem {
  id: string
  code: string
  name: string
  sort: number
}

export interface PermissionGroup {
  groupKey: string
  groupName: string
  items: PermissionItem[]
}

export interface OperationLogItem {
  id: string
  adminUserId: string | null
  operatorName: string
  module: string | null
  action: string
  target: string | null
  ip: string | null
  createdAt: string
  detail?: unknown
  userAgent?: string | null
}

export interface BasicSettings {
  platformName: string
  platformDescription: string
  logoUrl: string
  defaultAvatarUrl: string
}

export interface AISettings {
  provider: string
  model: string
  baseUrl: string | null
  apiKeyMasked: string | null
  hasApiKey: boolean
  maxTokens: number | null
  temperature: number | null
  enabled: boolean
}

export interface SystemSettings {
  basic: BasicSettings
  ai: AISettings
  security: Record<string, unknown>
}

export interface AITestResult {
  success: boolean
  latencyMs: number
  message: string
}
