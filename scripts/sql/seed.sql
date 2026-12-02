-- =====================================================================
-- 云枢智学 · 初始化数据脚本（幂等，可重复执行）
-- 依赖：先执行 schema.sql
-- 内容：9 组 33 项权限、3 个内置角色、角色权限、基础系统设置、AI 配置占位
-- 说明：初始管理员账号不在本脚本硬编码密码，请用 scripts/init 生成 bcrypt 后插入。
-- =====================================================================

USE `yunshu`;
SET NAMES utf8mb4;

-- ---------------------------------------------------------------------
-- 1. 权限（9 组 33 项，与 prototype/admin/roles.html 一致）
-- ---------------------------------------------------------------------
INSERT IGNORE INTO `permission` (`id`, `code`, `group_key`, `group_name`, `name`, `sort`) VALUES
(1,  'subject:view',              'subject',        '学科管理',   '查看',     1),
(2,  'subject:add',               'subject',        '学科管理',   '新增',     2),
(3,  'subject:edit',              'subject',        '学科管理',   '编辑',     3),
(4,  'subject:delete',            'subject',        '学科管理',   '删除',     4),
(5,  'course:view',               'course',         '课程库',     '查看',     1),
(6,  'course:add',                'course',         '课程库',     '新增',     2),
(7,  'course:edit',               'course',         '课程库',     '编辑',     3),
(8,  'course:delete',             'course',         '课程库',     '删除',     4),
(9,  'question:view',             'question',       '题库管理',   '查看',     1),
(10, 'question:add',              'question',       '题库管理',   '新增',     2),
(11, 'question:edit',             'question',       '题库管理',   '编辑',     3),
(12, 'question:delete',           'question',       '题库管理',   '删除',     4),
(13, 'question:import',           'question',       '题库管理',   '导入',     5),
(14, 'question:export',           'question',       '题库管理',   '导出',     6),
(15, 'question:audit',            'question',       '题库管理',   '审核',     7),
(16, 'interviewbank:view',        'interviewbank',  '面试题库',   '查看',     1),
(17, 'interviewbank:edit',        'interviewbank',  '面试题库',   '编辑',     2),
(18, 'interviewbank:delete',      'interviewbank',  '面试题库',   '删除',     3),
(19, 'interviewbank:search_test', 'interviewbank',  '面试题库',   '检索测试', 4),
(20, 'route:view',                'route',          '学习路线',   '查看',     1),
(21, 'route:add',                 'route',          '学习路线',   '新增',     2),
(22, 'route:edit',                'route',          '学习路线',   '编辑',     3),
(23, 'route:delete',              'route',          '学习路线',   '删除',     4),
(24, 'student:view',              'student',        '学员管理',   '查看',     1),
(25, 'student:edit',              'student',        '学员管理',   '编辑',     2),
(26, 'student:delete',            'student',        '学员管理',   '删除',     3),
(27, 'user:view',                 'user',           '用户管理',   '查看',     1),
(28, 'user:add',                  'user',           '用户管理',   '新增',     2),
(29, 'user:edit',                 'user',           '用户管理',   '编辑',     3),
(30, 'user:disable',              'user',           '用户管理',   '禁用',     4),
(31, 'system:log_view',           'system',         '系统管理',   '日志查看', 1),
(32, 'system:setting',            'system',         '系统管理',   '系统设置', 2),
(33, 'dashboard:view',            'dashboard',      '数据看板',   '查看',     1);

-- ---------------------------------------------------------------------
-- 2. 内置角色（与 prototype/js/common.js 的 adminRoles 一致）
-- ---------------------------------------------------------------------
INSERT IGNORE INTO `admin_role` (`id`, `name`, `code`, `description`, `is_super`, `is_builtin`) VALUES
(1, '超级管理员', 'super_admin',       '拥有全部权限，含系统管理',                 1, 1),
(2, '内容审核',   'content_reviewer',  '只把关不生产：可查看全部内容并审核题目',   0, 1),
(3, '运营人员',   'operator',          '除系统管理、用户管理外的内容维护与学员管理', 0, 1);

-- ---------------------------------------------------------------------
-- 3. 角色权限
--    超级管理员由 is_super=1 直接放行，不写关联
-- ---------------------------------------------------------------------

-- 内容审核：查看 + 题目审核
INSERT IGNORE INTO `admin_role_permission` (`admin_role_id`, `permission_id`)
SELECT 2, `id` FROM `permission`
WHERE `code` IN (
  'subject:view', 'course:view', 'question:view', 'question:audit',
  'interviewbank:view', 'route:view', 'student:view',
  'system:log_view', 'dashboard:view'
);

-- 运营人员：除系统管理、用户管理外的内容维护 + 学员管理（无审核）
INSERT IGNORE INTO `admin_role_permission` (`admin_role_id`, `permission_id`)
SELECT 3, `id` FROM `permission`
WHERE `code` IN (
  'subject:view', 'subject:add', 'subject:edit', 'subject:delete',
  'course:view', 'course:add', 'course:edit', 'course:delete',
  'question:view', 'question:add', 'question:edit', 'question:delete',
  'question:import', 'question:export',
  'interviewbank:view', 'interviewbank:edit', 'interviewbank:delete', 'interviewbank:search_test',
  'route:view', 'route:add', 'route:edit', 'route:delete',
  'student:view', 'student:edit', 'student:delete',
  'dashboard:view'
);

-- ---------------------------------------------------------------------
-- 4. 基础系统设置
--    安全设置的具体字段尚未在原型中体现，此处仅预留分组，不编造配置项。
-- ---------------------------------------------------------------------
INSERT IGNORE INTO `system_setting`
  (`setting_key`, `setting_value`, `value_type`, `setting_group`, `description`)
VALUES
  ('platform_name',        '云枢智学', 'string', 'basic', '平台名称'),
  ('platform_description', 'AI赋能的智能面试训练平台，助力每一位开发者拿到心仪的Offer。', 'string', 'basic', '平台描述'),
  ('logo_url',             '', 'string', 'basic', '平台 Logo 地址（MinIO）'),
  ('default_avatar_url',   '', 'string', 'basic', '默认头像地址（MinIO）');

-- ---------------------------------------------------------------------
-- 5. AI 配置占位（默认禁用，待后台填入 API Key 后启用）
--    具体模型型号在接入时按 DeepSeek 当前主力版本调整。
-- ---------------------------------------------------------------------
INSERT IGNORE INTO `ai_config`
  (`id`, `provider`, `model`, `base_url`, `api_key_encrypted`, `max_tokens`, `temperature`, `enabled`)
VALUES
  (1, 'deepseek', 'deepseek-chat', NULL, NULL, 4096, 0.70, 0);
