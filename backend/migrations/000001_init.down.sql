-- 000001_init.down.sql
-- 逆序删除全部业务表。

DROP TABLE IF EXISTS `ai_config`;
DROP TABLE IF EXISTS `system_setting`;
DROP TABLE IF EXISTS `operation_log`;
DROP TABLE IF EXISTS `stat_daily`;
DROP TABLE IF EXISTS `student_daily_stat`;
DROP TABLE IF EXISTS `student_route_course`;
DROP TABLE IF EXISTS `student_route`;
DROP TABLE IF EXISTS `interview_report`;
DROP TABLE IF EXISTS `interview_qa`;
DROP TABLE IF EXISTS `interview`;
DROP TABLE IF EXISTS `interview_question`;
DROP TABLE IF EXISTS `wrong_question`;
DROP TABLE IF EXISTS `practice_record`;
DROP TABLE IF EXISTS `practice_session`;
DROP TABLE IF EXISTS `question_option`;
DROP TABLE IF EXISTS `question`;
DROP TABLE IF EXISTS `route_course`;
DROP TABLE IF EXISTS `learning_route`;
DROP TABLE IF EXISTS `course_subject`;
DROP TABLE IF EXISTS `course`;
DROP TABLE IF EXISTS `catalog`;
DROP TABLE IF EXISTS `subject`;
DROP TABLE IF EXISTS `admin_user`;
DROP TABLE IF EXISTS `admin_role_permission`;
DROP TABLE IF EXISTS `permission`;
DROP TABLE IF EXISTS `admin_role`;
DROP TABLE IF EXISTS `student`;
