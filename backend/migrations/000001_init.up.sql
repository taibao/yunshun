-- =====================================================================
-- 000001_init.up.sql
-- 由 scripts/sql/schema.sql 派生的初始建表迁移（27 张表）。
-- 与 schema.sql 保持一致；schema.sql 继续作为可直接执行的全量基线。
-- =====================================================================

-- =====================================================================
-- 云枢智学 · 数据库建表脚本
-- 目标：MySQL 8.0，数据库 yunshu，字符集 utf8mb4
-- 依据：docs/design/01.功能模块梳理.md、docs/design/02.整体架构设计.md
--
-- 设计约定（详见 docs/design/03.数据库设计.md）：
--   1. 表名/字段名统一 snake_case，表名用单数。
--   2. 主键统一 BIGINT UNSIGNED AUTO_INCREMENT。
--   3. 业务表使用 deleted_at 逻辑删除；操作日志为物理删除。
--   4. 连表/子表（course_subject、route_course、admin_role_permission、
--      question_option）按物理删除处理。
--   5. 采用逻辑外键（不建物理 FK），关联完整性由应用层保证。
--   6. 时间统一 DATETIME，应用与数据库均使用 Asia/Shanghai。
--   7. 已按 docs/design/rules/database-rules.md 逐条对照：
--      使用自增主键、禁止物理外键、外键命名 <关联实体>_id、
--      业务唯一值加唯一约束；时区采用 Asia/Shanghai 并记录为规范例外。
-- =====================================================================


SET NAMES utf8mb4;
SET time_zone = '+08:00';

-- =====================================================================
-- 一、账号与权限域
-- =====================================================================

