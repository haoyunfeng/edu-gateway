-- 初始化所有表的 SQL 脚本
-- 执行顺序：先创建课程类型表，再创建课程表

-- 1. 创建课程类型表
\i sql/create_course_type_table.sql

-- 2. 创建课程表
\i sql/create_course_table_pg.sql

