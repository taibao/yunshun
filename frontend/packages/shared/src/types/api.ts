/** 统一响应结构，字段定义见 docs/design/04.API接口设计.md 1.2。 */
export interface ApiEnvelope<T> {
  code: number
  message: string
  data: T
  errors?: FieldError[]
  traceId: string
}

export interface FieldError {
  field: string
  message: string
}

/** 统一分页结构，页码从 1 开始。 */
export interface PageResult<T> {
  items: T[]
  page: number
  pageSize: number
  total: number
}

export interface PageQuery {
  page?: number
  pageSize?: number
  sortBy?: string
  order?: 'asc' | 'desc'
}

/** 学员登录成功返回，字段与 04 文档 4.1 一致。 */
export interface StudentLoginResult {
  accessToken: string
  refreshToken: string
  expiresIn: number
  student: StudentIdentity
}

export interface AdminIdentity {
  id: string
  username: string
  roleId: string
  roleName: string
  isSuper: boolean
}

export interface StudentIdentity {
  id: string
  phone: string
  nickname: string
  avatarUrl: string | null
}