-- 1. 学员（前台注册用户）
CREATE TABLE IF NOT EXISTS `student` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '学员ID',
  `phone`         VARCHAR(20)     NOT NULL COMMENT '手机号（登录账号）',
  `password_hash` VARCHAR(255)    NOT NULL COMMENT 'bcrypt 密码哈希',
  `nickname`      VARCHAR(50)     NOT NULL COMMENT '昵称',
  `gender`        VARCHAR(10)     NULL     COMMENT '性别：male/female/unknown',
  `avatar_url`    VARCHAR(500)    NULL     COMMENT '头像 URL（MinIO）',
  `email`         VARCHAR(100)    NULL     COMMENT '邮箱',
  `status`        VARCHAR(20)     NOT NULL DEFAULT 'active' COMMENT '状态：active/disabled',
  `last_login_at` DATETIME        NULL     COMMENT '最后登录时间',
  `created_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '注册时间',
  `updated_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`    DATETIME        NULL     COMMENT '逻辑删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_student_phone` (`phone`),
  KEY `idx_student_status` (`status`),
  KEY `idx_student_created` (`created_at`),
  KEY `idx_student_deleted` (`deleted_at`),
  CONSTRAINT `chk_student_status` CHECK (`status` IN ('active', 'disabled')),
  CONSTRAINT `chk_student_gender` CHECK (`gender` IS NULL OR `gender` IN ('male', 'female', 'unknown'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='学员账号';

-- 2. 后台角色
CREATE TABLE IF NOT EXISTS `admin_role` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '角色ID',
  `name`        VARCHAR(50)     NOT NULL COMMENT '角色名称',
  `code`        VARCHAR(50)     NOT NULL COMMENT '角色编码',
  `description` VARCHAR(255)    NULL     COMMENT '角色描述',
  `is_super`    TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '是否超级管理员（拥有全部权限）',
  `is_builtin`  TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '是否内置角色（不可删除）',
  `created_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`  DATETIME        NULL     COMMENT '逻辑删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_admin_role_code` (`code`),
  KEY `idx_admin_role_deleted` (`deleted_at`),
  CONSTRAINT `chk_admin_role_super` CHECK (`is_super` IN (0, 1)),
  CONSTRAINT `chk_admin_role_builtin` CHECK (`is_builtin` IN (0, 1))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台角色';

-- 3. 后台权限项（9 组 33 项）
CREATE TABLE IF NOT EXISTS `permission` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '权限ID',
  `code`       VARCHAR(50)     NOT NULL COMMENT '权限码，如 question:add',
  `group_key`  VARCHAR(30)     NOT NULL COMMENT '权限组标识，如 question',
  `group_name` VARCHAR(50)     NOT NULL COMMENT '权限组名称，如 题库管理',
  `name`       VARCHAR(50)     NOT NULL COMMENT '权限名称，如 新增',
  `sort`       INT             NOT NULL DEFAULT 0 COMMENT '组内排序',
  `created_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_permission_code` (`code`),
  KEY `idx_permission_group` (`group_key`, `sort`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台权限项';

-- 4. 角色-权限关联（物理删除）
CREATE TABLE IF NOT EXISTS `admin_role_permission` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `admin_role_id` BIGINT UNSIGNED NOT NULL COMMENT '角色ID',
  `permission_id` BIGINT UNSIGNED NOT NULL COMMENT '权限ID',
  `created_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_admin_role_permission` (`admin_role_id`, `permission_id`),
  KEY `idx_arp_permission` (`permission_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='角色权限关联';

-- 5. 后台用户
CREATE TABLE IF NOT EXISTS `admin_user` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '后台用户ID',
  `username`      VARCHAR(50)     NOT NULL COMMENT '登录名',
  `password_hash` VARCHAR(255)    NOT NULL COMMENT 'bcrypt 密码哈希',
  `phone`         VARCHAR(20)     NULL     COMMENT '手机号',
  `email`         VARCHAR(100)    NULL     COMMENT '邮箱',
  `department`    VARCHAR(50)     NULL     COMMENT '部门',
  `admin_role_id` BIGINT UNSIGNED NOT NULL COMMENT '角色ID（逻辑外键 admin_role.id）',
  `status`        VARCHAR(20)     NOT NULL DEFAULT 'active' COMMENT '状态：active/disabled',
  `last_login_at` DATETIME        NULL     COMMENT '最后登录时间',
  `created_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`    DATETIME        NULL     COMMENT '逻辑删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_admin_user_username` (`username`),
  KEY `idx_admin_user_role` (`admin_role_id`),
  UNIQUE KEY `uk_admin_user_phone` (`phone`),
  KEY `idx_admin_user_status` (`status`),
  KEY `idx_admin_user_deleted` (`deleted_at`),
  CONSTRAINT `chk_admin_user_status` CHECK (`status` IN ('active', 'disabled'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台用户';

-- =====================================================================
-- 二、内容域（学科 / 阶段 / 课程 / 学习路线）
-- =====================================================================

-- 6. 学科
CREATE TABLE IF NOT EXISTS `subject` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '学科ID',
  `name`        VARCHAR(100)    NOT NULL COMMENT '学科名称',
  `icon`        VARCHAR(50)     NULL     COMMENT '图标（emoji 或标识）',
  `description` VARCHAR(500)    NULL     COMMENT '学科描述',
  `color`       VARCHAR(20)     NULL     COMMENT '主题色',
  `sort`        INT             NOT NULL DEFAULT 0 COMMENT '排序',
  `created_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`  DATETIME        NULL     COMMENT '逻辑删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_subject_name` (`name`),
  KEY `idx_subject_sort` (`sort`),
  KEY `idx_subject_deleted` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='学科';

-- 7. 阶段（学科下的分类）
CREATE TABLE IF NOT EXISTS `catalog` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '阶段ID',
  `subject_id` BIGINT UNSIGNED NOT NULL COMMENT '所属学科ID（逻辑外键 subject.id）',
  `name`       VARCHAR(100)    NOT NULL COMMENT '阶段名称',
  `icon`       VARCHAR(50)     NULL     COMMENT '图标',
  `sort`       INT             NOT NULL DEFAULT 0 COMMENT '排序',
  `created_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME        NULL     COMMENT '逻辑删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_catalog_subject_name` (`subject_id`, `name`),
  KEY `idx_catalog_subject` (`subject_id`, `sort`),
  KEY `idx_catalog_deleted` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='阶段（学科分类）';

-- 8. B站课程
CREATE TABLE IF NOT EXISTS `course` (
  `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '课程ID',
  `bvid`         VARCHAR(32)     NOT NULL COMMENT 'B站 BV 号（或 auto_ 前缀的内部编号）',
  `title`        VARCHAR(255)    NOT NULL COMMENT '课程标题',
  `duration`     VARCHAR(32)     NULL     COMMENT '原始时长文本，如 4511:45',
  `duration_min` INT UNSIGNED    NULL     COMMENT '时长（分钟），用于汇总',
  `cover_url`    VARCHAR(500)    NULL     COMMENT '封面地址',
  `course_url`   VARCHAR(500)    NULL     COMMENT '课程链接',
  `source`       VARCHAR(20)     NOT NULL DEFAULT 'bilibili' COMMENT '来源：bilibili/other',
  `created_at`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`   DATETIME        NULL     COMMENT '逻辑删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_course_bvid` (`bvid`),
  FULLTEXT KEY `ft_course_title` (`title`) WITH PARSER ngram,
  KEY `idx_course_deleted` (`deleted_at`),
  CONSTRAINT `chk_course_source` CHECK (`source` IN ('bilibili', 'other'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='B站课程库';

-- 9. 课程-学科关联（物理删除）
CREATE TABLE IF NOT EXISTS `course_subject` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `course_id`  BIGINT UNSIGNED NOT NULL COMMENT '课程ID',
  `subject_id` BIGINT UNSIGNED NOT NULL COMMENT '学科ID',
  `created_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_course_subject` (`course_id`, `subject_id`),
  KEY `idx_course_subject_subject` (`subject_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='课程学科关联';

-- 10. 学习路线
CREATE TABLE IF NOT EXISTS `learning_route` (
  `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '路线ID',
  `subject_id`   BIGINT UNSIGNED NOT NULL COMMENT '所属学科ID（逻辑外键 subject.id）',
  `name`         VARCHAR(100)    NOT NULL COMMENT '路线名称',
  `icon`         VARCHAR(50)     NULL     COMMENT '路线图标（留空使用学科图标）',
  `description`  VARCHAR(1000)   NULL     COMMENT '路线描述',
  `suitable_for` VARCHAR(1000)   NULL     COMMENT '适合人群',
  `sort`         INT             NOT NULL DEFAULT 0 COMMENT '排序',
  `status`       VARCHAR(20)     NOT NULL DEFAULT 'enabled' COMMENT '状态：enabled/disabled',
  `created_at`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`   DATETIME        NULL     COMMENT '逻辑删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_route_subject_name` (`subject_id`, `name`),
  KEY `idx_route_subject` (`subject_id`, `status`, `sort`),
  KEY `idx_route_deleted` (`deleted_at`),
  CONSTRAINT `chk_route_status` CHECK (`status` IN ('enabled', 'disabled'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='学习路线';

-- 11. 路线-课程关联（物理删除，sort 表示学习顺序）
CREATE TABLE IF NOT EXISTS `route_course` (
  `id`                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '关联ID',
  `learning_route_id` BIGINT UNSIGNED NOT NULL COMMENT '路线ID（逻辑外键 learning_route.id）',
  `course_id`         BIGINT UNSIGNED NOT NULL COMMENT '课程ID',
  `sort`              INT             NOT NULL DEFAULT 0 COMMENT '路线内顺序',
  `created_at`        DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_route_course` (`learning_route_id`, `course_id`),
  KEY `idx_route_course_sort` (`learning_route_id`, `sort`),
  KEY `idx_route_course_course` (`course_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='学习路线课程关联';

-- =====================================================================
-- 三、练习域（练习题 / 刷题 / 错题）
-- =====================================================================

-- 12. 练习题
CREATE TABLE IF NOT EXISTS `question` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '题目ID',
  `catalog_id` BIGINT UNSIGNED NOT NULL COMMENT '所属阶段ID（逻辑外键 catalog.id，必填）',
  `type`       VARCHAR(20)     NOT NULL COMMENT '题型：single/multiple/judge/short',
  `difficulty` VARCHAR(20)     NOT NULL COMMENT '难度：easy/medium/hard',
  `content`    TEXT            NOT NULL COMMENT '题干',
  `analysis`   TEXT            NULL     COMMENT '解析',
  `tags`       JSON            NULL     COMMENT '标签数组',
  `status`     VARCHAR(20)     NOT NULL DEFAULT 'pending' COMMENT '状态：pending/published',
  `audit_at`   DATETIME        NULL     COMMENT '审核时间',
  `created_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME        NULL     COMMENT '逻辑删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_question_catalog` (`catalog_id`, `status`, `deleted_at`),
  FULLTEXT KEY `ft_question_content` (`content`) WITH PARSER ngram,
  KEY `idx_question_type` (`type`),
  KEY `idx_question_difficulty` (`difficulty`),
  KEY `idx_question_status` (`status`),
  KEY `idx_question_created` (`created_at`),
  CONSTRAINT `chk_question_type` CHECK (`type` IN ('single', 'multiple', 'judge', 'short')),
  CONSTRAINT `chk_question_difficulty` CHECK (`difficulty` IN ('easy', 'medium', 'hard')),
  CONSTRAINT `chk_question_status` CHECK (`status` IN ('pending', 'published'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='练习题';

-- 13. 题目选项（编辑时整体替换，物理删除）
CREATE TABLE IF NOT EXISTS `question_option` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '选项ID',
  `question_id` BIGINT UNSIGNED NOT NULL COMMENT '题目ID（逻辑外键 question.id）',
  `option_key`  VARCHAR(5)      NOT NULL COMMENT '选项标识：A/B/C...',
  `content`     VARCHAR(1000)   NOT NULL COMMENT '选项内容',
  `is_correct`  TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '是否正确答案',
  `sort`        INT             NOT NULL DEFAULT 0 COMMENT '排序',
  `created_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_question_option` (`question_id`, `option_key`),
  KEY `idx_question_option_sort` (`question_id`, `sort`),
  CONSTRAINT `chk_question_option_correct` CHECK (`is_correct` IN (0, 1))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='题目选项';

-- 14. 刷题会话（支持断点续练）
CREATE TABLE IF NOT EXISTS `practice_session` (
  `id`             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '会话ID',
  `student_id`     BIGINT UNSIGNED NOT NULL COMMENT '学员ID（逻辑外键 student.id）',
  `mode`           VARCHAR(20)     NOT NULL COMMENT '模式：sequential/random',
  `catalog_id`     BIGINT UNSIGNED NULL     COMMENT '所选阶段ID（逻辑外键 catalog.id）',
  `question_ids`   JSON            NOT NULL COMMENT '有序题目ID数组',
  `current_index`  INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '当前题目下标',
  `status`         VARCHAR(20)     NOT NULL DEFAULT 'in_progress' COMMENT '状态：in_progress/finished',
  `started_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '开始时间',
  `updated_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `finished_at`    DATETIME        NULL     COMMENT '结束时间',
  PRIMARY KEY (`id`),
  KEY `idx_practice_session_student` (`student_id`, `status`, `updated_at`),
  KEY `idx_practice_session_catalog` (`catalog_id`),
  CONSTRAINT `chk_practice_session_mode` CHECK (`mode` IN ('sequential', 'random')),
  CONSTRAINT `chk_practice_session_status` CHECK (`status` IN ('in_progress', 'finished'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='刷题会话';

-- 15. 刷题答题记录
CREATE TABLE IF NOT EXISTS `practice_record` (
  `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '记录ID',
  `practice_session_id` BIGINT UNSIGNED NULL  COMMENT '刷题会话ID（错题重做可为空）',
  `student_id`       BIGINT UNSIGNED NOT NULL COMMENT '学员ID',
  `question_id`      BIGINT UNSIGNED NOT NULL COMMENT '题目ID',
  `source`           VARCHAR(20)     NOT NULL DEFAULT 'practice' COMMENT '来源：practice/wrong_redo',
  `user_answer`      TEXT            NULL     COMMENT '学员作答',
  `is_correct`       TINYINT(1)      NULL     COMMENT '是否答对（简答题按 score>=6 判定）',
  `score`            DECIMAL(4,2)    NULL     COMMENT '简答题 AI 评分 0-10；客观题可空',
  `feedback`         TEXT            NULL     COMMENT '简答题 AI 反馈；客观题空',
  `key_points`       JSON            NULL     COMMENT '简答题关键点数组；客观题空',
  `reference_answer` TEXT            NULL     COMMENT '简答题参考答案；客观题空',
  `duration_seconds` INT UNSIGNED    NULL     COMMENT '作答耗时（秒）',
  `created_at`       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '作答时间',
  PRIMARY KEY (`id`),
  KEY `idx_practice_record_student` (`student_id`, `created_at`),
  KEY `idx_practice_record_question` (`question_id`),
  KEY `idx_practice_record_session` (`practice_session_id`),
  CONSTRAINT `chk_practice_record_source` CHECK (`source` IN ('practice', 'wrong_redo')),
  CONSTRAINT `chk_practice_record_correct` CHECK (`is_correct` IN (0, 1) OR `is_correct` IS NULL)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='刷题答题记录';

-- 16. 错题本（移除用 status='removed' 表示，保留唯一约束）
CREATE TABLE IF NOT EXISTS `wrong_question` (
  `id`                        BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '错题ID',
  `student_id`                BIGINT UNSIGNED NOT NULL COMMENT '学员ID',
  `question_id`               BIGINT UNSIGNED NOT NULL COMMENT '题目ID',
  `wrong_count`               INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '累计答错次数',
  `consecutive_correct_count` INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '错题重做连续答对次数',
  `status`                    VARCHAR(20)     NOT NULL DEFAULT 'pending' COMMENT '状态：pending/mastered/removed',
  `last_wrong_at`             DATETIME        NULL     COMMENT '最近答错时间',
  `mastered_at`               DATETIME        NULL     COMMENT '掌握时间',
  `created_at`                DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`                DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_wrong_question` (`student_id`, `question_id`),
  KEY `idx_wrong_student_status` (`student_id`, `status`, `last_wrong_at`),
  KEY `idx_wrong_question` (`question_id`),
  CONSTRAINT `chk_wrong_status` CHECK (`status` IN ('pending', 'mastered', 'removed'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='错题本';

-- =====================================================================
-- 四、面试域（面试题库 / 面试会话 / 报告）
-- =====================================================================

-- 17. 面试题库（与练习题库完全独立）
CREATE TABLE IF NOT EXISTS `interview_question` (
  `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '面试题ID',
  `subject_id`       BIGINT UNSIGNED NOT NULL COMMENT '所属学科ID（逻辑外键 subject.id）',
  `content`          TEXT            NOT NULL COMMENT '题干',
  `reference_answer` TEXT            NULL     COMMENT '参考答案',
  `topic`            VARCHAR(50)     NULL     COMMENT '主题（自由输入，<=50；NULL 表示未分类）',
  `difficulty`       TINYINT UNSIGNED NOT NULL COMMENT '难度：1简单/2中等/3困难',
  `tags`             JSON            NULL     COMMENT '标签数组',
  `source_type`      VARCHAR(20)     NOT NULL DEFAULT 'manual' COMMENT '来源：excel/manual',
  `source_doc_title` VARCHAR(255)    NULL     COMMENT '来源 Excel 文件名',
  `source_seq`       INT UNSIGNED    NULL     COMMENT '来源第 N 题',
  `source_row`       INT UNSIGNED    NULL     COMMENT '源 Excel 行号',
  `created_at`       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`       DATETIME        NULL     COMMENT '逻辑删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_iq_subject_difficulty` (`subject_id`, `difficulty`, `deleted_at`),
  FULLTEXT KEY `ft_iq_content` (`content`) WITH PARSER ngram,
  KEY `idx_iq_topic` (`topic`),
  KEY `idx_iq_created` (`created_at`),
  KEY `idx_iq_deleted` (`deleted_at`),
  CONSTRAINT `chk_iq_difficulty` CHECK (`difficulty` BETWEEN 1 AND 3),
  CONSTRAINT `chk_iq_source_type` CHECK (`source_type` IN ('excel', 'manual'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='面试题库';

-- 18. 面试会话
CREATE TABLE IF NOT EXISTS `interview` (
  `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '面试ID',
  `student_id`      BIGINT UNSIGNED NOT NULL COMMENT '学员ID（逻辑外键 student.id）',
  `subject_id`      BIGINT UNSIGNED NOT NULL COMMENT '方向/学科ID（逻辑外键 subject.id）',
  `difficulty`      TINYINT UNSIGNED NOT NULL COMMENT '难度：1基础/2进阶/3高级',
  `question_count`  INT UNSIGNED    NOT NULL COMMENT '题目数量',
  `status`          VARCHAR(20)     NOT NULL DEFAULT 'in_progress' COMMENT '状态：in_progress/completed/aborted',
  `overall_score`   DECIMAL(5,2)    NULL     COMMENT '综合评分 0-100',
  `accuracy`        DECIMAL(5,2)    NULL     COMMENT '回答准确度 0-100',
  `duration_seconds` INT UNSIGNED   NULL     COMMENT '面试时长（秒）',
  `started_at`      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '开始时间',
  `finished_at`     DATETIME        NULL     COMMENT '结束时间',
  `created_at`      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`      DATETIME        NULL     COMMENT '逻辑删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_interview_student_created` (`student_id`, `created_at`),
  KEY `idx_interview_student_subject` (`student_id`, `subject_id`, `created_at`),
  KEY `idx_interview_status` (`status`),
  KEY `idx_interview_deleted` (`deleted_at`),
  CONSTRAINT `chk_interview_difficulty` CHECK (`difficulty` BETWEEN 1 AND 3),
  CONSTRAINT `chk_interview_status` CHECK (`status` IN ('in_progress', 'completed', 'aborted'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='面试会话';

-- 19. 面试问答（题目快照，保证历史可追溯）
CREATE TABLE IF NOT EXISTS `interview_qa` (
  `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '问答ID',
  `interview_id`     BIGINT UNSIGNED NOT NULL COMMENT '面试ID（逻辑外键 interview.id）',
  `seq`              INT UNSIGNED    NOT NULL COMMENT '题目顺序',
  `interview_question_id` BIGINT UNSIGNED NULL COMMENT '面试题ID（逻辑外键 interview_question.id）',
  `question_content` TEXT            NOT NULL COMMENT '题干快照',
  `reference_answer` TEXT            NULL     COMMENT '参考答案快照',
  `topic`            VARCHAR(50)     NULL     COMMENT '主题快照',
  `difficulty`       TINYINT UNSIGNED NULL    COMMENT '难度快照',
  `student_answer`   TEXT            NULL     COMMENT '学员回答',
  `score`            DECIMAL(4,2)    NULL     COMMENT '单题评分 0-10',
  `feedback`         TEXT            NULL     COMMENT 'AI 反馈',
  `key_points`       JSON            NULL     COMMENT '关键点数组',
  `answered_at`      DATETIME        NULL     COMMENT '作答时间',
  `created_at`       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_interview_qa_seq` (`interview_id`, `seq`),
  KEY `idx_interview_qa_question` (`interview_question_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='面试问答';

-- 20. 面试报告（与面试会话 1:1）
CREATE TABLE IF NOT EXISTS `interview_report` (
  `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '报告ID',
  `interview_id`     BIGINT UNSIGNED NOT NULL COMMENT '面试ID（逻辑外键 interview.id）',
  `overall_score`    DECIMAL(5,2)    NULL     COMMENT '综合评分 0-100',
  `accuracy`         DECIMAL(5,2)    NULL     COMMENT '回答准确度 0-100',
  `ability_analysis` JSON            NULL     COMMENT '能力分析：[{name,score}]',
  `strengths`        JSON            NULL     COMMENT '优点：[string]',
  `weaknesses`       JSON            NULL     COMMENT '待提升：[{issue,advice}]',
  `suggestions`      JSON            NULL     COMMENT '改进建议：[string]',
  `model`            VARCHAR(50)     NULL     COMMENT '生成所用模型',
  `prompt_version`   VARCHAR(50)     NULL     COMMENT 'Prompt 版本',
  `status`           VARCHAR(20)     NOT NULL DEFAULT 'completed' COMMENT '状态：generating/completed/failed',
  `generated_at`     DATETIME        NULL     COMMENT '生成时间',
  `created_at`       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_interview_report_interview` (`interview_id`),
  CONSTRAINT `chk_interview_report_status` CHECK (`status` IN ('generating', 'completed', 'failed'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='面试报告';

-- =====================================================================
-- 五、学习进度域
-- =====================================================================

-- 21. 学员-路线状态（最近学习）
CREATE TABLE IF NOT EXISTS `student_route` (
  `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `student_id`        BIGINT UNSIGNED NOT NULL COMMENT '学员ID',
  `learning_route_id` BIGINT UNSIGNED NOT NULL COMMENT '路线ID（逻辑外键 learning_route.id）',
  `last_learned_at`   DATETIME        NULL     COMMENT '最近学习时间（用于默认路线选择）',
  `created_at`        DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`        DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_student_route` (`student_id`, `learning_route_id`),
  KEY `idx_student_route_last` (`student_id`, `last_learned_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='学员路线状态';

-- 22. 学员路线课程完成记录（路线级独立，标记后不可取消）
CREATE TABLE IF NOT EXISTS `student_route_course` (
  `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `student_id`        BIGINT UNSIGNED NOT NULL COMMENT '学员ID',
  `learning_route_id` BIGINT UNSIGNED NOT NULL COMMENT '路线ID（逻辑外键 learning_route.id）',
  `course_id`         BIGINT UNSIGNED NOT NULL COMMENT '课程ID',
  `completed_at`      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '标记完成时间',
  `created_at`        DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_student_route_course` (`student_id`, `learning_route_id`, `course_id`),
  KEY `idx_src_student_route` (`student_id`, `learning_route_id`),
  KEY `idx_src_course` (`course_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='学员路线课程完成记录';

-- =====================================================================
-- 六、统计域
-- =====================================================================

-- 23. 学员每日学习统计（7天练习图、连续学习、学习天数）
CREATE TABLE IF NOT EXISTS `student_daily_stat` (
  `id`             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `student_id`     BIGINT UNSIGNED NOT NULL COMMENT '学员ID',
  `stat_date`      DATE            NOT NULL COMMENT '统计日期',
  `practice_count` INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '练习数',
  `correct_count`  INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '答对数',
  `interview_count` INT UNSIGNED   NOT NULL DEFAULT 0 COMMENT '面试次数',
  `study_seconds`  INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '学习时长（秒）',
  `created_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_student_daily_stat` (`student_id`, `stat_date`),
  KEY `idx_student_daily_date` (`stat_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='学员每日学习统计';

-- 24. 平台每日指标（看板趋势）
CREATE TABLE IF NOT EXISTS `stat_daily` (
  `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `stat_date`    DATE            NOT NULL COMMENT '统计日期',
  `metric_key`   VARCHAR(50)     NOT NULL COMMENT '指标键，如 new_students/total_students',
  `metric_value` BIGINT          NOT NULL DEFAULT 0 COMMENT '指标值',
  `created_at`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_stat_daily` (`stat_date`, `metric_key`),
  KEY `idx_stat_daily_key` (`metric_key`, `stat_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='平台每日指标';

-- =====================================================================
-- 七、治理域
-- =====================================================================

-- 25. 操作日志（物理删除）
CREATE TABLE IF NOT EXISTS `operation_log` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `admin_user_id` BIGINT UNSIGNED NULL     COMMENT '操作人ID（逻辑外键 admin_user.id）',
  `operator_name` VARCHAR(50)     NOT NULL COMMENT '操作人名称快照',
  `module`        VARCHAR(30)     NULL     COMMENT '模块',
  `action`        VARCHAR(100)    NOT NULL COMMENT '操作动作',
  `target`        VARCHAR(255)    NULL     COMMENT '操作对象',
  `detail`        JSON            NULL     COMMENT '操作详情',
  `ip`            VARCHAR(45)     NULL     COMMENT 'IP 地址',
  `user_agent`    VARCHAR(500)    NULL     COMMENT 'User-Agent',
  `created_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '操作时间',
  PRIMARY KEY (`id`),
  KEY `idx_oplog_created` (`created_at`),
  KEY `idx_oplog_user` (`admin_user_id`, `created_at`),
  KEY `idx_oplog_action` (`action`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台操作日志';

-- 26. 系统设置（KV）
CREATE TABLE IF NOT EXISTS `system_setting` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `setting_key`   VARCHAR(100)    NOT NULL COMMENT '配置键',
  `setting_value` TEXT            NULL     COMMENT '配置值',
  `value_type`    VARCHAR(20)     NOT NULL DEFAULT 'string' COMMENT '值类型：string/int/bool/json',
  `setting_group` VARCHAR(30)     NOT NULL DEFAULT 'basic' COMMENT '分组：basic/security',
  `description`   VARCHAR(255)    NULL     COMMENT '说明',
  `is_sensitive`  TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '是否敏感（返回时掩码）',
  `created_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_system_setting_key` (`setting_key`),
  KEY `idx_system_setting_group` (`setting_group`),
  CONSTRAINT `chk_system_setting_type` CHECK (`value_type` IN ('string', 'int', 'bool', 'json')),
  CONSTRAINT `chk_system_setting_sensitive` CHECK (`is_sensitive` IN (0, 1))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统设置';

-- 27. AI 配置（全局单行，id 固定为 1）
CREATE TABLE IF NOT EXISTS `ai_config` (
  `id`                TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '固定为 1',
  `provider`          VARCHAR(30)      NOT NULL DEFAULT 'deepseek' COMMENT '厂商：deepseek 等',
  `model`             VARCHAR(50)      NOT NULL COMMENT '模型名',
  `base_url`          VARCHAR(255)     NULL     COMMENT 'API Base URL（可空）',
  `api_key_encrypted` VARCHAR(500)     NULL     COMMENT '加密后的 API Key',
  `max_tokens`        INT UNSIGNED     NULL     COMMENT '最大输出 token',
  `temperature`       DECIMAL(3,2)     NULL     COMMENT '温度 0.00-2.00',
  `enabled`           TINYINT(1)       NOT NULL DEFAULT 0 COMMENT '是否启用',
  `created_at`        DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`        DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  CONSTRAINT `chk_ai_config_singleton` CHECK (`id` = 1),
  CONSTRAINT `chk_ai_config_enabled` CHECK (`enabled` IN (0, 1)),
  CONSTRAINT `chk_ai_config_temperature` CHECK (`temperature` IS NULL OR (`temperature` >= 0 AND `temperature` <= 2))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='全局 AI 配置';

-- =====================================================================
-- 完
-- =====================================================================
