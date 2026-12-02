/**
 * 后台权限码（9 组 33 项），与 docs/design/04.API接口设计.md 1.10 及数据库 seed 保持一致。
 */
export const PERMISSION_GROUPS = [
  {
    key: 'subject',
    name: '学科管理',
    perms: [
      { code: 'subject:view', label: '查看' },
      { code: 'subject:add', label: '新增' },
      { code: 'subject:edit', label: '编辑' },
      { code: 'subject:delete', label: '删除' }
    ]
  },
  {
    key: 'course',
    name: '课程库',
    perms: [
      { code: 'course:view', label: '查看' },
      { code: 'course:add', label: '新增' },
      { code: 'course:edit', label: '编辑' },
      { code: 'course:delete', label: '删除' }
    ]
  },
  {
    key: 'question',
    name: '题库管理',
    perms: [
      { code: 'question:view', label: '查看' },
      { code: 'question:add', label: '新增' },
      { code: 'question:edit', label: '编辑' },
      { code: 'question:delete', label: '删除' },
      { code: 'question:import', label: '导入' },
      { code: 'question:export', label: '导出' },
      { code: 'question:audit', label: '审核' }
    ]
  },
  {
    key: 'interviewbank',
    name: '面试题库',
    perms: [
      { code: 'interviewbank:view', label: '查看' },
      { code: 'interviewbank:edit', label: '编辑' },
      { code: 'interviewbank:delete', label: '删除' },
      { code: 'interviewbank:search_test', label: '检索测试' }
    ]
  },
  {
    key: 'route',
    name: '学习路线',
    perms: [
      { code: 'route:view', label: '查看' },
      { code: 'route:add', label: '新增' },
      { code: 'route:edit', label: '编辑' },
      { code: 'route:delete', label: '删除' }
    ]
  },
  {
    key: 'student',
    name: '学员管理',
    perms: [
      { code: 'student:view', label: '查看' },
      { code: 'student:edit', label: '编辑' },
      { code: 'student:delete', label: '删除' }
    ]
  },
  {
    key: 'user',
    name: '用户管理',
    perms: [
      { code: 'user:view', label: '查看' },
      { code: 'user:add', label: '新增' },
      { code: 'user:edit', label: '编辑' },
      { code: 'user:disable', label: '禁用' }
    ]
  },
  {
    key: 'system',
    name: '系统管理',
    perms: [
      { code: 'system:log_view', label: '日志查看' },
      { code: 'system:setting', label: '系统设置' }
    ]
  },
  {
    key: 'dashboard',
    name: '数据看板',
    perms: [{ code: 'dashboard:view', label: '查看' }]
  }
] as const

export type PermissionCode =
  (typeof PERMISSION_GROUPS)[number]['perms'][number]['code']

export const ALL_PERMISSION_CODES: PermissionCode[] = PERMISSION_GROUPS.flatMap((group) =>
  group.perms.map((perm) => perm.code)
) as PermissionCode[]

export const PERMISSION_LABELS: Record<string, string> = Object.fromEntries(
  PERMISSION_GROUPS.flatMap((group) =>
    group.perms.map((perm) => [perm.code, `${group.name}·${perm.label}`])
  )
)
