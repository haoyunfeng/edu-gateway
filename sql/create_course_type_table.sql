-- 创建课程类型表（PostgreSQL 版本）
CREATE TABLE IF NOT EXISTS course_types (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    sort_order INTEGER DEFAULT 0,
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(100),
    updated_by VARCHAR(100)
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_course_types_code ON course_types(code);
CREATE INDEX IF NOT EXISTS idx_course_types_status ON course_types(status);

-- 创建更新时间自动更新触发器函数（如果不存在）
CREATE OR REPLACE FUNCTION update_course_types_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 创建触发器
DROP TRIGGER IF EXISTS trigger_update_course_types_updated_at ON course_types;
CREATE TRIGGER trigger_update_course_types_updated_at
    BEFORE UPDATE ON course_types
    FOR EACH ROW
    EXECUTE FUNCTION update_course_types_updated_at();

-- 添加表注释
COMMENT ON TABLE course_types IS '课程类型表';
COMMENT ON COLUMN course_types.id IS '类型ID';
COMMENT ON COLUMN course_types.code IS '类型代码';
COMMENT ON COLUMN course_types.name IS '类型名称';
COMMENT ON COLUMN course_types.description IS '类型描述';
COMMENT ON COLUMN course_types.sort_order IS '排序顺序';
COMMENT ON COLUMN course_types.status IS '状态：1-启用，0-禁用';
COMMENT ON COLUMN course_types.created_at IS '创建时间';
COMMENT ON COLUMN course_types.updated_at IS '修改时间';
COMMENT ON COLUMN course_types.created_by IS '创建人';
COMMENT ON COLUMN course_types.updated_by IS '修改人';

-- 插入初始数据（课程类型枚举值）
INSERT INTO course_types (code, name, description, sort_order, status) VALUES
('CET46', '四六级', '大学英语四六级考试相关课程', 1, 1),
('TEACHER', '教师资格证', '教师资格证考试相关课程', 2, 1),
('FINANCE', '财会类', '财会类证书考试相关课程', 3, 1),
('EXAM', '考研考公', '考研和公务员考试相关课程', 4, 1),
('EMPLOYMENT', '就业服务', '就业指导和服务相关课程', 5, 1),
('THESIS', '论文发表', '论文写作和发表相关课程', 6, 1),
('COOPERATION', '校企合作', '校企合作相关课程', 7, 1),
('OTHER', '其他证书', '其他证书考试相关课程', 8, 1)
ON CONFLICT (code) DO NOTHING;

